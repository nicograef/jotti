import type { ReactNode } from 'react'

import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from '@/components/ui/item'
import { useEintritt } from '@/hooks/use-eintritt'
import { useErstAufbau } from '@/hooks/use-erst-aufbau'
import { useIsMobile } from '@/hooks/use-mobile'
import type { Vorgang } from '@/hooks/use-vorgang'
import type { Produkt } from '@/lib/produktSchemas'
import { cn, formatEuro, formatPositionName } from '@/lib/utils'

import { AuswahlSperre } from '../AuswahlSperre'
import {
  calculateAnzahl,
  calculateTotalPrice,
  selectPositionen,
} from '../drawerUtils'
import { HistorieSkeletonGrid } from '../HistorieSkeletonGrid'
import type { PfandVorgang } from '../pfand/pfandAuswahl'
import { ServiceSplitLayout } from '../ServiceSplitLayout'
import { Stepper } from '../Stepper'
import { versuchsHinweis } from '../versuchsSperre'
import { AlleAuswaehlenButton } from './AlleAuswaehlenButton'
import type { Position } from './Bestellung'
import type { Tisch, UnbezahltePosition } from './Tisch'
import { ZahlungAbschluss } from './ZahlungAbschluss'
import { ZahlungDrawer } from './ZahlungDrawer'

interface ZahlungTabProps {
  pfandProdukte: Produkt[]
  // Wie die Kassieren-Auswahl von TablePage gehoben und je Tisch zurückgesetzt.
  pfandVorgang: PfandVorgang
  tisch: Tisch
  positionen: UnbezahltePosition[]
  // Kassieren-Auswahl (Position-ID → Menge, gedeckelt auf die unbezahlte
  // Menge) samt Kommentar, von TablePage gehoben, damit sie den Tab-Wechsel überlebt.
  vorgang: Vorgang<string>
  // Der Stand kann eine Buchung noch nicht enthalten: Nichts daraus auf einmal kassieren.
  ueberholt: boolean
  // Der Seite, etwa nachdem sie eine schon bezahlte Auswahl geleert hat.
  hinweis: string | null
  // Der Server kennt eine der Positionen nicht mehr als offen.
  onAbgewiesen: () => void
  onErfolg: (nachricht: string) => void
}

function nachBesteller(positionen: UnbezahltePosition[]) {
  const meinePositionen: Position[] = []
  // Je Servicekraft in der Reihenfolge ihrer ersten offenen Position.
  const fremdeGruppen = new Map<number, Position[]>()
  for (const position of positionen) {
    if (position.eigene) {
      meinePositionen.push(position)
    } else {
      const gruppe = fremdeGruppen.get(position.bestellerUserId) ?? []
      gruppe.push(position)
      fremdeGruppen.set(position.bestellerUserId, gruppe)
    }
  }
  return { meinePositionen, fremdeGruppen }
}

