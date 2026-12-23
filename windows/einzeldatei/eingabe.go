package main

import (
	"bufio"
	"context"
	"io"
	"strings"
	"sync/atomic"
)

// eingabe liefert Zeilen von stdin nur, während jemand auf sie wartet: Ein Enter während des
// minutenlangen ersten Starts beantwortet keine spätere Frage.
type eingabe struct {
	wartet atomic.Bool
	zeilen chan string
}

func liesEingaben(r io.Reader) *eingabe {
	e := &eingabe{zeilen: make(chan string, 1)}
	go func() {
		defer close(e.zeilen)
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			// Wer die Schranke öffnet, nimmt genau eine Zeile.
			if e.wartet.CompareAndSwap(true, false) {
				e.zeilen <- strings.TrimSpace(scanner.Text())
			}
		}
	}()
	return e
}

// Zeile wartet auf eine Zeile; false heißt: stdin ist zu Ende oder ctx endete.
func (e *eingabe) Zeile(ctx context.Context) (string, bool) {
	e.wartet.Store(true)
	select {
	case zeile, ok := <-e.zeilen:
		return zeile, ok
	case <-ctx.Done():
		return "", false
	}
}

// Bestaetigen wartet auf Enter; ein geschlossenes stdin zählt wie Enter, wenn ctx noch läuft.
func (e *eingabe) Bestaetigen(ctx context.Context) bool {
	e.Zeile(ctx)
	return ctx.Err() == nil
}
