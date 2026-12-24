import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useParams } from 'react-router'

import { LadefehlerAlert } from '@/components/common/LadefehlerAlert'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useCountUp } from '@/hooks/use-count-up'
import { useErfolgsPop } from '@/hooks/use-erfolgs-pop'
import { useErstAufbau } from '@/hooks/use-erst-aufbau'
import { useIsMobile } from '@/hooks/use-mobile'
import { useVorgang, type Vorgang } from '@/hooks/use-vorgang'
import { formatEuro } from '@/lib/utils'

import { toMengen } from '../drawerUtils'
import { ErfolgsPop } from '../ErfolgsPop'
import { PFANDRUECKGABE_HISTORIE_KEY } from '../pfand/hooks'
import type { PfandVorgang } from '../pfand/pfandAuswahl'
import { PfandrueckgabenAbschnitt } from '../pfand/PfandrueckgabenAbschnitt'
import { useAktiveProdukte } from '../produkt/hooks'
import { dockFreiraum, ServiceDock } from '../ServiceDock'
import { BestellungTab } from './BestellungTab'
import { AKTIVE_TISCHE_KEY, useTischHistorie, useTischState } from './hooks'
import type { TischSession, UnbezahltePosition } from './Tisch'
import { TischHistorie } from './TischHistorie'
import { ZahlungTab } from './ZahlungTab'

// Gibt `null` zurück, wenn nichts zu deckeln ist: der State-Abgleich im Render
// löst sonst bei jedem Durchlauf ein setAll aus und dreht eine Render-Schleife.
function deckeleAuswahl(
  auswahl: Record<string, number>,
  obergrenzen: Record<string, number>,
): Record<string, number> | null {
  let geaendert = false
  const gedeckelt: Record<string, number> = {}
  for (const [positionId, menge] of Object.entries(auswahl)) {
    const obergrenze = obergrenzen[positionId] ?? 0
    if (obergrenze <= 0) {
      geaendert = true
      continue
    }
    if (menge > obergrenze) {
      gedeckelt[positionId] = obergrenze
      geaendert = true
    } else {
      gedeckelt[positionId] = menge
    }
  }
  return geaendert ? gedeckelt : null
}

// Der key-Wechsel remountet StatusBadgeInhalt, das seine Pop-Entscheidung beim
// Mount einfriert: der erste Aufbau poppt nicht, jeder spätere Wert poppt.
function TischStatusBadge({ anzahlUnbezahlt }: { anzahlUnbezahlt: number }) {
  const erstAufbau = useErstAufbau(true)
  return (
    <StatusBadgeInhalt
      key={anzahlUnbezahlt}
      anzahlUnbezahlt={anzahlUnbezahlt}
      animieren={!erstAufbau}
    />
  )
}

function StatusBadgeInhalt({
  anzahlUnbezahlt,
  animieren,
}: {
  anzahlUnbezahlt: number
  animieren: boolean
}) {
  const [poppen] = useState(animieren)
  const popKlasse = poppen ? 'animate-pop' : undefined

  return anzahlUnbezahlt > 0 ? (
    <Badge variant="warn" className={popKlasse}>
      {anzahlUnbezahlt} unbezahlt
    </Badge>
  ) : (
    <Badge className={popKlasse}>Alles bezahlt</Badge>
  )
}

const GELEERT_HINWEIS = {
  gebucht: 'Letzte Zahlung wohl gebucht. Sieh in der Historie nach.',
  vergeben: 'Diese Auswahl ist nicht mehr offen. Sieh in der Historie nach.',
}

function hatMengen(mengen: Record<string, number>): boolean {
  return Object.values(mengen).some((menge) => menge > 0)
}

// `unbezahlt` ist null, solange der Tisch noch nie geladen war.
function useKassierVorgang(
  tischId: number,
  unbezahlt: UnbezahltePosition[] | null,
  pfandVorgang: PfandVorgang,
): { kassieren: Vorgang<string>; hinweis: string | null } {
  const unbezahlteMengen = toMengen(unbezahlt ?? [])
  const kassieren = useVorgang<string>(
    { art: 'zahlung', tischId },
    (positionId) => unbezahlteMengen[positionId] ?? 0,
  )

  // Der useMengen-`max` deckelt nur beim `add`, nicht die gespeicherte Auswahl:
  // schrumpft die unbezahlte Menge einer ausgewählten Position (z. B. Refetch
  // nach einer Stornierung), wird sie hier im Render abgeglichen.
  // Vor dem Laden sind die unbezahlten Mengen leer; die Auswahl ginge verloren.
  const gedeckelteAuswahl =
    unbezahlt === null
      ? null
      : deckeleAuswahl(kassieren.steuerung.mengen, unbezahlteMengen)
  // Warum ein neuer Stand die Auswahl geleert hat; gilt bis zur nächsten Auswahl.
  const [geleert, setGeleert] = useState<'gebucht' | 'vergeben' | null>(null)
  const { zustand } = kassieren
  const hatteAuswahl = hatMengen(kassieren.steuerung.mengen)
  if (gedeckelteAuswahl && zustand === 'frei') {
    kassieren.steuerung.setAll(gedeckelteAuswahl)
    if (hatteAuswahl && !hatMengen(gedeckelteAuswahl)) {
      // Das Pfand gehörte zu dieser Zahlung. Bliebe es, würde aus dem Kassieren-Knopf
      // unter dem Finger eine Auszahlung.
      if (pfandVorgang.zustand === 'frei') pfandVorgang.steuerung.reset()
      setGeleert('vergeben')
    }
  } else if (gedeckelteAuswahl && zustand === 'ungeklaert') {
    // Schrumpft sie nach einem Versuch ohne Antwort, ist er wohl gebucht, samt dem
    // verrechneten Pfand. Der Rest wäre eine neue Zahlung oder Auszahlung.
    kassieren.steuerung.reset()
    pfandVorgang.steuerung.reset()
    setGeleert('gebucht')
  } else if (geleert !== null && hatteAuswahl) {
    setGeleert(null)
  }

  return {
    kassieren,
    hinweis: geleert === null ? null : GELEERT_HINWEIS[geleert],
  }
}

