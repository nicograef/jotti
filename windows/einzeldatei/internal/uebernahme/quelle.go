package uebernahme

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Namen aus der Compose-Datei des Docker-ZIPs, die jede 0.x-Version teilt.
const (
	projekt           = "jotti-local"
	volumeDaten       = projekt + "_postgres-data"
	volumeCaddy       = projekt + "_caddy-data"
	volumeProxy       = projekt + "_proxy-state"
	postgresContainer = "jotti-postgres-local"
	rolle             = "admin"
	datenbank         = "jotti"
)

const (
	// helfer ist der Wegwerf-Container der Übernahme.
	helfer = "jotti-uebernahme"
	// ersatzImage gilt, wenn kein Postgres-Image der Installation mehr da ist.
	ersatzImage = "postgres:17.12"
	startfrist  = 5 * time.Minute
)

// ErrOffeneSitzung heißt: Die Kasse in der Docker-Installation ist nicht abgeschlossen.
var ErrOffeneSitzung = errors.New("in der Docker-Installation ist noch eine Kassensitzung offen")

// ErrContainerFehlt heißt: docker compose down hat die Installation seit dem Halt entfernt; ihre Volumes bleiben.
var ErrContainerFehlt = errors.New("die Docker-Installation wurde inzwischen mit jotti-stop.cmd beendet. " +
	"Ihre Daten liegen unveraendert in Docker, und jotti-start.exe startet sie wieder")

// Ablage nennt, wohin Hole schreibt.
type Ablage struct {
	Dump         string // Datei, im Format von pg_dump -Fc
	Caddy        string // Ordner mit Zertifikaten und der CA
	InstallState string // Datei mit den Zugangsdaten der grünen Adresse; bleibt weg, wenn die Quelle keine hat
}

// Laufende liefert die laufenden Container der Installation in der Reihenfolge ihrer Erstellung.
func (d *Docker) Laufende(ctx context.Context) ([]string, error) {
	out, err := d.lauf(ctx, "ps", "--filter", "label=com.docker.compose.project="+projekt, "--format", "{{.Names}}")
	if err != nil {
		return nil, err
	}
	namen := strings.Fields(out)
	slices.Reverse(namen) // docker ps nennt den jüngsten zuerst
	return namen, nil
}

// Stoppe hält namen an. Danach schreibt nichts mehr in die Datenbank der Quelle.
func (d *Docker) Stoppe(ctx context.Context, namen []string) error {
	if len(namen) > 0 {
		andersherum := slices.Clone(namen)
		slices.Reverse(andersherum)
		if _, err := d.lauf(ctx, append([]string{"stop"}, andersherum...)...); err != nil {
			return err
		}
	}
	out, err := d.lauf(ctx, "ps", "--filter", "volume="+volumeDaten, "--format", "{{.Names}}")
	if err != nil {
		return err
	}
	if weitere := strings.Fields(out); len(weitere) > 0 {
		return fmt.Errorf("die Datenbank ist noch in Gebrauch: %s", strings.Join(weitere, ", "))
	}
	return nil
}

// Starte lässt genau namen wieder laufen und räumt den Wegwerf-Container weg.
func (d *Docker) Starte(ctx context.Context, namen []string) error {
	if err := d.raeumeHelfer(ctx); err != nil {
		return err
	}
	if len(namen) == 0 {
		return nil
	}
	if _, err := d.lauf(ctx, append([]string{"start"}, namen...)...); err != nil {
		if keinContainer(err) {
			return fmt.Errorf("%w (%w)", ErrContainerFehlt, err)
		}
		return err
	}
	laufen, err := d.Laufende(ctx)
	if err != nil {
		return err
	}
	for _, name := range namen {
		if !slices.Contains(laufen, name) {
			return fmt.Errorf("der Container %s laeuft nicht", name)
		}
	}
	return nil
}

// PruefeOffeneSitzung verlangt, dass jede Kassensitzung abgeschlossen ist. Steht die Datenbank in
// container still, prüft es erst Hole auf der Kopie.
func (d *Docker) PruefeOffeneSitzung(ctx context.Context, container []string) error {
	if !slices.Contains(container, postgresContainer) {
		return nil
	}
	return pruefeOffeneSitzung(ctx, d.psql(postgresContainer))
}