export function ZahlungTab({
  tisch,
  pfandProdukte,
  pfandVorgang,
  positionen,
  vorgang,
  ueberholt,
  hinweis: seitenHinweis,
  onAbgewiesen,
  onErfolg,
}: ZahlungTabProps) {
  const isMobile = useIsMobile()
  const erstAufbau = useErstAufbau(true)

  const { mengen, add, remove, reset } = vorgang.steuerung

  const { meinePositionen, fremdeGruppen } = nachBesteller(positionen)
  const positionenToPay = selectPositionen(positionen, mengen)
  const auswahlSumme = calculateTotalPrice(positionenToPay)
  const auswahlAnzahl = calculateAnzahl(positionenToPay)
  const restNachZahlung = ueberholt ? null : tisch.saldoCents - auswahlSumme

  const renderPosition = (position: Position) => (
    <PositionItem
      key={position.positionId}
      position={position}
      menge={mengen[position.positionId] ?? 0}
      unbezahlteMenge={position.menge}
      eintrittIndex={
        erstAufbau
          ? positionen.findIndex((p) => p.positionId === position.positionId)
          : undefined
      }
      onAdd={() => {
        add(position.positionId)
      }}
      onRemove={() => {
        remove(position.positionId)
      }}
    />
  )

  const zahlungKassiert = () => {
    reset()
    onErfolg('Zahlung erfolgreich.')
  }

  const pfandAusgezahlt = () => {
    onErfolg('Pfand ausgezahlt.')
  }

  const hinweis =
    seitenHinweis ??
    versuchsHinweis(vorgang, pfandVorgang) ??
    (ueberholt ? 'Stand wird geladen …' : null)

  const auswahl = ueberholt ? (
    <HistorieSkeletonGrid />
  ) : (
    <AuswahlSperre
      gesperrt={vorgang.zustand !== 'frei' || pfandVorgang.zustand !== 'frei'}
    >
      <div className="my-4 space-y-3">
        {positionen.length === 0 && (
          <p className="py-10 text-center text-muted-foreground">
            Alles bezahlt. Hier ist nichts offen.
          </p>
        )}
        {/* Am Handy übernimmt das der große Knopf im Dock. */}
        {!isMobile && positionen.length > 0 && (
          <AlleAuswaehlenButton
            positionen={positionen}
            steuerung={vorgang.steuerung}
            variante="alle"
          />
        )}
        {meinePositionen.length > 0 && fremdeGruppen.size > 0 && (
          <AlleAuswaehlenButton
            positionen={meinePositionen}
            steuerung={vorgang.steuerung}
            variante="meine"
          />
        )}
        {meinePositionen.length > 0 && (
          <PositionsListe>{meinePositionen.map(renderPosition)}</PositionsListe>
        )}
        {[...fremdeGruppen].map(([bestellerUserId, gruppe]) => (
          <section
            key={bestellerUserId}
            aria-labelledby={`besteller-${bestellerUserId.toString()}`}
            className="space-y-2 pt-1"
          >
            <h2
              id={`besteller-${bestellerUserId.toString()}`}
              className="text-sm font-semibold break-words"
            >
              Von {gruppe[0]?.bestellerName}
            </h2>
            <PositionsListe>{gruppe.map(renderPosition)}</PositionsListe>
          </section>
        ))}
      </div>
    </AuswahlSperre>
  )

  // Ab lg: offene Positionen links, Abschluss-Spalte rechts; der Abschluss-Inhalt
  // mountet genau einmal.
  if (!isMobile) {
    return (
      <ServiceSplitLayout
        auswahl={auswahl}
        abschluss={
          <ZahlungAbschluss
            variant="spalte"
            pfandProdukte={pfandProdukte}
            pfandVorgang={pfandVorgang}
            tisch={tisch}
            positionenToPay={positionenToPay}
            totalCents={auswahlSumme}
            restNachZahlungCents={restNachZahlung}
            vorgang={vorgang}
            hinweis={hinweis}
            zahlungKassiert={zahlungKassiert}
            onAbgewiesen={onAbgewiesen}
            pfandAusgezahlt={pfandAusgezahlt}
          />
        }
      />
    )
  }

  return (
    <>
      <ZahlungDrawer
        pfandProdukte={pfandProdukte}
        pfandVorgang={pfandVorgang}
        tisch={tisch}
        positionen={positionen}
        ueberholt={ueberholt}
        positionenToPay={positionenToPay}
        totalCents={auswahlSumme}
        anzahl={auswahlAnzahl}
        restNachZahlungCents={restNachZahlung}
        vorgang={vorgang}
        hinweis={hinweis}
        zahlungKassiert={zahlungKassiert}
        onAbgewiesen={onAbgewiesen}
        pfandAusgezahlt={pfandAusgezahlt}
      />
      {auswahl}
    </>
  )
}

function PositionsListe({ children }: { children: ReactNode }) {
  return (
    <ItemGroup className="grid grid-cols-1 gap-2 lg:grid-cols-2 2xl:grid-cols-3">
      {children}
    </ItemGroup>
  )
}

interface PositionItemProps {
  position: Position
  menge: number
  unbezahlteMenge: number
  // Position in der Eintritts-Staffelung; `undefined` = kein animierter Eintritt.
  eintrittIndex?: number | undefined
  onAdd: () => void
  onRemove: () => void
}

function PositionItem({
  position,
  menge,
  unbezahlteMenge,
  eintrittIndex,
  onAdd,
  onRemove,
}: PositionItemProps) {
  const ausgewaehlt = menge > 0
  const zeilenSumme = menge * position.einzelpreisCents
  const unbezahltSumme = unbezahlteMenge * position.einzelpreisCents
  const eintritt = useEintritt(eintrittIndex)

  return (
    <Item
      key={position.positionId}
      role="listitem"
      variant="outline"
      style={eintritt.style}
      className={cn(
        ausgewaehlt && 'border-primary/60 bg-primary/5',
        eintritt.className,
      )}
    >
      <ItemContent>
        <ItemTitle className="text-[15px]">
          {formatPositionName(position.produktName, position.varianteName)}
        </ItemTitle>
        <ItemDescription
          className={cn(
            'text-[13px]',
            ausgewaehlt && 'font-medium text-primary',
          )}
        >
          {ausgewaehlt
            ? `${menge.toString()} von ${unbezahlteMenge.toString()} ausgewählt · ${formatEuro(zeilenSumme)}`
            : `${unbezahlteMenge.toString()} unbezahlt · ${formatEuro(unbezahltSumme)}`}
        </ItemDescription>
      </ItemContent>
      <ItemActions>
        <Stepper
          menge={menge}
          onAdd={onAdd}
          onRemove={onRemove}
          addLabel="Produkt hinzufügen"
          removeLabel="Produkt entfernen"
          addDisabled={menge >= unbezahlteMenge}
        />
      </ItemActions>
    </Item>
  )
}
