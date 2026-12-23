package transport

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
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

// druckerflotte remembers what each printer has done since the relay started. Some ESC/POS printers
// never answer a status query, others only before a Bon; silence is a fault only for one that did answer.
type druckerflotte struct {
	port    string
	mu      sync.Mutex
	drucker map[string]druckerwissen // key: printer IP
}

type druckerwissen struct {
	antwortet  bool // has answered a query before a Bon
	bestaetigt bool // has answered the query behind a Bon
	schwieg    bool // has left the query behind a Bon unanswered
}

func (f *druckerflotte) wissen(ip string) druckerwissen {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.drucker[ip]
}

func (f *druckerflotte) merke(ip string, aendere func(*druckerwissen)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.drucker == nil {
		f.drucker = make(map[string]druckerwissen)
	}
	w := f.drucker[ip]
	aendere(&w)
	f.drucker[ip] = w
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
	kennt, ausstehend, err := f.checkPrinter(conn, ip)
	if err != nil {
		return fmt.Errorf("drucker %s: %w", ip, err)
	}
	if err := sendToPrinter(conn, escposData); err != nil {
		return fmt.Errorf("drucker %s: senden fehlgeschlagen: %w", ip, err)
	}
	if kennt {
		ok, err := f.lassBestaetigen(conn, ip)
		if err != nil {
			return fmt.Errorf("drucker %s: senden fehlgeschlagen: %w", ip, err)
		}
		if !ok {
			ausstehend++
		}
	}
	leere(conn, ausstehend)
	return nil
}

// lassBestaetigen queries the status behind the Bon: a successful write only means the data left
// this process, the answer proves that the printer has taken in all of it. ok is false for a
// printer that stays silent and has never confirmed a Bon.
func (f *druckerflotte) lassBestaetigen(conn net.Conn, ip string) (ok bool, err error) {
	wissen := f.wissen(ip)
	frist := bestaetigungsTimeout
	if wissen.schwieg && !wissen.bestaetigt {
		frist = readTimeout // every further Bon would otherwise wait the full time
	}
	_, ok, err = frageStatus(conn, 1, frist)
	switch {
	case ok:
		f.merke(ip, func(w *druckerwissen) { w.bestaetigt = true })
		return true, nil
	case err != nil && (wissen.bestaetigt || !errors.Is(err, io.EOF)):
		return false, err
	case !wissen.bestaetigt:
		f.merke(ip, func(w *druckerwissen) { w.schwieg = true })
		return false, nil
	}
	// The reset drops the part of the Bon that has not reached the printer's network stack. What
	// has, usually a whole Bon, still prints when the printer recovers, and the next attempt prints it again.
	if tcp, istTCP := conn.(*net.TCPConn); istTCP {
		_ = tcp.SetLinger(0)
	}
	return false, errors.New("nicht bestaetigt")
}

// nachlauf waits for bytes a printer sends unasked, such as an automatic status.
const nachlauf = 50 * time.Millisecond

// leere reads the outstanding status answers and whatever else has arrived. Left unread, a byte
// turns the close into a TCP reset, which discards the part of the Bon still in flight.
func leere(conn net.Conn, ausstehend int) {
	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.CloseWrite() // a printer that closes after the Bon ends the wait early
	}
	for range ausstehend {
		if _, ok, _ := liesStatus(conn, readTimeout); !ok {
			break
		}
	}
	_ = conn.SetReadDeadline(time.Now().Add(nachlauf))
	_, _ = io.Copy(io.Discard, conn)
}

// Bits of the DLE EOT replies (Epson ESC/POS Command Reference); the other bits are fixed or unused here.
const (
	bitOffline        = 0x08 // n=1
	bitsPapierBaldAus = 0x0C // n=4, near-end sensor
	bitsPapierLeer    = 0x60 // n=4, end sensor

	// Every reply has bits 1 and 4 set, bits 0 and 7 clear. An automatic status and XON/XOFF do not.
	maskeAntwort = 0x93
	festeBits    = 0x12
)

// checkPrinter asks for the offline status, then for the paper. Empty paper also takes a printer
// offline, so the paper is the reported cause. kennt says that the printer answers the offline
// query, ausstehend counts the queries still unanswered.
func (f *druckerflotte) checkPrinter(conn net.Conn, ip string) (kennt bool, ausstehend int, err error) {
	status, ok, err := frageStatus(conn, 1, readTimeout)
	if err != nil {
		return false, 0, err
	}
	if !ok {
		if f.wissen(ip).antwortet {
			return false, 0, errors.New("antwortet nicht mehr")
		}
		return false, 1, nil
	}
	f.merke(ip, func(w *druckerwissen) { w.antwortet = true })

	papier, ok, err := frageStatus(conn, 4, readTimeout)
	if err != nil {
		return false, 0, err
	}
	if ok && papier&bitsPapierLeer != 0 {
		return false, 0, fmt.Errorf("papier leer (status=0x%02X)", papier)
	}
	if status&bitOffline != 0 {
		return false, 0, fmt.Errorf("offline (status=0x%02X)", status)
	}
	if ok && papier&bitsPapierBaldAus != 0 {
		log.Printf("WARNUNG: Drucker %s meldet Papier fast leer", ip)
	}
	if !ok {
		ausstehend = 1
	}
	return true, ausstehend, nil
}

// frageStatus sends DLE EOT n; ok is false when no answer arrives within frist.
func frageStatus(conn net.Conn, n byte, frist time.Duration) (status byte, ok bool, err error) {
	if _, err := conn.Write([]byte{0x10, 0x04, n}); err != nil {
		return 0, false, fmt.Errorf("status-abfrage fehlgeschlagen: %w", err)
	}
	status, ok, err = liesStatus(conn, frist)
	if err != nil {
		return 0, false, fmt.Errorf("status-abfrage fehlgeschlagen: %w", err)
	}
	return status, ok, nil
}

// liesStatus skips every byte that is no DLE EOT reply. A timeout is no error, a closed connection is.
func liesStatus(conn net.Conn, frist time.Duration) (status byte, ok bool, err error) {
	_ = conn.SetReadDeadline(time.Now().Add(frist))
	gelesen := make([]byte, 1)
	for {
		if _, err := conn.Read(gelesen); errors.Is(err, os.ErrDeadlineExceeded) {
			return 0, false, nil
		} else if err != nil {
			return 0, false, err
		}
		if gelesen[0]&maskeAntwort == festeBits {
			return gelesen[0], true, nil
		}
	}
}

func sendToPrinter(conn net.Conn, data []byte) error {
	if err := conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return fmt.Errorf("set write deadline: %w", err)
	}
	_, err := conn.Write(data)
	return err
}
