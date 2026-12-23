package transport

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// dialTimeout ist der TCP-Timeout für genau einen Zustellversuch pro Auftrag und
// Zyklus; ein nicht erreichbarer Drucker verzögert nur seine eigene IP-Gruppe.
const dialTimeout = 2 * time.Second

// readTimeout wartet auf die Antwort der Statusabfrage; eine Variable, damit der
// Test den Fall ohne Antwort nicht zwei Sekunden lang abwartet.
var readTimeout = 2 * time.Second

// bestaetigungsTimeout spans the time a printer needs to take in a whole Bon while it prints; a
// variable for the same reason as readTimeout.
var bestaetigungsTimeout = 10 * time.Second

const writeTimeout = 10 * time.Second

// druckerflotte remembers which printers have ever answered a status query. Some ESC/POS printers
// never do; silence is a fault only for one that did.
type druckerflotte struct {
	port      string
	mu        sync.Mutex
	antwortet map[string]bool // key: printer IP
}

func (f *druckerflotte) merkeAntwort(ip string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.antwortet == nil {
		f.antwortet = make(map[string]bool)
	}
	f.antwortet[ip] = true
}

func (f *druckerflotte) hatGeantwortet(ip string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.antwortet[ip]
}

func (f *druckerflotte) druckeAuftrag(ctx context.Context, a DruckAuftrag) error {
	escposData, err := base64.StdEncoding.DecodeString(a.Payload)
	if err != nil {
		return fmt.Errorf("ungueltiges Base64: %w", err)
	}
	// Statusabfrage und Druckdaten teilen eine Verbindung: Drucker mit nur einem
	// TCP-Slot können die zweite Verbindung sonst noch ablehnen.
	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, "tcp", net.JoinHostPort(a.ZielIP, f.port))
	if err != nil {
		return fmt.Errorf("drucker %s: nicht erreichbar: %w", a.ZielIP, err)
	}
	defer func() { _ = conn.Close() }()
	return f.druckeUeber(conn, a.ZielIP, escposData)
}

// druckeUeber prüft den Drucker, sendet die Daten über dieselbe Verbindung und lässt sich den
// Empfang bestätigen, wenn der Drucker Statusabfragen kennt.
func (f *druckerflotte) druckeUeber(conn net.Conn, ip string, escposData []byte) error {
	kennt, offen, err := f.checkPrinter(conn, ip)
	if err != nil {
		return fmt.Errorf("drucker %s: %w", ip, err)
	}
	if err := sendToPrinter(conn, escposData); err != nil {
		return fmt.Errorf("drucker %s: senden fehlgeschlagen: %w", ip, err)
	}
	if kennt {
		// A successful write only means the data left this process. The query travels behind the Bon,
		// so its answer proves that the printer has taken in all of it.
		_, ok, err := frageStatus(conn, 1, bestaetigungsTimeout)
		if err != nil {
			return fmt.Errorf("drucker %s: senden fehlgeschlagen: %w", ip, err)
		}
		if !ok {
			// The reset drops what the printer has not taken in: a printer that recovers would
			// otherwise finish this Bon and print it again on the next attempt.
			if tcp, istTCP := conn.(*net.TCPConn); istTCP {
				_ = tcp.SetLinger(0)
			}
			return fmt.Errorf("drucker %s: senden fehlgeschlagen: nicht bestaetigt", ip)
		}
	}
	if offen {
		warteAufSpaeteAntwort(conn)
	}
	return nil
}

// warteAufSpaeteAntwort reads the one status byte still outstanding. Left unread, it turns the
// close into a TCP reset, which discards the part of the Bon still in flight.
func warteAufSpaeteAntwort(conn net.Conn) {
	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.CloseWrite() // a printer that closes after the Bon ends the wait early
	}
	_ = conn.SetReadDeadline(time.Now().Add(readTimeout))
	_, _ = conn.Read(make([]byte, 1))
}

// Bits of the DLE EOT replies (Epson ESC/POS Command Reference); the other bits are fixed or unused here.
const (
	bitOffline        = 0x08 // n=1
	bitsPapierBaldAus = 0x0C // n=4, near-end sensor
	bitsPapierLeer    = 0x60 // n=4, end sensor
)

// checkPrinter asks for the offline status, then for the paper. Empty paper also takes a printer
// offline, so the paper is the reported cause. kennt says that the printer answers the offline
// query, offen that one answer is still outstanding.
func (f *druckerflotte) checkPrinter(conn net.Conn, ip string) (kennt, offen bool, err error) {
	status, ok, err := frageStatus(conn, 1, readTimeout)
	if err != nil {
		return false, false, err
	}
	if !ok {
		if f.hatGeantwortet(ip) {
			return false, false, errors.New("antwortet nicht mehr")
		}
		return false, true, nil
	}
	f.merkeAntwort(ip)

	papier, ok, err := frageStatus(conn, 4, readTimeout)
	if err != nil {
		return false, false, err
	}
	if ok && papier&bitsPapierLeer != 0 {
		return false, false, fmt.Errorf("papier leer (status=0x%02X)", papier)
	}
	if status&bitOffline != 0 {
		return false, false, fmt.Errorf("offline (status=0x%02X)", status)
	}
	if ok && papier&bitsPapierBaldAus != 0 {
		log.Printf("WARNUNG: Drucker %s meldet Papier fast leer", ip)
	}
	return true, !ok, nil
}

// frageStatus sends DLE EOT n; ok is false when no answer arrives within frist.
func frageStatus(conn net.Conn, n byte, frist time.Duration) (status byte, ok bool, err error) {
	if _, err := conn.Write([]byte{0x10, 0x04, n}); err != nil {
		return 0, false, fmt.Errorf("status-abfrage fehlgeschlagen: %w", err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(frist))
	antwort := make([]byte, 1)
	gelesen, _ := conn.Read(antwort)
	return antwort[0], gelesen == 1, nil
}

func sendToPrinter(conn net.Conn, data []byte) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return fmt.Errorf("set write deadline: %w", err)
	}
	_, err := conn.Write(data)
	return err
}
