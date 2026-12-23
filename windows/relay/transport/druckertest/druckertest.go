// Package druckertest is an ESC/POS network printer with adjustable faults. Only test files import it.
package druckertest

import (
	"bytes"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// Schnitt ends every complete Bon (GS V B 0).
const Schnitt = "\x1DVB\x00"

// empfangspuffer is about the size a small printer offers.
const empfangspuffer = 2304

// Verhalten is the state of the printer; the zero value is ready and answers.
type Verhalten struct {
	Offline        bool // also set while the cover is open
	PapierFastLeer bool
	PapierLeer     bool
	Stumm          bool // prints, but answers no status query
	StummNachDaten bool // answers no status query once print data has arrived
	AutoStatus     bool // sends an Automatic Status Back (GS a) on every new connection
	LehntAb        bool // refuses the connection

	HaengtNach   int           // stops reading after this many bytes of the Bon until the next Setze
	HaengtAbBon  int           // first Bon HaengtNach applies to, counted from 0
	BrichtAbNach int           // resets the connection after this many bytes of the Bon
	Pause        time.Duration // before every read of up to 1000 bytes
}

func (v Verhalten) schweigt(datenDa bool) bool {
	return v.Stumm || v.StummNachDaten && datenDa
}

// Drucker listens on 127.0.0.1.
type Drucker struct {
	t    *testing.T
	port int

	offen     sync.WaitGroup // connections
	mu        sync.Mutex
	verhalten Verhalten
	verstummt bool // Stumm from the end of the next Bon
	listener  *net.TCPListener
	conns     []net.Conn
	geaendert chan struct{} // closed by the next Setze
	bons      []string      // what each connection delivered, without status queries
}

// Neu starts a printer that stops with the test.
func Neu(t *testing.T, v Verhalten) *Drucker {
	t.Helper()
	d := &Drucker{t: t, geaendert: make(chan struct{})}
	d.lausche()
	d.Setze(v)
	t.Cleanup(func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		_ = d.listener.Close()
		for _, conn := range d.conns {
			_ = conn.Close()
		}
	})
	return d
}

func (d *Drucker) Port() string { return strconv.Itoa(d.port) }

// Bons waits until every connection has ended and returns what each one with print data delivered.
func (d *Drucker) Bons() []string {
	d.offen.Wait()
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.bons...)
}

// Setze changes the behaviour for every connection from now on.
func (d *Drucker) Setze(v Verhalten) {
	d.t.Helper()
	d.mu.Lock()
	lauschtNicht := d.verhalten.LehntAb
	d.verhalten = v
	close(d.geaendert)
	d.geaendert = make(chan struct{})
	listener := d.listener
	d.mu.Unlock()
	if v.LehntAb {
		_ = listener.Close()
	} else if lauschtNicht {
		d.lausche()
	}
}

// VerstummeNachBon silences the printer once the current or next Bon is complete.
func (d *Drucker) VerstummeNachBon() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.verstummt = true
}

func (d *Drucker) lausche() {
	d.t.Helper()
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: d.port})
	if err != nil {
		d.t.Fatalf("Drucker: %v", err)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.listener = listener
	d.port = listener.Addr().(*net.TCPAddr).Port
	go func() {
		for {
			conn, err := listener.AcceptTCP()
			if err != nil {
				return
			}
			d.mu.Lock()
			d.conns = append(d.conns, conn)
			v, geaendert := d.verhalten, d.geaendert
			d.mu.Unlock()
			d.offen.Go(func() { d.bediene(conn, v, geaendert) })
		}
	}()
}

// bediene answers DLE EOT n as soon as it arrives, as a printer does, and collects the rest as print data.
func (d *Drucker) bediene(conn *net.TCPConn, v Verhalten, geaendert <-chan struct{}) {
	_ = conn.SetReadBuffer(empfangspuffer)
	if v.AutoStatus {
		_, _ = conn.Write([]byte{0x10, 0, 0, 0})
	}
	bon := -1
	var offen []byte
	puffer := make([]byte, 1000)
	for {
		time.Sleep(v.Pause)
		n, err := conn.Read(puffer)
		offen = append(offen, puffer[:n]...)
		var daten, abfragen []byte
		daten, abfragen, offen = trenneAbfragen(offen)
		laenge := 0
		if len(daten) > 0 {
			bon, laenge = d.sammle(bon, daten)
		}
		for _, abfrage := range abfragen {
			if !v.schweigt(bon >= 0) {
				_, _ = conn.Write([]byte{Status(abfrage, v)})
			}
		}
		switch {
		case v.HaengtNach > 0 && laenge >= v.HaengtNach && bon >= v.HaengtAbBon:
			select {
			case <-geaendert:
				v.HaengtNach = 0
			case <-d.t.Context().Done():
				return
			}
		case v.BrichtAbNach > 0 && laenge >= v.BrichtAbNach:
			_ = conn.SetLinger(0)
			_ = conn.Close()
			return
		case err != nil:
			if errors.Is(err, io.EOF) {
				_ = conn.Close()
			}
			return
		}
	}
}

func (d *Drucker) sammle(bon int, daten []byte) (index, laenge int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if bon < 0 {
		bon = len(d.bons)
		d.bons = append(d.bons, "")
	}
	d.bons[bon] += string(daten)
	if d.verstummt && strings.HasSuffix(d.bons[bon], Schnitt) {
		d.verstummt, d.verhalten.Stumm = false, true
	}
	return bon, len(d.bons[bon])
}

// trenneAbfragen splits the n of every DLE EOT n from the print data; a query cut off at the end
// stays in rest.
func trenneAbfragen(roh []byte) (daten, abfragen, rest []byte) {
	for {
		i := bytes.Index(roh, []byte{0x10})
		if i < 0 {
			return append(daten, roh...), abfragen, nil
		}
		daten = append(daten, roh[:i]...)
		if len(roh) < i+3 {
			return daten, abfragen, append([]byte(nil), roh[i:]...)
		}
		if roh[i+1] != 0x04 {
			daten = append(daten, roh[i])
			roh = roh[i+1:]
			continue
		}
		abfragen = append(abfragen, roh[i+2])
		roh = roh[i+3:]
	}
}

// Status builds the reply to DLE EOT n. Bits 1 and 4 are always set, bits 0 and 7 never:
// https://download4.epson.biz/sec_pubs/pos/reference_en/escpos/commands.html
func Status(n byte, v Verhalten) byte {
	const fest = 1<<1 | 1<<4
	status := byte(fest)
	switch n {
	case 1:
		if v.Offline || v.PapierLeer {
			status |= 1 << 3
		}
	case 4:
		if v.PapierFastLeer || v.PapierLeer {
			status |= 1<<2 | 1<<3
		}
		if v.PapierLeer {
			status |= 1<<5 | 1<<6
		}
	}
	return status
}
