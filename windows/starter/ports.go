package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/nicograef/jotti/windows/starter/host"
)

// checkPorts prueft, ob 80/443 frei sind; leerer String = frei. Laeuft der eigene
// reverse-proxy schon, ist die Belegung der Erfolgs-Fall und kein Fehlalarm.
func checkPorts(ctx context.Context) string {
	if reverseProxyRunning(ctx) {
		fmt.Println("Der jotti-Stack laeuft bereits - Start ist idempotent.")
		return ""
	}
	return host.CheckPorts(ctx, []string{":80", ":443"})
}

func reverseProxyRunning(ctx context.Context) bool {
	out, err := exec.CommandContext(ctx, "docker", "inspect", "--format", "{{.State.Running}}", reverseProxyContainer).Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "true"
}
