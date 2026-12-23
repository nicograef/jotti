//go:build !windows

package host

import (
	"net"

	"github.com/nicograef/jotti/windows/starter/core"
)

func portOwners(int, net.IP) []core.PortOwner { return nil }
