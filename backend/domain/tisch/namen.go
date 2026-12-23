package tisch

import (
	"strconv"
	"strings"
)

// NaechsteNamen returns anzahl names "<basis> <number>", counting on from the highest number that
// vorhandene already uses with this basis.
func NaechsteNamen(basis string, anzahl int, vorhandene []string) []string {
	hoechste := 0
	for _, name := range vorhandene {
		ziffern, ok := strings.CutPrefix(name, basis+" ")
		if !ok {
			continue
		}
		// 31 bits: a longer digit string is no table number, and counting on from it could overflow.
		nummer, err := strconv.ParseUint(ziffern, 10, 31)
		if err != nil {
			continue
		}
		hoechste = max(hoechste, int(nummer))
	}

	namen := make([]string, 0, anzahl)
	for i := 1; i <= anzahl; i++ {
		namen = append(namen, basis+" "+strconv.Itoa(hoechste+i))
	}
	return namen
}
