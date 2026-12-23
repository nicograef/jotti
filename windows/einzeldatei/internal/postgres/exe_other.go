//go:build !windows

package postgres

import (
	"syscall"
	"time"
)

const exeSuffix = ""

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
