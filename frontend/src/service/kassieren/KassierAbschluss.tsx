import { type ReactNode, useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { DrawerBody, DrawerClose, DrawerFooter } from '@/components/ui/drawer'
import { Spinner } from '@/components/ui/spinner'
import { useActionSubmit } from '@/hooks/use-action-submit'
import type { VorgangsZustand } from '@/hooks/use-vorgang'
import type { BackendError } from '@/lib/Backend'
import { getActionErrorMessage } from '@/lib/errorMessages'
import type { Produkt } from '@/lib/produktSchemas'
import { cn, formatEuro } from '@/lib/utils'

import { AbschlussContainer } from '../AbschlussContainer'
import { AbschlussFehler } from '../AbschlussFehler'
import { AbschlussHeader } from '../AbschlussHeader'
import { AbschlussLeer } from '../AbschlussLeer'
import { AufklappZeile } from '../AufklappZeile'
import { BelegListe, type BelegPosition } from '../BelegListe'
import { BLATT_FUSS } from '../blattFuss'
import { KommentarField } from '../KommentarField'
import { pfandBackend } from '../pfand/hooks'
import { PfandAbschnitt } from '../pfand/PfandAbschnitt'
import {
  type PfandAuswahl,
  pfandAuswahl,
  type PfandVorgang,
} from '../pfand/pfandAuswahl'
import type { PfandVerrechnung as PfandVerrechnungEingabe } from '../schemas'
import { kassierSperre } from '../versuchsSperre'
import { BarzahlungFelder } from './BarzahlungFelder'

// Was der Kauf zusätzlich zu seinen Positionen bucht; `pfand` fehlt ohne Pfand.
interface KassierEingabe {
  kommentar: string
  pfand?: PfandVerrechnungEingabe
}

interface KassierAbschlussProps {
  kopf: { eyebrow: string; title: string; description: string }
  leerHinweis: string
  // Beschriftung des Kauf-Buttons und Name der Aktion in der Fehlermeldung.
  aktion: { button: string; fehlerLabel: string }
  belegPositionen: BelegPosition[]
  gesamtCents: number
  // Nur Direktverkauf: die Tisch-Zahlung kommentiert keine Positionen.
  kommentarBearbeiten?: ((id: string, text: string) => void) | undefined
  // Liegt im Vorgang der Seite, damit ein Retry nach dem Aushängen denselben Inhalt trägt.
  kommentar: string
  setKommentar: (kommentar: string) => void
  // Ohne die Option steht das Kommentarfeld offen: Der Abholbon des Direktverkaufs druckt es.
  kommentarAufTipp?: boolean
  kassieren: (eingabe: KassierEingabe) => Promise<void>
  // Zustand des Kauf-Vorgangs; der Pfand-Vorgang trägt seinen eigenen.
  zustand: VorgangsZustand
  hinweis: string | null
  kassiert: () => void
  // Läuft, wenn der Server den Kauf mit `pfandrueckgabe_abweichend` abweist.
  kaufVerworfen?: () => void
  pfandProdukte: Produkt[]
  pfandVorgang: PfandVorgang
  // 0 für den Direktverkauf.
  pfandTischId: number
  pfandAusgezahlt: () => void
  // Nur in der Spalte, über dem Button.
  spaltenFuss?: ReactNode
  variant: 'sheet' | 'spalte'
}

// Bargeld gehört zu einer Auswahl: Andere Positionen sind ein anderer Gast, seine Eingaben
// starten leer. Ein Pfandabzug behält das erhaltene Geld und verwirft nur den Zielbetrag,
// sonst stiege still das Trinkgeld statt des Rückgelds.
function useBarzahlungEingaben(auswahl: string, zuZahlenCents: number) {
  const [erhaltenEuro, setErhaltenEuro] = useState('')
  const [zielbetragEuro, setZielbetragEuro] = useState('')
  const [andererAktiv, setAndererAktiv] = useState(false)
  const [trinkgeldVerworfen, setTrinkgeldVerworfen] = useState(false)
  const [stand, setStand] = useState({ auswahl, zuZahlenCents })
  const zuruecksetzen = () => {
    setErhaltenEuro('')
    setZielbetragEuro('')
    setAndererAktiv(false)
    setTrinkgeldVerworfen(false)
  }
  if (stand.auswahl !== auswahl) {
    setStand({ auswahl, zuZahlenCents })
    zuruecksetzen()
  } else if (stand.zuZahlenCents !== zuZahlenCents) {
    setStand({ auswahl, zuZahlenCents })
    if (zielbetragEuro !== '') {
      // `andererAktiv` bleibt: Sein Feld steht über dem Pfand und darf nicht verschwinden.
      setZielbetragEuro('')
      setTrinkgeldVerworfen(true)
    }
  }
  return {
    erhaltenEuro,
    setErhaltenEuro: (wert: string) => {
      // Der Blur des Felds meldet auch einen unveränderten Wert.
      if (wert !== erhaltenEuro) setTrinkgeldVerworfen(false)
      setErhaltenEuro(wert)
    },
    zielbetragEuro,
    setZielbetragEuro: (wert: string) => {
      if (wert !== zielbetragEuro) setTrinkgeldVerworfen(false)
      setZielbetragEuro(wert)
    },
    andererAktiv,
    setAndererAktiv: (aktiv: boolean) => {
      setTrinkgeldVerworfen(false)
      setAndererAktiv(aktiv)
    },
    trinkgeldVerworfen,
    zuruecksetzen,
  }
}

// Kauf und reine Pfandauszahlung mit gemeinsamem Lade- und Fehlerzustand.
function useKassierAktionen({
  props,
  pfand,
  nurPfand,
  eingabenZuruecksetzen,
}: {
  props: KassierAbschlussProps
  pfand: PfandAuswahl
  nurPfand: boolean
  eingabenZuruecksetzen: () => void
}) {
  // Der Korb bleibt sonst stehen: mit demselben Schlüssel wiese der Server jeden Versuch erneut ab.
  // Schon gebuchte Ware steht in der Historie, ihr erneutes Erfassen ist eine bewusste Handlung.
  // Der Direktverkauf schließt dabei das Blatt, deshalb bleibt die Meldung ein Toast.
  const verwirfPfand =
    (actionLabel: string, danach?: () => void) => (error: BackendError) => {
      toast.error(getActionErrorMessage({ actionLabel, error }))
      pfand.steuerung.reset()
      danach?.()
    }
  const kauf = useActionSubmit({
    actionLabel: props.aktion.fehlerLabel,
    fehlerImBlatt: true,
    onCode: {
      pfandrueckgabe_abweichend: verwirfPfand(
        props.aktion.fehlerLabel,
        props.kaufVerworfen,
      ),
    },
    onSuccess: () => {
      eingabenZuruecksetzen()
      pfand.steuerung.reset()
      props.kassiert()
    },
  })
  const pfandAuszahlung = useActionSubmit({
    actionLabel: 'Pfand auszahlen',
    fehlerImBlatt: true,
    onCode: { pfandrueckgabe_abweichend: verwirfPfand('Pfand auszahlen') },
    onSuccess: () => {
      pfand.steuerung.reset()
      props.setKommentar('')
      props.pfandAusgezahlt()
    },
  })
  const loading = kauf.loading || pfandAuszahlung.loading
  if (
    props.belegPositionen.length === 0 &&
    props.zustand === 'frei' &&
    kauf.fehler !== null
  ) {
    kauf.verwerfeFehler()
  }
  if (!nurPfand && pfandAuszahlung.fehler !== null) {
    pfandAuszahlung.verwerfeFehler()
  }

  const onSubmit = async () => {
    await kauf.run(async () => {
      await props.kassieren({
        kommentar: props.kommentar,
        ...(pfand.summeCents > 0
          ? {
              pfand: {
                rueckgabeId: pfand.rueckgabeId,
                positionen: pfand.positionen,
              },
            }
          : {}),
      })
    })
  }

  const onPfandSubmit = async () => {
    await pfandAuszahlung.run(() =>
      props.pfandVorgang.absenden(pfand.positionen, (rueckgabeId, positionen) =>
        pfandBackend.pfandZurueckgeben({
          rueckgabeId,
          tischId: props.pfandTischId,
          positionen,
          kommentar: props.kommentar,
        }),
      ),
    )
  }

  return {
    loading,
    fehler: kauf.fehler ?? pfandAuszahlung.fehler,
    absenden: nurPfand ? onPfandSubmit : onSubmit,
  }
}

// Steht außerhalb des Scrollbereichs, damit der Betrag bei jeder Beleglänge sichtbar bleibt.
function Zahlbetrag({ label, cents }: { label: string; cents: number }) {
  return (
    <div className="mx-auto flex w-full max-w-sm items-baseline justify-between gap-3 px-4">
      <div className="text-[15px] font-semibold">{label}</div>
      <div className="text-[32px] leading-none font-bold tabular-nums">
        {formatEuro(cents)}
      </div>
    </div>
  )
}

// Zwei Zeilen sind immer reserviert: Ein Hinweis verschiebt nichts unter dem Finger.
function HinweisZeile({ text }: { text: string | null }) {
  return (
    <div className="mx-auto w-full max-w-sm px-4 pt-1 pb-1">
      <p role="status" className="h-8 text-[13px] leading-4 font-medium">
        {text}
      </p>
    </div>
  )
}

// Ein vorhandener Kommentar steht offen; einmal geöffnet, bleibt das Feld auch leer stehen.
function KommentarAufTipp(props: {
  value: string
  onChange: (kommentar: string) => void
}) {
  const [getippt, setGetippt] = useState(false)

  if (!getippt && props.value === '') {
    return (
      <AufklappZeile
        label="Kommentar"
        onOeffnen={() => {
          setGetippt(true)
        }}
      />
    )
  }

  return (
    <KommentarField
      value={props.value}
      autoFocus={getippt}
      onChange={(text) => {
        setGetippt(true)
        props.onChange(text)
      }}
    />
  )
}

// Scrollender Teil des Blatts: Bargeld, Beleg, Pfand und Kommentar.
function KassierInhalt({
  props,
  pfand,
  eingaben,
  auswahl,
  zuZahlenCents,
  mitAbschluss,
  gesperrt,
}: {
  props: KassierAbschlussProps
  pfand: PfandAuswahl
  eingaben: ReturnType<typeof useBarzahlungEingaben>
  auswahl: string
  zuZahlenCents: number
  mitAbschluss: boolean
  gesperrt: boolean
}) {
  const noPositionenSelected = props.belegPositionen.length === 0
  const pfandAngebot = props.pfandProdukte.length > 0
  const mitPfand = pfand.summeCents > 0
  // Mit Pfand ist nur die positive Differenz bar zu kassieren. Der Platz bleibt, weil das Pfand darunter steht.
  const barzahlung = !mitPfand || zuZahlenCents > 0

  // Tastatur und Fehlertext verkleinern den Scrollbereich erst nach dem Fokus. Das
  // resize-Ereignis des Fensters käme zu früh: Dann gilt noch die alte Höhe.
  const bodyRef = useRef<HTMLDivElement>(null)
  useEffect(() => {
    const body = bodyRef.current
    if (body === null) return undefined
    const beobachter = new ResizeObserver(() => {
      const feld = document.activeElement
      if (feld instanceof HTMLInputElement && body.contains(feld)) {
        feld.scrollIntoView({ block: 'nearest' })
      }
    })
    beobachter.observe(body)
    return () => {
      beobachter.disconnect()
    }
  }, [])

  return (
    <DrawerBody ref={bodyRef} className="mx-auto w-full max-w-sm">
      {/* Sperrt jedes Feld: Ein Versuch ohne klaren Ausgang wird unverändert wiederholt. */}
      <fieldset disabled={gesperrt} className="min-w-0">
        {noPositionenSelected && !pfandAngebot && (
          <AbschlussLeer>{props.leerHinweis}</AbschlussLeer>
        )}
        {!noPositionenSelected && (
          <>
            <div className="relative">
              <div style={{ visibility: barzahlung ? undefined : 'hidden' }}>
                <BarzahlungFelder
                  // Eine andere Auswahl startet mit zugeklapptem Trinkgeld.
                  key={auswahl}
                  gesamtCents={zuZahlenCents}
                  erhaltenEuro={eingaben.erhaltenEuro}
                  onErhaltenEuroChange={eingaben.setErhaltenEuro}
                  zielbetragEuro={eingaben.zielbetragEuro}
                  onZielbetragEuroChange={eingaben.setZielbetragEuro}
                  andererAktiv={eingaben.andererAktiv}
                  onAndererAktivChange={eingaben.setAndererAktiv}
                />
              </div>
              {!barzahlung && (
                <p className="absolute inset-0 flex items-center justify-center px-6 text-center text-balance text-muted-foreground">
                  Das Pfand deckt den Kauf. Der Gast zahlt nichts.
                </p>
              )}
            </div>
            <BelegListe
              positionen={props.belegPositionen}
              kommentarBearbeiten={props.kommentarBearbeiten}
            />
          </>
        )}
        {pfandAngebot && (
          <PfandAbschnitt
            // Eine neue Zusammenstellung startet zugeklappt.
            key={String(noPositionenSelected)}
            pfandProdukte={props.pfandProdukte}
            steuerung={pfand.steuerung}
            summeCents={pfand.summeCents}
            disabled={gesperrt}
            kaufsummeCents={noPositionenSelected ? null : props.gesamtCents}
          />
        )}
        {mitAbschluss && (
          <div className="px-4 pt-3">
            {props.kommentarAufTipp ? (
              <KommentarAufTipp
                key={String(noPositionenSelected)}
                value={props.kommentar}
                onChange={props.setKommentar}
              />
            ) : (
              <KommentarField
                value={props.kommentar}
                onChange={props.setKommentar}
              />
            )}
          </div>
        )}
      </fieldset>
    </DrawerBody>
  )
}

// Gemeinsamer Abschluss von Zahlung und Direktverkauf: Barzahlung mit Rückgeld
// und Trinkgeld, Pfand verrechnet oder allein ausgezahlt.
export function KassierAbschluss(props: KassierAbschlussProps) {
  const noPositionenSelected = props.belegPositionen.length === 0
  const pfand = pfandAuswahl(props.pfandProdukte, props.pfandVorgang)
  const mitPfand = pfand.summeCents > 0
  const zuZahlenCents = props.gesamtCents - pfand.summeCents

  // Ohne Positionskommentare: Sie ändern weder Gast noch Betrag.
  const auswahl = props.belegPositionen
    .map((position) => `${position.id}:${String(position.menge)}`)
    .join()
  const eingaben = useBarzahlungEingaben(auswahl, zuZahlenCents)

  const { gesperrt, nurPfand, nichtsZuTun } = kassierSperre({
    leer: noPositionenSelected,
    mitPfand,
    zustand: props.zustand,
    pfandZustand: props.pfandVorgang.zustand,
  })
  const { loading, fehler, absenden } = useKassierAktionen({
    props,
    pfand,
    nurPfand,
    eingabenZuruecksetzen: eingaben.zuruecksetzen,
  })

  // Betrag und Kommentar stehen schon vor dem ersten Pfand: Sonst verschiebt der erste
  // Tipp die Zeile, und der zweite trifft ein anderes Ziel.
  const mitAbschluss = !noPositionenSelected || props.pfandProdukte.length > 0

  const trinkgeldHinweis =
    eingaben.trinkgeldVerworfen && zuZahlenCents > 0
      ? 'Betrag geändert – Trinkgeld neu wählen'
      : null
  const hinweis = props.hinweis ?? trinkgeldHinweis

  return (
    <AbschlussContainer
      variant={props.variant}
      pending={loading}
      // Feste Höhe: Ein unten verankertes Blatt schöbe mit jeder neuen Zeile alles nach oben.
      sheetClassName="h-[85dvh] flach:h-dvh flach:max-h-dvh"
    >
      <AbschlussHeader variant={props.variant} {...props.kopf} />
      {mitAbschluss && (
        <Zahlbetrag
          label={
            noPositionenSelected || zuZahlenCents < 0
              ? 'Auszahlen'
              : 'Zu kassieren'
          }
          cents={Math.abs(zuZahlenCents)}
        />
      )}
      <HinweisZeile text={fehler === null ? hinweis : null} />
      <KassierInhalt
        props={props}
        pfand={pfand}
        eingaben={eingaben}
        auswahl={auswahl}
        zuZahlenCents={zuZahlenCents}
        mitAbschluss={mitAbschluss}
        gesperrt={loading || gesperrt}
      />
      <DrawerFooter
        // Wechselt der Knopf zwischen Kassieren und Auszahlen, beginnt die Tippsperre neu.
        key={String(nurPfand)}
        className={cn(
          // Hier geht es um Bargeld: Auch ein langsamer Doppeltipp bucht nicht.
          '[--tippsperre-dauer:900ms]',
          props.variant === 'sheet' ? BLATT_FUSS : 'mx-auto w-full max-w-sm',
        )}
      >
        {props.variant === 'spalte' && props.spaltenFuss}
        <AbschlussFehler text={fehler} />
        <Button
          size="abschluss"
          disabled={loading || nichtsZuTun}
          onClick={() => {
            void absenden()
          }}
        >
          {loading ? <Spinner /> : null}{' '}
          {nurPfand ? 'Pfand auszahlen' : props.aktion.button}
        </Button>
        {props.variant === 'sheet' && (
          <DrawerClose asChild>
            <Button
              variant="outline"
              size="touch"
              className="mt-2"
              disabled={loading}
            >
              Abbrechen
            </Button>
          </DrawerClose>
        )}
      </DrawerFooter>
    </AbschlussContainer>
  )
}
