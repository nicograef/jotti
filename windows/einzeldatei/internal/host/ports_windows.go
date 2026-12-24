package host

import (
	"encoding/binary"
	"net"
	"slices"
	"strings"
	"syscall"
	"unsafe"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
)

const (
	tcpTableOwnerPIDListener = 3
	errorInsufficientBuffer  = 122
)

// tcpLayout beschreibt eine Zeile von GetExtendedTcpTable (MIB_TCPROW_OWNER_PID, MIB_TCP6ROW_OWNER_PID).
type tcpLayout struct {
	family, row, addr, addrLen, port, pid int
}

var tcpLayouts = []tcpLayout{
	{family: syscall.AF_INET, row: 24, addr: 4, addrLen: net.IPv4len, port: 8, pid: 20},
	{family: syscall.AF_INET6, row: 56, addr: 0, addrLen: net.IPv6len, port: 20, pid: 52},
}

// portOwners liefert, wer auf port so lauscht, dass ip dort nicht frei ist; ip nil steht fuer alle
// Schnittstellen. Ist die Tabelle nicht lesbar, bleibt das Ergebnis leer: Der Start meldet den Port dann selbst.
func portOwners(port int, ip net.IP) []core.PortOwner {
	var owners []core.PortOwner
	for _, layout := range tcpLayouts {
		table, err := tcpListeners(layout.family)
		if err != nil || len(table) < 4 {
			continue
		}
		rows := table[4:]
		for range binary.LittleEndian.Uint32(table) {
			if len(rows) < layout.row {
				break
			}
			row := rows[:layout.row]
			rows = rows[layout.row:]
			addr := net.IP(row[layout.addr : layout.addr+layout.addrLen])
			// Der Port steht in Netzwerk-Reihenfolge in den ersten zwei Bytes seines Feldes.
			if int(binary.BigEndian.Uint16(row[layout.port:])) != port || ip != nil && !addr.IsUnspecified() && !addr.Equal(ip) {
				continue
			}
			pid := binary.LittleEndian.Uint32(row[layout.pid:])
			owner := core.PortOwner{LocalPort: port, PID: int(pid), ProcessName: processName(pid)}
			if !slices.Contains(owners, owner) { // IPv4 und IPv6 fuehren denselben Prozess je einmal
				owners = append(owners, owner)
			}
		}
	}
	return owners
}

func tcpListeners(family int) ([]byte, error) {
	iphlpapi, err := loadSystemDLL("iphlpapi.dll")
	if err != nil {
		return nil, err
	}
	defer func() { _ = iphlpapi.Release() }()
	query, err := iphlpapi.FindProc("GetExtendedTcpTable")
	if err != nil {
		return nil, err
	}
	size := uint32(16 << 10)
	for {
		table := make([]byte, size)
		r, _, _ := query.Call(uintptr(unsafe.Pointer(&table[0])), uintptr(unsafe.Pointer(&size)), 0,
			uintptr(family), tcpTableOwnerPIDListener, 0)
		switch r {
		case 0:
			return table, nil
		case errorInsufficientBuffer: // size nennt jetzt den Bedarf
		default:
			return nil, syscall.Errno(r)
		}
	}
}

// processName liefert den Namen ohne .exe, wie ihn der Task-Manager zeigt; leer, wenn er unbekannt ist.
func processName(pid uint32) string {
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return ""
	}
	defer func() { _ = syscall.CloseHandle(snapshot) }()
	entry := syscall.ProcessEntry32{}
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = syscall.Process32First(snapshot, &entry); err == nil; err = syscall.Process32Next(snapshot, &entry) {
		if entry.ProcessID == pid {
			name := syscall.UTF16ToString(entry.ExeFile[:])
			if len(name) > 4 && strings.EqualFold(name[len(name)-4:], ".exe") {
				name = name[:len(name)-4]
			}
			return name
		}
	}
	return ""
}