function TischKopf({
  state,
  laedt,
  ueberholt,
}: {
  state: TischSession
  laedt: boolean
  ueberholt: boolean
}) {
  const animierterSaldo = useCountUp(state.saldoCents)

  return (
    <div className="flex items-start justify-between gap-4">
      <div className="flach:flex flach:items-center flach:gap-3">
        {laedt ? (
          <Skeleton className="h-7 w-40" />
        ) : (
          <>
            <h1 className="font-heading text-[22px] font-semibold leading-tight">
              {state.tischName}
            </h1>
            <div
              className="mt-1.5 flex flach:mt-0"
              style={{ visibility: ueberholt ? 'hidden' : undefined }}
            >
              <TischStatusBadge
                anzahlUnbezahlt={state.unbezahltePositionen.length}
              />
            </div>
          </>
        )}
      </div>
      <div className="text-right">
        <div className="text-[11px] font-medium uppercase tracking-[0.04em] text-muted-foreground">
          Offen
        </div>
        {laedt || ueberholt ? (
          <Skeleton className="ml-auto h-7 w-20" />
        ) : (
          <div
            data-slot="tisch-saldo"
            className="text-xl font-bold tabular-nums"
          >
            {formatEuro(animierterSaldo)}
          </div>
        )}
      </div>
    </div>
  )
}

// Der key gibt jedem Tisch eigenen Zustand: Korb, Auswahl und Kommentar kommen
// aus der Ablage seines Tischs.
export function TischPage() {
  const { tischId } = useParams<{ tischId: string }>()
  return <TischSeite key={tischId} tischId={Number(tischId)} />
}