func pruefeOffeneSitzung(ctx context.Context, frage abfrage) error {
	offen, err := frage(ctx, sqlOffen)
	if err != nil {
		return err
	}
	if offen != "0" {
		return ErrOffeneSitzung
	}
	return nil
}

// Hole liest die Volumes der angehaltenen Installation. Jedes ist nur lesbar eingehängt; Postgres läuft
// auf einer Kopie im Wegwerf-Container, denn schon sein Start schriebe in das Volume.
func (d *Docker) Hole(ctx context.Context, z Ablage) (k Kennzahlen, err error) {
	image, err := d.image(ctx)
	if err != nil {
		return k, err
	}
	defer func() { err = errors.Join(err, d.raeumeHelfer(context.WithoutCancel(ctx))) }()
	if err := d.starteKopie(ctx, image); err != nil {
		return k, err
	}
	// Seit der Prüfung vor dem Halt kann jemand die Kasse geöffnet haben.
	if err := pruefeOffeneSitzung(ctx, d.psql(helfer)); err != nil {
		return k, err
	}
	if k, err = liesKennzahlen(ctx, d.psql(helfer)); err != nil {
		return k, err
	}
	if err := d.inDatei(ctx, z.Dump, "exec", helfer, "pg_dump", "-Fc", "-U", rolle, "-d", datenbank); err != nil {
		return k, fmt.Errorf("dump: %w", err)
	}
	return k, d.holeDateien(ctx, image, z)
}

func (d *Docker) holeDateien(ctx context.Context, image string, z Ablage) error {
	var archiv, zustand bytes.Buffer
	if err := d.liesVolume(ctx, image, volumeCaddy, "test ! -d caddy || tar -C caddy -cf - .", &archiv); err != nil {
		return fmt.Errorf("zertifikate: %w", err)
	}
	if err := os.MkdirAll(z.Caddy, 0o700); err != nil {
		return err
	}
	if err := entpacke(&archiv, z.Caddy); err != nil {
		return fmt.Errorf("zertifikate: %w", err)
	}
	if err := d.liesVolume(ctx, image, volumeProxy, "test ! -f install.json || cat install.json", &zustand); err != nil {
		return fmt.Errorf("adresse: %w", err)
	}
	if zustand.Len() == 0 {
		return nil
	}
	return schreibeDatei(z.InstallState, &zustand)
}

// liesVolume führt skript im Wurzelordner von volume aus. Fehlt das Volume, bleibt out leer.
func (d *Docker) liesVolume(ctx context.Context, image, volume, skript string, out io.Writer) error {
	switch d.sucheVolume(ctx, volume) {
	case Fehlt: // docker run legte es sonst an
		return nil
	case Unbekannt, Unfragbar:
		return fmt.Errorf("docker antwortet nicht auf die Frage nach %s", volume)
	case Vorhanden:
	}
	if err := d.raeumeHelfer(ctx); err != nil {
		return err
	}
	return d.laufNach(ctx, out, append(helferArgs(volume), "--workdir", quelle, "--entrypoint", "sh", image, "-c", skript)...)
}

const quelle = "/jotti-quelle"

// helferArgs hängt volume nur lesbar ein. Das tmpfs verhindert das anonyme Volume, das das Image sonst anlegt.
func helferArgs(volume string) []string {
	return []string{
		"run", "--name", helfer, "--network", "none", "--tmpfs", "/var/lib/postgresql/data",
		"--mount", "type=volume,source=" + volume + ",target=" + quelle + ",readonly,volume-nocopy=true",
	}
}

