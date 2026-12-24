import type { LucideIcon } from 'lucide-react'
import {
  ArrowRightLeft,
  Banknote,
  ChevronRight,
  Plus,
  RotateCcw,
} from 'lucide-react'
import type { Dispatch, SetStateAction } from 'react'
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import {
  Drawer,
  DrawerBody,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
} from '@/components/ui/drawer'
import { ItemGroup } from '@/components/ui/item'
import { AuthSingleton } from '@/lib/Auth'
import {
  cn,
  formatEuro,
  formatRelativeTime,
  formatZeitpunkt,
} from '@/lib/utils'

import { useBelegDrucken } from '../beleg'
import { BelegListe, type BelegPosition } from '../BelegListe'
import { toBelegPositionen } from '../drawerUtils'
import { HistorieSkeletonGrid } from '../HistorieSkeletonGrid'
import { Kommentar } from '../KommentarField'
import type { Bestellung } from './Bestellung'
import { HistorieStornierungDrawer } from './HistorieStornierungDrawer'
import { HistorieUmbuchungDrawer } from './HistorieUmbuchungDrawer'
import { tischBackend } from './hooks'
import type { Tisch, TischHistorieEintrag } from './Tisch'
import type { Umbuchung } from './Umbuchung'

// Quelle ist ein Eintrag, der Positionen auf den Tisch bringt — eine Bestellung oder
// der Zugang einer Umbuchung. Nur diese tragen stornier-/umbuchbare Positionen.
type Quelle = Bestellung | Umbuchung

type Betragsfarbe = 'zugang' | 'storno' | 'neutral'

interface Zeilenmodell {
  icon: LucideIcon
  iconWrapper: string
  title: string
  betrag: string
  betragFarbe: Betragsfarbe
  date: string
  userName: string
  kommentar: string
  positionen: BelegPosition[]
  gesamtPreis: number
}

function zeilenmodell(item: TischHistorieEintrag): Zeilenmodell {
  switch (item.art) {
    case 'bestellung':
      return {
        icon: Plus,
        iconWrapper: 'bg-primary/10 text-primary',
        title: 'Bestellung',
        betrag: `+${formatEuro(item.gesamtPreisCents)}`,
        betragFarbe: 'zugang',
        date: item.aufgenommenAm,
        userName: item.userName,
        kommentar: item.kommentar,
        positionen: toBelegPositionen(item.positionen),
        gesamtPreis: item.gesamtPreisCents,
      }
    case 'zahlung':
      return {
        icon: Banknote,
        iconWrapper: 'bg-muted text-muted-foreground',
        title: 'Zahlung',
        betrag: `-${formatEuro(item.gesamtZahlungCents)}`,
        betragFarbe: 'neutral',
        date: item.kassiertAm,
        userName: item.userName,
        kommentar: item.kommentar,
        positionen: toBelegPositionen(item.positionen),
        gesamtPreis: item.gesamtZahlungCents,
      }
    case 'umbuchung': {
      const istZugang = item.tischId === item.zielTischId
      return {
        icon: ArrowRightLeft,
        iconWrapper: 'bg-muted text-muted-foreground',
        // Der Autotext („Umbuchung von/auf Tisch X") ist selbst der Titel; das
        // optionale Benutzerkommentar erscheint in Unterzeile und Detail.
        title: item.kommentar,
        betrag: `${istZugang ? '+' : '-'}${formatEuro(item.gesamtCents)}`,
        betragFarbe: istZugang ? 'zugang' : 'neutral',
        date: item.umgebuchtAm,
        userName: item.userName,
        kommentar: item.benutzerKommentar,
        positionen: toBelegPositionen(item.positionen),
        gesamtPreis: item.gesamtCents,
      }
    }
    case 'stornierung':
      return {
        icon: RotateCcw,
        iconWrapper: 'bg-destructive/10 text-destructive',
        title: item.barRueckgabe ? 'Warenrücknahme' : 'Korrektur',
        betrag: `-${formatEuro(item.gesamtStornierungCents)}`,
        betragFarbe: 'storno',
        date: item.storniertAm,
        userName: item.userName,
        kommentar: item.kommentar,
        positionen: toBelegPositionen(item.positionen),
        gesamtPreis: item.gesamtStornierungCents,
      }
    default: {
      const unbekannt: never = item
      throw new Error(`Unbekannte Historienart: ${JSON.stringify(unbekannt)}`)
    }
  }
}

