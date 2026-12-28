package kasse

import (
	"errors"
	"testing"
)

func TestNewKassensitzungEroeffnetEvent_ErlaubtNullBetrag(t *testing.T) {
	event, err := NewKassensitzungEroeffnetEvent(KassensitzungSubject(1), 1, "TestUser", "2026-07-09", "ops-smoke", 0)
	if err != nil {
		t.Fatalf("expected no error for betragCents 0, got %v", err)
	}
	if event.Type != string(EventTypeKassensitzungEroeffnetV1) {
		t.Errorf("expected type %s, got %s", EventTypeKassensitzungEroeffnetV1, event.Type)
	}
}

func TestNewKassensitzungEroeffnetEvent_LehntNegativenBetragAb(t *testing.T) {
	_, err := NewKassensitzungEroeffnetEvent(KassensitzungSubject(1), 1, "TestUser", "2026-07-09", "ops-smoke", -1)
	if err == nil {
		t.Fatal("expected error for negative betragCents, got nil")
	}
	if !errors.Is(err, ErrEventDatenUngueltig) {
		t.Errorf("expected ErrEventDatenUngueltig, got %v", err)
	}
}

func TestNewKassensturzDurchgefuehrtEvent_ErlaubtNullIstBestand(t *testing.T) {
	event, err := NewKassensturzDurchgefuehrtEvent(KassensitzungSubject(1), 1, "TestUser", 0, 0, 0)
	if err != nil {
		t.Fatalf("expected no error for istBestandCents 0, got %v", err)
	}
	if event.Type != string(EventTypeKassensturzDurchgefuehrtV1) {
		t.Errorf("expected type %s, got %s", EventTypeKassensturzDurchgefuehrtV1, event.Type)
	}
}

func TestNewKassensturzDurchgefuehrtEvent_LehntNegativenIstBestandAb(t *testing.T) {
	_, err := NewKassensturzDurchgefuehrtEvent(KassensitzungSubject(1), 1, "TestUser", 100, -1, -101)
	if err == nil {
		t.Fatal("expected error for negative istBestandCents, got nil")
	}
	if !errors.Is(err, ErrEventDatenUngueltig) {
		t.Errorf("expected ErrEventDatenUngueltig, got %v", err)
	}
}