func (d *Docker) starteKopie(ctx context.Context, image string) error {
	if d.sucheVolume(ctx, volumeDaten) != Vorhanden {
		return fmt.Errorf("das Volume %s fehlt", volumeDaten)
	}
	if err := d.raeumeHelfer(ctx); err != nil {
		return err
	}
	const skript = "set -e; umask 077; mkdir /tmp/pgdata; cp -a " + quelle + "/. /tmp/pgdata/; rm -f /tmp/pgdata/postmaster.pid; " +
		"exec postgres -D /tmp/pgdata -c listen_addresses="
	args := append(helferArgs(volumeDaten), "--detach", "--user", "postgres", "--entrypoint", "sh", image, "-c", skript)
	if _, err := d.lauf(ctx, args...); err != nil {
		return err
	}
	frist, cancel := context.WithTimeout(ctx, startfrist)
	defer cancel()
	for {
		if _, err := d.lauf(frist, "exec", helfer, "pg_isready", "-q", "-U", rolle, "-d", datenbank); err == nil {
			return nil
		}
		laeuft, err := d.lauf(ctx, "container", "inspect", "--format", "{{.State.Running}}", helfer)
		if err != nil {
			return err
		}
		if laeuft != "true" || frist.Err() != nil {
			log, err := d.lauf(ctx, "logs", "--tail", "20", helfer)
			return errors.Join(fmt.Errorf("die Kopie der Datenbank startet nicht: %s", log), err)
		}
		select {
		case <-frist.Done():
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// image ist das Postgres-Image der Installation. Nach docker compose down gibt es dessen Container nicht mehr.
func (d *Docker) image(ctx context.Context) (string, error) {
	if image, err := d.lauf(ctx, "container", "inspect", "--format", "{{.Config.Image}}", postgresContainer); err == nil {
		return image, nil
	}
	out, err := d.lauf(ctx, "image", "ls", "--filter", "reference=postgres", "--format", "{{.Repository}}:{{.Tag}}")
	if err != nil {
		return "", err
	}
	// Nur dieselbe Hauptversion öffnet den Cluster, und in Alpine hat postgres eine andere UID.
	haupt, _, _ := strings.Cut(ersatzImage, ".")
	for _, image := range strings.Fields(out) {
		if strings.HasPrefix(image, haupt) && !strings.Contains(image, "alpine") {
			return image, nil
		}
	}
	return ersatzImage, nil
}

func (d *Docker) psql(container string) abfrage {
	return func(ctx context.Context, sql string) (string, error) {
		return d.lauf(ctx, "exec", container, "psql", "-X", "-U", rolle, "-d", datenbank, "-v", "ON_ERROR_STOP=1", "-tAc", sql)
	}
}

// raeumeHelfer löscht nur den eigenen Container; ohne -v bleibt jedes Volume stehen.
func (d *Docker) raeumeHelfer(ctx context.Context) error {
	_, err := d.lauf(ctx, "rm", "--force", helfer)
	if keinContainer(err) {
		return nil
	}
	return err
}

func keinContainer(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "no such container")
}

func (d *Docker) lauf(ctx context.Context, args ...string) (string, error) {
	var out bytes.Buffer
	err := d.laufNach(ctx, &out, args...)
	return strings.TrimSpace(out.String()), err
}

func (d *Docker) laufNach(ctx context.Context, out io.Writer, args ...string) error {
	var fehler bytes.Buffer
	cmd := exec.CommandContext(ctx, d.exe, append(slices.Clone(d.args), args...)...)
	cmd.Stdout, cmd.Stderr = out, &fehler
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker %s: %w: %s", args[0], err, strings.TrimSpace(fehler.String()))
	}
	return nil
}

func (d *Docker) inDatei(ctx context.Context, ziel string, args ...string) error {
	out, err := os.OpenFile(ziel, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	return errors.Join(d.laufNach(ctx, out, args...), out.Close())
}

// entpacke schreibt Ordner und Dateien aus archiv nach dst; alles andere gehört nicht in Caddys Ablage.
func entpacke(archiv io.Reader, dst string) error {
	r := tar.NewReader(archiv)
	for {
		kopf, err := r.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.FromSlash(strings.TrimPrefix(kopf.Name, "./"))
		if name == "" {
			continue
		}
		if !filepath.IsLocal(name) {
			return fmt.Errorf("ungueltiger Pfad im Archiv: %q", kopf.Name)
		}
		ziel := filepath.Join(dst, name)
		switch kopf.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(ziel, 0o700)
		case tar.TypeReg:
			err = schreibeDatei(ziel, r)
		}
		if err != nil {
			return err
		}
	}
}

func schreibeDatei(ziel string, inhalt io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(ziel), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(ziel, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, inhalt)
	return errors.Join(err, out.Sync(), out.Close())
}