interface TischHistorieProps {
  historie: TischHistorieEintrag[]
  historieLoading: boolean
  tisch: Tisch
  onErfolg: (nachricht: string) => void
}

export function TischHistorie({
  historie,
  historieLoading,
  tisch,
  onErfolg,
}: TischHistorieProps) {
  const [detail, setDetail] = useState<TischHistorieEintrag | null>(null)
  const [stornierenQuelle, setStornierenQuelle] = useState<Quelle | null>(null)
  const [umbuchenQuelle, setUmbuchenQuelle] = useState<Quelle | null>(null)

  return (
    <>
      {historieLoading ? (
        <HistorieSkeletonGrid />
      ) : (
        <ItemGroup className="grid grid-cols-1 gap-2 lg:grid-cols-2 2xl:grid-cols-3 my-4">
          {historie.map((item) => (
            <div key={item.id} role="listitem">
              <HistorieRow
                {...zeilenmodell(item)}
                onClick={() => {
                  setDetail(item)
                }}
              />
            </div>
          ))}
        </ItemGroup>
      )}
      {detail && (
        <HistorieDetail
          detail={detail}
          zeile={zeilenmodell(detail)}
          tisch={tisch}
          setDetail={setDetail}
          setStornierenQuelle={setStornierenQuelle}
          setUmbuchenQuelle={setUmbuchenQuelle}
        />
      )}
      {stornierenQuelle && (
        <HistorieStornierungDrawer
          tisch={tisch}
          quelle={stornierenQuelle}
          onClose={() => {
            setStornierenQuelle(null)
          }}
          onStornierungErteilt={() => {
            setStornierenQuelle(null)
            onErfolg('Stornierung gebucht.')
          }}
        />
      )}
      {umbuchenQuelle && (
        <HistorieUmbuchungDrawer
          tisch={tisch}
          quelle={umbuchenQuelle}
          onClose={() => {
            setUmbuchenQuelle(null)
          }}
          onBestellungUmgebucht={(zielName) => {
            setUmbuchenQuelle(null)
            onErfolg(`Auf ${zielName} umgebucht.`)
          }}
        />
      )}
    </>
  )
}

// Das Zeilenmodell kommt vom Aufrufer, damit Zeile und Detail denselben Eintrag
// genau einmal mappen.
function HistorieDetail({
  detail,
  zeile,
  tisch,
  setDetail,
  setStornierenQuelle,
  setUmbuchenQuelle,
}: {
  detail: TischHistorieEintrag
  zeile: Zeilenmodell
  tisch: Tisch
  setDetail: Dispatch<SetStateAction<TischHistorieEintrag | null>>
  setStornierenQuelle: Dispatch<SetStateAction<Quelle | null>>
  setUmbuchenQuelle: Dispatch<SetStateAction<Quelle | null>>
}) {
  const { loading: belegDruckenLoading, drucken } = useBelegDrucken()

  const canStornieren =
    (detail.art === 'bestellung' || detail.art === 'umbuchung') &&
    AuthSingleton.canStornieren &&
    detail.stornierbarePositionen.length > 0
  // Umbuchen ist geldneutral und für jede Servicekraft erlaubt (Endpunkt /service).
  const canUmbuchen =
    (detail.art === 'bestellung' || detail.art === 'umbuchung') &&
    detail.umbuchbarePositionen.length > 0

  return (
    <Details
      title={zeile.title}
      date={zeile.date}
      positionen={zeile.positionen}
      gesamtPreis={zeile.gesamtPreis}
      userName={detail.userName}
      tischName={tisch.name}
      kommentar={zeile.kommentar}
      onClose={() => {
        setDetail(null)
      }}
      onStornieren={
        canStornieren
          ? () => {
              setDetail(null)
              setStornierenQuelle(detail)
            }
          : undefined
      }
      onUmbuchen={
        canUmbuchen
          ? () => {
              setDetail(null)
              setUmbuchenQuelle(detail)
            }
          : undefined
      }
      primaryAction={
        detail.art === 'zahlung'
          ? {
              label: 'Kassenbeleg drucken',
              loading: belegDruckenLoading,
              onAction: () => {
                drucken(
                  () => tischBackend.belegDrucken(tisch.id, detail.id),
                  'Kassenbeleg in die Druckwarteschlange eingereiht.',
                )
              },
            }
          : // Nur die kassenwirksame Warenrücknahme (Bargeld zurück)
            // erzeugt einen Stornobeleg; die geldneutrale Korrektur nicht.
            detail.art === 'stornierung' && detail.barRueckgabe
            ? {
                label: 'Stornobeleg drucken',
                loading: belegDruckenLoading,
                onAction: () => {
                  drucken(
                    () => tischBackend.stornobelegDrucken(tisch.id, detail.id),
                    'Stornobeleg in die Druckwarteschlange eingereiht.',
                  )
                },
              }
            : undefined
      }
    />
  )
}

