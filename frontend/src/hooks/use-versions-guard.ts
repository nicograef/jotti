import { useEffect, useRef, useState } from 'react'

import { useAnzahlOffeneVorgaenge } from '@/hooks/use-anzahl-offene-vorgaenge'
import { useVersion } from '@/hooks/use-version'
import { Seite } from '@/lib/reload'
import { CLIENT_VERSION, istVersionsabweichung } from '@/lib/version'

/**
 * `sessionStorage`: Der Vermerk soll den Reload überleben, nicht das Schließen des Tabs.
 */
export const RELOAD_VERMERK_SCHLUESSEL = 'JOTTI_RELOAD_ZIELVERSION'

/**
 * `wartet`: mismatch with an open Vorgang; the reload follows once the register is empty.
 * `gebremst`: a reload had no effect, so this client no longer reloads on its own.
 */
export type VersionsZustand = 'aus' | 'laedt' | 'wartet' | 'gebremst'

/** Without this brake the update window loops forever (docs/handbuch.md §6.8, Schleifenbremse). */
function bremseAuswerten(clientVersion: string): boolean {
  const zielVersion = sessionStorage.getItem(RELOAD_VERMERK_SCHLUESSEL)
  return zielVersion !== null && zielVersion !== clientVersion
}

function bestimmeVersionsZustand(
  clientVersion: string,
  serverVersion: string | undefined,
  gebremst: boolean,
  anzahlOffeneVorgaenge: number,
): VersionsZustand {
  // undefined heißt: keine beantwortete Abfrage. Ein Serverneustart lässt sie
  // scheitern und darf keinen Reload erzwingen, nur ein Versionswechsel.
  if (serverVersion === undefined) return 'aus'
  if (!istVersionsabweichung(clientVersion, serverVersion)) return 'aus'
  if (gebremst) return 'gebremst'
  if (anzahlOffeneVorgaenge > 0) return 'wartet'
  return 'laedt'
}

/** Erzwingt den Reload bei verschiedenen Releases, aber nie über einen offenen Vorgang hinweg. */
export function useVersionsGuard(): VersionsZustand {
  const serverVersion = useVersion()
  const anzahlOffeneVorgaenge = useAnzahlOffeneVorgaenge()
  const [gebremst, setGebremst] = useState(() =>
    bremseAuswerten(CLIENT_VERSION),
  )
  const bereitsGeladen = useRef(false)

  // After a rollback or forward fix the client differs from the noted target. Clearing only on an
  // exact match would leave the note for the tab's lifetime and disarm every later detection.
  const einigMitServer =
    serverVersion !== undefined &&
    !istVersionsabweichung(CLIENT_VERSION, serverVersion)

  // An installed jotti tab stays open for weeks, so the flag falls with the note. No loop can
  // follow, since a loop needs a mismatch.
  if (gebremst && einigMitServer) setGebremst(false)

  const versionsZustand = bestimmeVersionsZustand(
    CLIENT_VERSION,
    serverVersion,
    gebremst,
    anzahlOffeneVorgaenge,
  )

  useEffect(() => {
    if (!einigMitServer) return
    sessionStorage.removeItem(RELOAD_VERMERK_SCHLUESSEL)
  }, [einigMitServer])

  useEffect(() => {
    // Die Prüfung auf undefined ist nur der Typnachweis: `laedt` setzt eine Antwort voraus.
    if (versionsZustand !== 'laedt' || serverVersion === undefined) return
    // Bis zum Entladen kann der Effekt erneut laufen; ein zweiter Reload darf nie folgen.
    if (bereitsGeladen.current) return

    bereitsGeladen.current = true
    sessionStorage.setItem(RELOAD_VERMERK_SCHLUESSEL, serverVersion)
    Seite.neuLaden()
  }, [versionsZustand, serverVersion])

  return versionsZustand
}
