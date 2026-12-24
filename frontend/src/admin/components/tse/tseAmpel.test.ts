import { describe, expect, it } from 'vitest'

import { tseAmpel } from './tseAmpel'
import type { TSESignaturQueue, TSEStatus } from './TSEBackend'

function queue(overrides: Partial<TSESignaturQueue> = {}): TSESignaturQueue {
  return {
    offeneAuftraege: 3,
    fehlgeschlageneAuftraege: 0,
    letzterFehler: '',
    rueckstandSekunden: 12,
    rueckstandKritisch: false,
    signaturenProMinute: 20,
    signierdauerP95Sekunden: 1.2,
    ...overrides,
  }
}

const konfiguriert: TSEStatus = { umgebung: 'LIVE', istKonfiguriert: true }

describe('tseAmpel', () => {
  it('meldet den grünen Normalzustand bei konfigurierter TSE ohne Rückstand', () => {
    const ampel = tseAmpel(konfiguriert, queue())
    expect(ampel.fehler).toBe(false)
    expect(ampel.ueberschrift).toBe('Ja — TSE signiert normal')
  })

  it('meldet einen Fehler, wenn die TSE nicht konfiguriert ist', () => {
    const ampel = tseAmpel({ umgebung: '', istKonfiguriert: false }, queue())
    expect(ampel.fehler).toBe(true)
    expect(ampel.ueberschrift).toBe('TSE ist nicht eingerichtet')
  })

  it('meldet einen Fehler bei fehlgeschlagenen Signaturen', () => {
    const ampel = tseAmpel(konfiguriert, queue({ fehlgeschlageneAuftraege: 2 }))
    expect(ampel.fehler).toBe(true)
    expect(ampel.ueberschrift).toBe('TSE braucht Aufmerksamkeit')
  })

  it('meldet einen Fehler bei einem kritischen Rückstand', () => {
    const ampel = tseAmpel(
      konfiguriert,
      queue({ rueckstandSekunden: 60, rueckstandKritisch: true }),
    )
    expect(ampel.fehler).toBe(true)
    expect(ampel.ueberschrift).toBe('TSE braucht Aufmerksamkeit')
  })

  it('meldet einen Fehler bei einer TSE in der Test-Umgebung', () => {
    const ampel = tseAmpel({ umgebung: 'TEST', istKonfiguriert: true }, queue())
    expect(ampel.fehler).toBe(true)
    expect(ampel.testUmgebung).toBe(true)
    expect(ampel.ueberschrift).toBe('TSE läuft in der Test-Umgebung')
  })

  it.each([
    ['ohne Antwort zum Status', undefined, queue()],
    ['ohne lesbare Umgebung', { umgebung: '', istKonfiguriert: true }, queue()],
    ['ohne Antwort zur Warteschlange', konfiguriert, undefined],
  ])('behauptet %s weder Grün noch Rot', (_fall, status, warteschlange) => {
    const ampel = tseAmpel(status, warteschlange)
    expect(ampel.unbekannt).toBe(true)
    expect(ampel.fehler).toBe(false)
    expect(ampel.ueberschrift).toBe('TSE-Status unbekannt')
  })

  it('meldet fehlgeschlagene Signaturen auch bei unbekanntem Status', () => {
    const ampel = tseAmpel(undefined, queue({ fehlgeschlageneAuftraege: 2 }))
    expect(ampel.unbekannt).toBe(false)
    expect(ampel.ueberschrift).toBe('TSE braucht Aufmerksamkeit')
  })
})
