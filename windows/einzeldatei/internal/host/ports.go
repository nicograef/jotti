package host

import (
	"context"
	"net"
	"strconv"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
)

// CheckPorts prueft, ob die Adressen (host:port, leerer Host = alle Schnittstellen) frei
// sind, und liefert fuer die erste belegte die Diagnose; leerer String = alle frei.
// Ein Listen auf allen Schnittstellen loeste die Firewall-Rueckfrage von Windows aus, eines nur
// auf 127.0.0.1 uebersaehe ein Programm, das den Port auf allen haelt: Deshalb zaehlt die Tabelle
// der lauschenden Ports.
func CheckPorts(ctx context.Context, addrs []string) string {
	for _, addr := range addrs {
		host, service, _ := net.SplitHostPort(addr)
		port, _ := strconv.Atoi(service)
		owners := portOwners(port, net.ParseIP(host))
		// Das Listen findet zusaetzlich Ports, die Windows fuer Hyper-V reserviert.
		if len(owners) == 0 && (host == "" || addrAvailable(ctx, addr)) {
			continue
		}
		return core.PortBelegtDiagnose(port, owners)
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