function TischSeite({ tischId }: { tischId: number }) {
  const isMobile = useIsMobile()
  const {
    state,
    isPending: stateLoading,
    isLoadingError: stateError,
    refetch: reloadState,
    ueberholt,
    ladeNachBuchung,
  } = useTischState(tischId)
  const {
    isPending: produkteLoading,
    isLoadingError: produkteError,
    produkte,
    pfandProdukte,
    refetch: reloadProdukte,
  } = useAktiveProdukte()
  const {
    isPending: historieLoading,
    isLoadingError: historieError,
    historie,
    refetch: reloadHistorie,
  } = useTischHistorie(tischId)

  const queryClient = useQueryClient()
  const reload = () => {
    void reloadState()
    void reloadHistorie()
  }

  const { zeigeErfolg: zeigePop, pop } = useErfolgsPop()

  // Sofort, nicht erst beim Schließen des Pops: Bei schlechtem WLAN stünde der
  // gebuchte Betrag sonst weiter als offen da.
  const zeigeErfolg = (nachricht: string) => {
    ladeNachBuchung()
    void reloadHistorie()
    void queryClient.invalidateQueries({
      queryKey: [PFANDRUECKGABE_HISTORIE_KEY],
    })
    // Die Tischübersicht ist hier nicht eingehängt, ihre Abfrage ruht. Ohne `all`
    // lüde sie erst beim Zurückgehen und verschöbe die Kacheln unter dem Finger.
    void queryClient.invalidateQueries({
      queryKey: [AKTIVE_TISCHE_KEY],
      refetchType: 'all',
    })
    zeigePop(nachricht)
  }

  // Korb, Auswahl, Kommentar und Vorgangs-Schlüssel liegen hier, damit sie das
  // Aus- und Wiedereinhängen der Radix-Tab-Inhalte überstehen; ein Tab-Wechsel
  // verlöre sie sonst, und ein Retry nach verlorener Antwort buchte doppelt.
  const bestellung = useVorgang<number>({ art: 'bestellung', tischId })
  const pfandVorgang = useVorgang<number>({ art: 'pfand', tischId })
  const { kassieren, hinweis } = useKassierVorgang(
    tischId,
    stateLoading || stateError ? null : state.unbezahltePositionen,
    pfandVorgang,
  )

  // Expliziter Fehlerzustand statt der Leer-Defaults (Saldo 0,00 €) — sonst
  // wirkt der Tisch bei Netzabbruch abgerechnet.
  if (stateError || historieError) {
    return (
      <LadefehlerAlert
        touch
        titel="Tischdaten konnten nicht geladen werden"
        onErneutVersuchen={reload}
      />
    )
  }

  // „Alles kassieren" soll auch meinen, was ein anderes Handy inzwischen gebucht hat.
  const beimReiterwechsel = (reiter: string) => {
    if (reiter === 'zahlung') void reloadState()
  }

  const tisch = {
    id: state.tischId,
    name: state.tischName,
    saldoCents: state.saldoCents,
  }

  const tabsLocked = stateLoading || historieLoading

  const kopf = (
    <TischKopf state={state} laedt={stateLoading} ueberholt={ueberholt} />
  )

  const tabsLockedHinweis = tabsLocked && (
    <p className="rounded-md border bg-background/90 px-3 py-1 text-center text-xs text-muted-foreground">
      Lade Tischdaten. Tabs sind kurzzeitig deaktiviert.
    </p>
  )

  const tabsList = (
    <TabsList size="touch" className="w-full">
      <TabsTrigger value="bestellung" className="flex-1" disabled={tabsLocked}>
        Bestellen
      </TabsTrigger>
      <TabsTrigger value="zahlung" className="flex-1" disabled={tabsLocked}>
        Kassieren
      </TabsTrigger>
      <TabsTrigger value="historie" className="flex-1" disabled={tabsLocked}>
        Historie
      </TabsTrigger>
    </TabsList>
  )

  // Ladefehler der Produkte bleibt im Bestellen-Tab: eine leere Produktliste
  // wirkte sonst wie ein leeres Sortiment.
  const bestellenInhalt =
    !stateLoading &&
    (produkteError ? (
      <LadefehlerAlert
        touch
        titel="Produkte konnten nicht geladen werden"
        onErneutVersuchen={() => {
          void reloadProdukte()
        }}
      />
    ) : (
      <BestellungTab
        tisch={tisch}
        produkte={produkte}
        produkteLoading={produkteLoading}
        vorgang={bestellung}
        onErfolg={zeigeErfolg}
      />
    ))
  const kassierenInhalt = !stateLoading && (
    <ZahlungTab
      pfandProdukte={pfandProdukte}
      pfandVorgang={pfandVorgang}
      tisch={tisch}
      positionen={state.unbezahltePositionen}
      vorgang={kassieren}
      ueberholt={ueberholt}
      hinweis={hinweis}
      onAbgewiesen={ladeNachBuchung}
      onErfolg={zeigeErfolg}
    />
  )
  const historieInhalt = !stateLoading && (
    <>
      <TischHistorie
        historie={historie}
        historieLoading={historieLoading}
        tisch={tisch}
        onErfolg={zeigeErfolg}
      />
      <PfandrueckgabenAbschnitt tischId={tisch.id} onErfolg={zeigeErfolg} />
    </>
  )

  return (
    <>
      {isMobile ? (
        <>
          {kopf}
          <Tabs
            defaultValue="bestellung"
            onValueChange={beimReiterwechsel}
            className="mt-4 flach:mt-1"
          >
            <ServiceDock
              leiste={
                <>
                  {tabsLockedHinweis}
                  {tabsList}
                </>
              }
            >
              <TabsContent value="bestellung" className={dockFreiraum}>
                {bestellenInhalt}
              </TabsContent>
              <TabsContent value="zahlung" className={dockFreiraum}>
                {kassierenInhalt}
              </TabsContent>
              <TabsContent value="historie" className={dockFreiraum}>
                {historieInhalt}
              </TabsContent>
            </ServiceDock>
          </Tabs>
        </>
      ) : (
        // Höhenbegrenzte Flex-Spalte; der aktive Tab füllt via flex-1 den Rest.
        <Tabs
          defaultValue="bestellung"
          onValueChange={beimReiterwechsel}
          className="flex h-full flex-col"
        >
          {kopf}
          <div className="mt-4 mb-4 max-w-md space-y-1">
            {tabsLockedHinweis}
            {tabsList}
          </div>
          <TabsContent value="bestellung" className="min-h-0 flex-1">
            {bestellenInhalt}
          </TabsContent>
          <TabsContent value="zahlung" className="min-h-0 flex-1">
            {kassierenInhalt}
          </TabsContent>
          <TabsContent
            value="historie"
            className="min-h-0 flex-1 overflow-y-auto"
          >
            {historieInhalt}
          </TabsContent>
        </Tabs>
      )}
      <ErfolgsPop {...pop} />
    </>
  )
}
