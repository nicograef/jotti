import {
  beschreibeFehlBons,
  type FehlgeschlagenerDruckauftrag,
} from '@/admin/components/druck/DruckstationBackend'
import {
  useDruckerEingerichtet,
  useFehlgeschlageneDruckauftraege,
} from '@/admin/components/druck/hooks'
import {
  useAktiveKassensitzung,
  useKassenbestand,
} from '@/admin/components/kasse/hooks'
import {
  useAbgeschlosseneKassensitzungen,
  useLiveReporting,
} from '@/admin/components/reporting/hooks'
import { useTSEAmpel } from '@/admin/components/tse/hooks'
import {
  TSE_TEST_WARNUNG,
  type TSEAmpel,
} from '@/admin/components/tse/tseAmpel'
import { formatAnzahl, formatEuro, formatUhrzeit } from '@/lib/utils'

import { ErststartListe } from './ErststartListe'
import { LiveReportingSection } from './LiveReportingSection'
import { UebersichtStatusZeile } from './UebersichtStatusZeile'

// Solange noch keine Kassensitzung abgeschlossen und keine aktiv ist, führt die
// Erststart-Liste; nach dem ersten Abschluss kennt der Verein den Weg.
function useErststart(): { erststart: boolean; isPending: boolean } {
  const aktive = useAktiveKassensitzung()
  const abgeschlossene = useAbgeschlosseneKassensitzungen()
  return {
    erststart:
      aktive.kassensitzung === null &&
      !aktive.isLoadingError &&
      abgeschlossene.kassensitzungen.length === 0 &&
      !abgeschlossene.isLoadingError,
    isPending: aktive.isPending || abgeschlossene.isPending,
  }
}

function tseTitel({ fehler, unbekannt, laedt }: TSEAmpel): string {
  if (fehler) return 'TSE benötigt Aufmerksamkeit'
  if (laedt) return 'TSE wird geprüft'
  return unbekannt ? 'TSE-Status unbekannt' : 'TSE signiert'
}

function tseText({
  unbekannt,
  laedt,
  nichtKonfiguriert,
  signaturFehlgeschlagen,
  rueckstand,
  testUmgebung,
  queue,
}: ReturnType<typeof useTSEAmpel>): string {
  if (laedt) return 'TSE-Status wird geladen'
  if (unbekannt) return 'Gerade nicht abrufbar'
  if (nichtKonfiguriert) return 'Nicht konfiguriert'
  if (signaturFehlgeschlagen) {
    return `${formatAnzahl(queue?.fehlgeschlageneAuftraege ?? 0, 'Vorgang konnte', 'Vorgänge konnten')} nicht signiert werden`
  }
  const offene = queue?.offeneAuftraege ?? 0
  if (rueckstand) {
    return `${formatAnzahl(offene, 'Vorgang wartet', 'Vorgänge warten')} auf Signatur`
  }
  if (testUmgebung) return TSE_TEST_WARNUNG
  return `${formatAnzahl(offene, 'Vorgang', 'Vorgänge')} in Warteschlange (normal)`
}

function druckStatus(
  fehlgeschlagen: FehlgeschlagenerDruckauftrag[],
  { druckerEingerichtet, isPending }: ReturnType<typeof useDruckerEingerichtet>,
): { fehler: boolean; neutral: boolean; titel: string; text: string } {
  if (fehlgeschlagen.length > 0) {
    const { singular, plural } = beschreibeFehlBons(
      fehlgeschlagen.map((auftrag) => auftrag.bonArt),
    )
    return {
      fehler: true,
      neutral: false,
      titel: `${formatAnzahl(fehlgeschlagen.length, singular, plural)} nicht gedruckt`,
      text: 'Drucker prüfen',
    }
  }
  if (druckerEingerichtet === false) {
    return {
      fehler: false,
      neutral: true,
      titel: 'Kein Drucker eingerichtet',
      text: 'Bons und Belege werden nicht gedruckt',
    }
  }
  if (druckerEingerichtet === undefined) {
    return {
      fehler: false,
      neutral: true,
      titel: isPending ? 'Drucker wird geprüft' : 'Druckerstatus unbekannt',
      text: isPending
        ? 'Druckeinstellungen werden geladen'
        : 'Druckeinstellungen nicht geladen',
    }
  }
  return {
    fehler: false,
    neutral: false,
    titel: 'Drucker bereit',
    text: 'Alle Bons gedruckt',
  }
}

export function AdminDashboardPage() {
  const {
    liveData,
    isPending: liveLoading,
    isError: liveFehler,
    dataUpdatedAt,
    refetch,
  } = useLiveReporting()
  const { kassensitzung, abschlussUnterbrochen } = useAktiveKassensitzung()
  const { erststart, isPending: erststartLaedt } = useErststart()
  const { kassenbestand } = useKassenbestand(kassensitzung?.zNr ?? null)
  const { druckauftraege } = useFehlgeschlageneDruckauftraege()
  const drucker = useDruckerEingerichtet()

  const tse = useTSEAmpel()
  const druck = druckStatus(druckauftraege, drucker)

  // Beide Angaben stammen aus eigenen Queries; fehlt eine, entfällt nur ihr
  // Teil (kein hängendes „seit " ohne Zeit).
  const kasseTeile = [
    kassensitzung &&
      `Kassentag seit ${formatUhrzeit(kassensitzung.eroeffnetAm)}`,
    kassenbestand !== null &&
      `Soll-Bestand ${formatEuro(kassenbestand.sollBestandCents)}`,
  ].filter((teil): teil is string => typeof teil === 'string')
  const kasseText = kasseTeile.length > 0 ? kasseTeile.join(' · ') : 'geöffnet'

  const kasseTitel = abschlussUnterbrochen
    ? 'Abschluss unterbrochen'
    : 'Kasse offen'

  return (
    <LiveReportingSection
      liveData={liveData}
      loading={liveLoading || (liveData === null && erststartLaedt)}
      leerzustand={erststart ? <ErststartListe /> : undefined}
      fehler={liveFehler}
      dataUpdatedAt={dataUpdatedAt}
      onRefresh={() => void refetch()}
      statusZeile={
        liveData !== null && (
          <UebersichtStatusZeile
            kasseTitel={kasseTitel}
            kasseFehler={abschlussUnterbrochen}
            kasseText={kasseText}
            tseFehler={tse.fehler}
            tseNeutral={tse.unbekannt}
            tseTitel={tseTitel(tse)}
            tseText={tseText(tse)}
            druckFehler={druck.fehler}
            druckNeutral={druck.neutral}
            druckTitel={druck.titel}
            druckText={druck.text}
          />
        )
      }
    />
  )
}
