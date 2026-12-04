package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/nicograef/jotti/windows/starter/core"
)

const dockerCliPath = `C:\Program Files\Docker\Docker\DockerCli.exe`

// Grosszuegig fuer den WSL2-/VM-Kaltstart auf Altgeraeten.
const dockerStartTimeout = 120 * time.Second

// ensureDocker stellt den Docker-Daemon im Linux-Container-Modus sicher und
// repariert haeufige Stoerungen selbst. Leerer String = Erfolg, sonst die Diagnose.
func ensureDocker(ctx context.Context) string {
	if _, err := exec.LookPath("docker"); err != nil {
		return core.DiagnoseDockerCLIFehlt
	}

	osType, err := dockerOSType(ctx)
	if err != nil {
		if ok, _ := fileExists(core.DockerDesktopPath); !ok {
			return core.DiagnoseDockerNichtInstalliert
		}
		fmt.Println("Docker Desktop wird gestartet ...")
		if err := startDockerDesktop(ctx); err != nil {
			return core.DiagnoseDockerStartFehlgeschlagen
		}
		if !waitForDockerDaemon(ctx, dockerStartTimeout) {
			return core.DiagnoseDockerStartFehlgeschlagen
		}
		osType, err = dockerOSType(ctx)
		if err != nil {
			return core.DiagnoseDockerStartFehlgeschlagen
		}
	}

	if osType == "windows" {
		fmt.Println("Docker laeuft im Windows-Container-Modus - schalte auf Linux-Container um ...")
		if err := switchToLinuxEngine(ctx); err != nil {
			return core.DiagnoseEngineSwitchFehlgeschlagen
		}
		if osType, err = dockerOSType(ctx); err != nil || osType == "windows" {
			return core.DiagnoseEngineSwitchFehlgeschlagen
		}
	}

	return ""
}

func dockerOSType(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "docker", "info", "-f", "{{.OSType}}").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Docker Desktop outlives the starter, so a cancelled ctx must not kill it.
func startDockerDesktop(ctx context.Context) error {
	return exec.CommandContext(context.WithoutCancel(ctx), core.DockerDesktopPath).Start()
}

func waitForDockerDaemon(ctx context.Context, timeout time.Duration) bool {
	fmt.Print("Warte auf den Docker-Daemon ")
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if err := exec.CommandContext(ctx, "docker", "info").Run(); err == nil {
			fmt.Println(" bereit.")
			return true
		}
		fmt.Print(".")
		time.Sleep(3 * time.Second)
	}
	fmt.Println()
	return false
}

func switchToLinuxEngine(ctx context.Context) error {
	return exec.CommandContext(ctx, dockerCliPath, "-SwitchLinuxEngine").Run()
}