const betragKlassen: Record<Betragsfarbe, string> = {
  zugang: 'text-primary',
  storno: 'text-destructive',
  neutral: 'text-foreground',
}

function HistorieRow({
  icon: Icon,
  iconWrapper,
  title,
  betrag,
  betragFarbe,
  date,
  userName,
  kommentar,
  onClick,
}: Zeilenmodell & { onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="flex h-full w-full items-center gap-3 rounded-md border bg-card px-3 py-3 text-left transition-colors hover:bg-muted/50"
    >
      <span
        className={cn(
          'flex size-10 shrink-0 items-center justify-center rounded-full [&_svg]:size-5',
          iconWrapper,
        )}
      >
        <Icon />
      </span>
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="truncate text-[15px] font-medium">{title}</span>
        <span className="text-sm text-muted-foreground">
          {formatRelativeTime(date)} · {userName}
          {kommentar && ` · „${kommentar}“`}
        </span>
      </span>
      <span
        className={cn(
          'shrink-0 text-[15px] font-bold tabular-nums',
          betragKlassen[betragFarbe],
        )}
      >
        {betrag}
      </span>
      <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
    </button>
  )
}

interface PrimaryAction {
  label: string
  loading: boolean
  onAction: () => void
}

function Details({
  onClose,
  title,
  date,
  userName,
  tischName,
  kommentar,
  positionen,
  gesamtPreis,
  primaryAction,
  onStornieren,
  onUmbuchen,
}: {
  onClose: () => void
  title: string
  date: string
  userName: string
  tischName: string
  kommentar: string
  positionen: BelegPosition[]
  gesamtPreis: number
  primaryAction?: PrimaryAction | undefined
  onStornieren?: (() => void) | undefined
  onUmbuchen?: (() => void) | undefined
}) {
  return (
    <Drawer
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
    >
      <DrawerContent>
        <DrawerHeader className="mx-auto w-full max-w-sm">
          <DrawerTitle>
            {title} · {formatRelativeTime(date)} · {userName}
          </DrawerTitle>
          <DrawerDescription>
            {tischName} · {formatZeitpunkt(date)}
          </DrawerDescription>
        </DrawerHeader>
        <DrawerBody className="mx-auto w-full max-w-sm">
          <BelegListe positionen={positionen} gesamtPreis={gesamtPreis} />
          {kommentar && (
            <div className="px-4">
              <Kommentar value={kommentar} />
            </div>
          )}
        </DrawerBody>
        <DrawerFooter className="mx-auto w-full max-w-sm">
          {(onUmbuchen ?? onStornieren) && (
            <div className="flex gap-2">
              {onUmbuchen && (
                <Button
                  variant="outline"
                  size="touch"
                  className="flex-1"
                  onClick={onUmbuchen}
                >
                  <ArrowRightLeft /> Umbuchen
                </Button>
              )}
              {onStornieren && (
                <Button
                  variant="outline"
                  size="touch"
                  className="flex-1 border-destructive/40 text-destructive"
                  onClick={onStornieren}
                >
                  <RotateCcw /> Stornieren…
                </Button>
              )}
            </div>
          )}
          {primaryAction && (
            <Button
              size="touch"
              onClick={primaryAction.onAction}
              disabled={primaryAction.loading}
            >
              {primaryAction.loading ? 'Drucke…' : primaryAction.label}
            </Button>
          )}
          <DrawerClose asChild>
            <Button
              variant="outline"
              size="touch"
              disabled={primaryAction?.loading}
            >
              Schließen
            </Button>
          </DrawerClose>
        </DrawerFooter>
      </DrawerContent>
    </Drawer>
  )
}
