//go:build !windows

package postgres

import (
	"os"
	"syscall"
	"time"
)

const exeSuffix = ""

func umgebung(string, string) []string { return []string{"PATH=" + os.Getenv("PATH")} }

func fremd(int, string) bool { return false }

func watchProcess(pid int) (<-chan struct{}, error) {
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		for syscall.Kill(pid, 0) == nil {
			time.Sleep(200 * time.Millisecond)
		}
	}()
	return ended, nil
}
