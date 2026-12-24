import type { TSESignaturQueue, TSEStatus } from './TSEBackend'

export const TSE_TEST_WARNUNG =
  'Die TSE läuft in der Test-Umgebung: Belege sind steuerlich nicht gültig. Vor dem Kassieren auf LIVE umstellen.'

// TEST-Signaturen erfüllen § 146a AO nicht; die Umgebung ist im Schema ein freier String.
export function istTestUmgebung(tseStatus: TSEStatus | undefined): boolean {
  return tseStatus?.istKonfiguriert === true && tseStatus.umgebung === 'TEST'
}

// Ohne Antwort oder ohne Umgebung (fiskaly nicht erreichbar) ist offen, ob die TSE gültig signiert.
export function istTSEUnbekannt(tseStatus: TSEStatus | undefined): boolean {
  return (
    tseStatus === undefined ||
    (tseStatus.istKonfiguriert && tseStatus.umgebung === '')
  )
}

// Eingerichtet und nachweislich nicht in der Test-Umgebung.
export function istTSEBereit(
  tseStatus: TSEStatus | undefined,
): tseStatus is TSEStatus {
  return (
    tseStatus?.istKonfiguriert === true &&
    !istTSEUnbekannt(tseStatus) &&
    !istTestUmgebung(tseStatus)
  )
}

export interface TSEAmpel {
  fehler: boolean
  // Weder Fehler noch Normalzustand ist belegt.
  unbekannt: boolean
  // Unbekannt nur, weil die erste Antwort noch aussteht.
  laedt: boolean
  ueberschrift: string
  nichtKonfiguriert: boolean
  rueckstand: boolean
  signaturFehlgeschlagen: boolean
  testUmgebung: boolean
}

function ampelUeberschrift(ampel: Omit<TSEAmpel, 'ueberschrift'>): string {
  if (ampel.nichtKonfiguriert) return 'TSE ist nicht eingerichtet'
  if (ampel.signaturFehlgeschlagen || ampel.rueckstand) {
    return 'TSE braucht Aufmerksamkeit'
  }
  if (ampel.testUmgebung) return 'TSE läuft in der Test-Umgebung'
  if (ampel.laedt) return 'TSE wird geprüft'
  if (ampel.unbekannt) return 'TSE-Status unbekannt'
  return 'Ja — TSE signiert normal'
}

export function tseAmpel(
  tseStatus: TSEStatus | undefined,
  queue: TSESignaturQueue | undefined,
  laedt = false,
): TSEAmpel {
  const nichtKonfiguriert = tseStatus?.istKonfiguriert === false
  const rueckstand = !nichtKonfiguriert && queue?.rueckstandKritisch === true
  const signaturFehlgeschlagen =
    !nichtKonfiguriert && (queue?.fehlgeschlageneAuftraege ?? 0) > 0
  const testUmgebung = istTestUmgebung(tseStatus)
  const fehler =
    nichtKonfiguriert || rueckstand || signaturFehlgeschlagen || testUmgebung

  const unbekannt =
    !fehler && (istTSEUnbekannt(tseStatus) || queue === undefined)

  const ampel = {
    fehler,
    unbekannt,
    laedt: unbekannt && laedt,
    nichtKonfiguriert,
    rueckstand,
    signaturFehlgeschlagen,
    testUmgebung,
  }
  return { ...ampel, ueberschrift: ampelUeberschrift(ampel) }
}
