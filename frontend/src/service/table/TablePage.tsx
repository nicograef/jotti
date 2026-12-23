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
import { useAktiveProdukte } from '../product/hooks'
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

// `unbezahlt` ist null, solange der Tisch noch nie geladen war.
function useKassierVorgang(
  tischId: number,
  unbezahlt: UnbezahltePosition[] | null,
  ueberholt: boolean,
  pfandVorgang: PfandVorgang,
): {
  kassieren: Vorgang<string>
  hinweis: string | null
  merkeAbweisung: () => void
} {
  const unbezahlteMengen = toMengen(unbezahlt ?? [])
  const kassieren = useVorgang<string>(
    { art: 'zahlung', tischId },
    (positionId) => unbezahlteMengen[positionId] ?? 0,
  )

  // Der useMengen-`max` deckelt nur beim `add`, nicht die gespeicherte Auswahl:
  // schrumpft die unbezahlte Menge einer ausgewählten Position (z. B.
  // Refetch nach einer Stornierung), wird sie hier im Render abgeglichen.
  // Vor dem Laden sind die unbezahlten Mengen leer; die Auswahl ginge verloren.
  const gedeckelteAuswahl =
    unbezahlt === null
      ? null
      : deckeleAuswahl(kassieren.steuerung.mengen, unbezahlteMengen)
  const [wohlGebucht, setWohlGebucht] = useState(false)
  const { zustand } = kassieren
  if (gedeckelteAuswahl && zustand === 'frei') {
    kassieren.steuerung.setAll(gedeckelteAuswahl)
  } else if (gedeckelteAuswahl && zustand === 'ungeklaert') {
    // Schrumpft sie nach einem Versuch ohne Antwort, ist er wohl gebucht, samt dem
    // verrechneten Pfand. Der Rest wäre eine neue Zahlung oder Auszahlung.
    kassieren.steuerung.reset()
    pfandVorgang.steuerung.reset()
    setWohlGebucht(true)
  } else if (
    wohlGebucht &&
    Object.values(kassieren.steuerung.mengen).some((menge) => menge > 0)
  ) {
    setWohlGebucht(false)
  }

  // Leert der neue Stand die abgewiesene Auswahl, fehlte im Blatt sonst jede Erklärung.
  const [abgewiesen, setAbgewiesen] = useState(false)
  const leer = !Object.values(kassieren.steuerung.mengen).some(
    (menge) => menge > 0,
  )
  if (abgewiesen && !ueberholt && gedeckelteAuswahl === null && !leer) {
    setAbgewiesen(false)
  }

  const hinweis = wohlGebucht
    ? 'Letzte Zahlung wohl gebucht. Sieh in der Historie nach.'
    : abgewiesen && leer
      ? 'Diese Auswahl ist nicht mehr offen. Sieh in der Historie nach.'
      : null
  return {
    kassieren,
    hinweis,
    merkeAbweisung: () => {
      setAbgewiesen(true)
    },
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
      <div>
        {laedt ? (
          <Skeleton className="h-7 w-40" />
        ) : (
          <>
            <h1 className="font-heading text-[22px] font-semibold leading-tight">
              {state.tischName}
            </h1>
            <div
              className="mt-1.5 flex flex-wrap items-center gap-2"
              style={{ visibility: ueberholt ? 'hidden' : undefined }}
            >
              <TischStatusBadge
                anzahlUnbezahlt={state.unbezahltePositionen.length}
              />
              <span className="text-sm text-muted-foreground">
                {state.anzahlEigeneOffen === 0
                  ? 'Für dich erledigt'
                  : 'Für dich noch offen'}
              </span>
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
export function TablePage() {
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
  const { kassieren, hinweis, merkeAbweisung } = useKassierVorgang(
    tischId,
    stateLoading || stateError ? null : state.unbezahltePositionen,
    ueberholt,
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
    if (reiter === 'payment') void reloadState()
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
      <TabsTrigger value="order" className="flex-1" disabled={tabsLocked}>
        Bestellen
      </TabsTrigger>
      <TabsTrigger value="payment" className="flex-1" disabled={tabsLocked}>
        Kassieren
      </TabsTrigger>
      <TabsTrigger value="history" className="flex-1" disabled={tabsLocked}>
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
        products={produkte}
        productsLoading={produkteLoading}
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
      onAbgewiesen={() => {
        merkeAbweisung()
        ladeNachBuchung()
      }}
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
            defaultValue="order"
            onValueChange={beimReiterwechsel}
            className="mt-4"
          >
            <ServiceDock
              leiste={
                <>
                  {tabsLockedHinweis}
                  {tabsList}
                </>
              }
            >
              <TabsContent value="order" className={dockFreiraum}>
                {bestellenInhalt}
              </TabsContent>
              <TabsContent value="payment" className={dockFreiraum}>
                {kassierenInhalt}
              </TabsContent>
              <TabsContent value="history" className={dockFreiraum}>
                {historieInhalt}
              </TabsContent>
            </ServiceDock>
          </Tabs>
        </>
      ) : (
        // Höhenbegrenzte Flex-Spalte; der aktive Tab füllt via flex-1 den Rest.
        <Tabs
          defaultValue="order"
          onValueChange={beimReiterwechsel}
          className="flex h-full flex-col"
        >
          {kopf}
          <div className="mt-4 mb-4 max-w-md space-y-1">
            {tabsLockedHinweis}
            {tabsList}
          </div>
          <TabsContent value="order" className="min-h-0 flex-1">
            {bestellenInhalt}
          </TabsContent>
          <TabsContent value="payment" className="min-h-0 flex-1">
            {kassierenInhalt}
          </TabsContent>
          <TabsContent
            value="history"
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
