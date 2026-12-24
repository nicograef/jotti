import { type ReactNode, useState } from 'react'

import { Button } from '@/components/ui/button'
import {
  Drawer,
  DrawerBody,
  DrawerClose,
  DrawerContent,
  DrawerFooter,
} from '@/components/ui/drawer'
import { Spinner } from '@/components/ui/spinner'
import { useActionSubmit } from '@/hooks/use-action-submit'
import { useMengen } from '@/hooks/use-mengen'
import { useOffenerVorgang } from '@/hooks/use-offener-vorgang'
import { zeichenAnzahl } from '@/lib/zeichen'

import { AbschlussFehler } from './AbschlussFehler'
import { ActionHint } from './ActionHint'
import { BLATT_FUSS } from './blattFuss'
import {
  type AuswaehlbarePosition,
  calculateGesamtPreis,
  selectPositionen,
  toAuswahlPositionen,
  toPositionRefs,
} from './drawerUtils'
import { GesamtZeile } from './GesamtZeile'
import { KommentarField } from './KommentarField'
import { PositionAuswahlListe } from './PositionAuswahlListe'
import type { PositionRef } from './schemas'

interface StornoDrawerProps {
  // DrawerHeader mit Titel und Beschreibung des Vorgangs.
  kopf: ReactNode
  positionen: AuswaehlbarePosition[]
  // Der Aufrufer hält den Idempotenz-Schlüssel, damit er den Drawer überdauert.
  stornieren: (positionen: PositionRef[], kommentar: string) => Promise<void>
  onClose: () => void
  onStorniert: () => void
}

// Teil-Storno eines Vorgangs: Positionen wählen, Grund (mind. 3 Zeichen) nennen.
export function StornoDrawer({
  kopf,
  positionen,
  stornieren,
  onClose,
  onStorniert,
}: StornoDrawerProps) {
  const [kommentar, setKommentar] = useState('')
  const { mengen, add, remove } = useMengen<string>(
    (positionId) =>
      positionen.find((p) => p.positionId === positionId)?.menge ?? 0,
  )

  // Die Positionsauswahl meldet bereits useMengen; der getippte Grund kommt
  // hinzu, weil er ein zweites Mal formuliert werden müsste.
  useOffenerVorgang(kommentar.trim() !== '')

  const selectedPositionen = selectPositionen(positionen, mengen)
  const gesamtPreis = calculateGesamtPreis(selectedPositionen)
  const noPositionenSelected = selectedPositionen.length === 0
  const kommentarInvalid = zeichenAnzahl(kommentar.trim()) < 3
  // Grund am Button nur für die Positionsauswahl: Die Kommentar-Pflicht nennt
  // bereits das KommentarField dauerhaft, ein zweiter Hinweis wäre redundant.
  const hinweisGrund = noPositionenSelected ? 'Positionen auswählen' : null

  const { loading, fehler, run } = useActionSubmit({
    actionLabel: 'Stornierung ausführen',
    fehlerImBlatt: true,
    onSuccess: onStorniert,
  })

  const onSubmit = async () => {
    await run(async () => {
      await stornieren(toPositionRefs(selectedPositionen), kommentar)
    })
  }

  return (
    <Drawer
      open
      onOpenChange={(isOpen) => {
        if (!isOpen) onClose()
      }}
    >
      <DrawerContent pending={loading} className="flach:max-h-dvh">
        {kopf}
        <DrawerBody className="mx-auto w-full max-w-sm">
          <PositionAuswahlListe
            positionen={toAuswahlPositionen(positionen)}
            mengen={mengen}
            onAdd={add}
            onRemove={remove}
          />
        </DrawerBody>
        <DrawerFooter className={BLATT_FUSS}>
          {!noPositionenSelected && (
            <GesamtZeile label="Stornierung gesamt" betrag={gesamtPreis} />
          )}
          <KommentarField
            required
            invalid={kommentarInvalid}
            onChange={(value) => {
              setKommentar(value)
            }}
          />
          <ActionHint reason={hinweisGrund} />
          <AbschlussFehler text={fehler} />
          <Button
            variant="destructive"
            size="abschluss"
            disabled={loading || noPositionenSelected || kommentarInvalid}
            onClick={() => {
              void onSubmit()
            }}
          >
            {loading ? <Spinner /> : null} Stornierung erteilen
          </Button>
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
        </DrawerFooter>
      </DrawerContent>
    </Drawer>
  )
}
