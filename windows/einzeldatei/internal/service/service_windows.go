package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	registryKey = `SYSTEM\CurrentControlSet\Services\` + Name
	konto       = `NT SERVICE\` + Name
	// preshutdownTimeout lässt Postgres beim Herunterfahren von Windows sauber enden; die Vorgabe sind 10 Sekunden.
	preshutdownTimeout = 180 * time.Second
	stopTimeout        = 200 * time.Second
	fortschritt        = 2 * time.Second
)

// Install registriert den Dienst mit exePath oder stellt einen vorhandenen darauf um. env sind die
// Umgebungsvariablen (NAME=Wert), die der Dienst zusätzlich zur Systemumgebung bekommt.
func Install(exePath string, env []string) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect() //nolint:errcheck // nur ein Handle

	cfg := mgr.Config{
		ServiceType:      windows.SERVICE_WIN32_OWN_PROCESS,
		StartType:        mgr.StartDisabled, // bis Start
		ErrorControl:     mgr.ErrorNormal,
		BinaryPathName:   syscall.EscapeArg(exePath) + " " + Argument,
		ServiceStartName: konto,
		DisplayName:      "jotti Kasse",
		Description:      "Kassensystem jotti: Datenbank, Kasse, WLAN-Zugang und Bondruck.",
	}
	s, err := m.OpenService(Name)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		if s, err = m.CreateService(Name, exePath, cfg, Argument); err != nil {
			return fmt.Errorf("anlegen des Dienstes: %w", err)
		}
		defer s.Close() //nolint:errcheck // nur ein Handle
		if err := configure(s, env); err != nil {
			// Ein halb eingerichteter Dienst sähe beim nächsten Doppelklick fertig aus.
			return errors.Join(err, s.Delete())
		}
		return nil
	}
	if err != nil {
		return err
	}
	defer s.Close() //nolint:errcheck // nur ein Handle
	if err := s.UpdateConfig(cfg); err != nil {
		return fmt.Errorf("umstellen des Dienstes: %w", err)
	}
	return configure(s, env)
}

func configure(s *mgr.Service, env []string) error {
	// SERVICE_PRESHUTDOWN_INFO besteht nur aus der Wartezeit in Millisekunden.
	timeout := uint32(preshutdownTimeout.Milliseconds())
	if err := windows.ChangeServiceConfig2(s.Handle, windows.SERVICE_CONFIG_PRESHUTDOWN_INFO, (*byte)(unsafe.Pointer(&timeout))); err != nil {
		return fmt.Errorf("wartezeit beim Herunterfahren: %w", err)
	}
	return setEnvironment(env)
}

// erlaube lässt den Dienst starten und Windows ihn nach einem Absturz bis zu dreimal je Stunde neu
// starten. Ein Ende, das der Dienst selbst meldet, zählt nicht als Absturz.
func erlaube(s *mgr.Service) error {
	if err := setzeStartart(s, mgr.StartManual); err != nil {
		return err
	}
	return s.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: 5 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 30 * time.Second},
		{Type: mgr.ServiceRestart, Delay: time.Minute},
		{Type: mgr.NoAction},
	}, uint32(time.Hour.Seconds()))
}

func setzeStartart(s *mgr.Service, art uint32) error {
	cfg, err := s.Config()
	if err != nil {
		return err
	}
	cfg.StartType = art
	return s.UpdateConfig(cfg)
}

func setEnvironment(env []string) error {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, registryKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close() //nolint:errcheck // nur ein Handle
	if len(env) > 0 {
		return key.SetStringsValue("Environment", env)
	}
	if err := key.DeleteValue("Environment"); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

func mitDienst(f func(s *mgr.Service) error) error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect() //nolint:errcheck // nur ein Handle
	s, err := m.OpenService(Name)
	if err != nil {
		return err
	}
	defer s.Close() //nolint:errcheck // nur ein Handle
	return f(s)
}

// Start startet den Dienst; ob jotti antwortet, sagt erst WaitHealthy.
func Start() error {
	return mitDienst(func(s *mgr.Service) error {
		if err := erlaube(s); err != nil {
			return err
		}
		err := s.Start()
		if errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
			return nil
		}
		return err
	})
}

// Stop beendet den Dienst und wartet, bis er steht. Nach einem Absturz läuft Postgres trotzdem weiter;
// das beendet erst StopOrphans.
func Stop(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, stopTimeout)
	defer cancel()
	return mitDienst(func(s *mgr.Service) error {
		// Wer den Dienst anhält, tauscht danach vielleicht Daten. Windows darf ihn dann nicht neu starten,
		// auch nicht mit einem Neustart, der nach einem Absturz schon geplant ist.
		if err := setzeStartart(s, mgr.StartDisabled); err != nil {
			return err
		}
		// Ein Dienst, der schon stoppt, nimmt kein zweites Stop an.
		_, err := s.Control(svc.Stop)
		if err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) && !errors.Is(err, windows.ERROR_SERVICE_CANNOT_ACCEPT_CTRL) {
			return err
		}
		for {
			status, err := s.Query()
			if err != nil {
				return err
			}
			if status.State == svc.Stopped {
				return nil
			}
			select {
			case <-ctx.Done():
				return fmt.Errorf("der Dienst ist nach %s noch nicht beendet: %w", stopTimeout, ctx.Err())
			case <-time.After(300 * time.Millisecond):
			}
		}
	})
}

// Status liefert den Zustand des Dienstes und den Pfad seines Binarys.
func Status() (Zustand, string, error) {
	zustand, exe := NichtEingerichtet, ""
	err := mitDienst(func(s *mgr.Service) error {
		cfg, err := s.Config()
		if err != nil {
			return err
		}
		args, err := windows.DecomposeCommandLine(cfg.BinaryPathName)
		if err != nil {
			return err
		}
		if len(args) > 0 {
			exe = args[0]
		}
		status, err := s.Query()
		if err != nil {
			return err
		}
		zustand = Laeuft
		switch status.State {
		case svc.Stopped:
			zustand = Gestoppt
		case svc.StopPending:
			zustand = Beendet
		case svc.StartPending, svc.Running, svc.ContinuePending, svc.PausePending, svc.Paused:
		}
		return nil
	})
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return NichtEingerichtet, "", nil
	}
	return zustand, exe, err
}

// Remove löscht die Registrierung; Daten und Programmordner bleiben.
func Remove() error {
	return mitDienst(func(s *mgr.Service) error { return s.Delete() })
}

// Run läuft im Prozess des Dienstes und hält lauf, bis Windows den Dienst stoppt.
func Run(lauf func(ctx context.Context) error) error {
	isService, err := svc.IsWindowsService()
	if err != nil {
		return err
	}
	if !isService {
		return errors.New("das Argument " + Argument + " startet nur Windows selbst; jotti.exe bitte ohne Argument starten")
	}
	return svc.Run(Name, handler{lauf})
}

type handler struct {
	lauf func(ctx context.Context) error
}

// Execute meldet sofort Running: So nimmt der Dienst auch während des langen ersten Starts ein Stop an.
func (h handler) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ende := make(chan error, 1)
	go func() { ende <- h.lauf(ctx) }()

	const accepts = svc.AcceptStop | svc.AcceptPreShutdown
	status <- svc.Status{State: svc.Running, Accepts: accepts}

	var ticker <-chan time.Time
	stopPending := svc.Status{State: svc.StopPending, WaitHint: uint32((5 * fortschritt).Milliseconds())}
	for {
		select {
		case err := <-ende:
			if errors.Is(err, ErrOhneLog) {
				return true, 2
			}
			if err != nil {
				slog.Error(LogEnde, "error", err)
				return true, 1
			}
			slog.Info(LogEnde)
			return false, 0
		case r := <-requests:
			switch r.Cmd {
			case svc.Interrogate:
				status <- r.CurrentStatus
			case svc.Stop, svc.PreShutdown:
				slog.Info("jotti wird beendet", "windowsFaehrtHerunter", r.Cmd == svc.PreShutdown)
				cancel()
				status <- stopPending
				ticker = time.Tick(fortschritt)
			case svc.Pause, svc.Continue, svc.Shutdown, svc.ParamChange, svc.NetBindAdd, svc.NetBindRemove,
				svc.NetBindEnable, svc.NetBindDisable, svc.DeviceEvent, svc.HardwareProfileChange, svc.PowerEvent,
				svc.SessionChange: // Diese Befehle nennt accepts nicht.
			}
		case <-ticker:
			stopPending.CheckPoint++
			status <- stopPending
		}
	}
}
