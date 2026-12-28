package lan

import (
	"fmt"
	"net/netip"
	"strings"
)

// deriveHostname bettet die LAN-IP in den Namen ein, den der jotti-Resolver rein rechnerisch auflöst. Das
// Zertifikat `*.<install-id>.<zone>` deckt jede LAN-IP ab: Ein DHCP-Wechsel ändert nur den Namen.
func deriveHostname(lanIP netip.Addr, installID, zone string) string {
	return dashedIPv4(lanIP) + "." + installID + "." + zone
}

// dashedIPv4 bildet ein einzelnes DNS-Label (192.168.1.50 → 192-168-1-50).
func dashedIPv4(ip netip.Addr) string {
	o := ip.As4()
	return fmt.Sprintf("%d-%d-%d-%d", o[0], o[1], o[2], o[3])
}

func resolveLANIP(raw string) (netip.Addr, bool) {
	ip, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil || !ip.Is4() {
		return netip.Addr{}, false
	}
	return ip, true
}
