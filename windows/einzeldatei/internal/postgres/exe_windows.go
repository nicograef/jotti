package postgres

import "os"

const exeSuffix = ".exe"

// watchProcess hält ein Handle auf den Prozess; so täuscht eine neu vergebene PID keinen Postmaster vor.
func watchProcess(pid int) (<-chan struct{}, error) {
	process, err := os.FindProcess(pid)
	if err != nil {
		return nil, err
	}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		_, _ = process.Wait()
	}()
	return ended, nil
}
