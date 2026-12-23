package host

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"strconv"

	"github.com/nicograef/jotti/windows/starter/core"
)

// CheckPorts prueft, ob die Adressen (host:port, leerer Host = alle Schnittstellen) frei
// sind, und liefert fuer die erste belegte die Diagnose; leerer String = alle frei.
func CheckPorts(ctx context.Context, addrs []string) string {
	for _, addr := range addrs {
		if addrAvailable(ctx, addr) {
			continue
		}
		_, service, _ := net.SplitHostPort(addr)
		port, _ := strconv.Atoi(service)
		return core.PortBelegtDiagnose(port, lookupPortOwners(ctx, port))
	}
	return ""
}

func addrAvailable(ctx context.Context, addr string) bool {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// lookupPortOwners ermittelt per Get-NetTCPConnection den haltenden Prozess eines
// belegten Ports; nil bei Fehlschlag — dann greift die generische Diagnose.
func lookupPortOwners(ctx context.Context, port int) []core.PortOwner {
	script := fmt.Sprintf(
		"Get-NetTCPConnection -State Listen -LocalPort %d -ErrorAction SilentlyContinue | "+
			"Select-Object LocalPort,OwningProcess,@{n='ProcessName';e={(Get-Process -Id $_.OwningProcess).ProcessName}} | "+
			"ConvertTo-Json", port)
	out, err := exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", script).Output()
	if err != nil {
		return nil
	}
	owners, err := core.ParsePortOwners(out)
	if err != nil {
		return nil
	}
	return owners
}
