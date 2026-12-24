//go:build !windows

package host

import (
	"net"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
)

func portOwners(int, net.IP) []core.PortOwner { return nil }
