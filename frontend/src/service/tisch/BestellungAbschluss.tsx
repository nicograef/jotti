import { Button } from '@/components/ui/button'
import { DrawerBody, DrawerClose, DrawerFooter } from '@/components/ui/drawer'
import { Spinner } from '@/components/ui/spinner'
import { useActionSubmit } from '@/hooks/use-action-submit'
import type { Vorgang } from '@/hooks/use-vorgang'

import { AbschlussContainer } from '../AbschlussContainer'
import { AbschlussHeader } from '../AbschlussHeader'
import { AbschlussLeer } from '../AbschlussLeer'
import type { BelegPosition } from '../BelegListe'
import { BelegListe } from '../BelegListe'
import { BLATT_FUSS } from '../blattFuss'
import { GesamtZeile } from '../GesamtZeile'
import { KommentarField } from '../KommentarField'
import type { KommentiertePositionInput } from '../schemas'
import { VersuchsMeldung } from '../VersuchsHinweis'
import { versuchsHinweis } from '../versuchsSperre'
import { tischBackend } from './hooks'
import type { Tisch } from './Tisch'

interface BestellungAbschlussProps {
  tisch: Tisch
  belegPositionen: BelegPosition[]
  positionen: KommentiertePositionInput[]
  gesamtCents: number
  // Liefert Kommentar und bestellungId; beide überstehen das Aushängen des Abschlusses.
  vorgang: Vorgang<number>
  bestellungAufgenommen: () => void
  variant: 'sheet' | 'spalte'
}

export function BestellungAbschluss(props: BestellungAbschlussProps) {
  const { kommentar, setKommentar, setPositionsKommentar } = props.vorgang
  const noPositionenSelected = props.positionen.length === 0
  const frei = props.vorgang.zustand === 'frei'

  const { loading, fehler, verwerfeFehler, run } = useActionSubmit({
    actionLabel: 'Bestellung aufnehmen',
    fehlerImBlatt: true,
    onSuccess: props.bestellungAufgenommen,
  })
  if (noPositionenSelected && frei && fehler !== null) {
    verwerfeFehler()
  }

  const onSubmit = async () => {
    await run(() =>
      props.vorgang.absenden(props.positionen, (bestellungId, positionen) =>
        tischBackend.bestellungAufnehmen({
          bestellungId,
          tischId: props.tisch.id,
          positionen,
          kommentar,
        }),
      ),
    )
  }

  const inhalt = (
    <>
      <AbschlussHeader
        variant={props.variant}
        eyebrow="Bestellung für"
        title={props.tisch.name}
        description={`Bestellung für ${props.tisch.name}`}
      />
      <DrawerBody className="mx-auto w-full max-w-sm">
        {noPositionenSelected ? (
          <AbschlussLeer>Produkte auswählen, um zu bestellen.</AbschlussLeer>
        ) : (
          <>
            <BelegListe
              positionen={props.belegPositionen}
              kommentarBearbeiten={
                frei
                  ? (id, text) => {
                      setPositionsKommentar(Number(id), text)
                    }
                  : undefined
              }
            />
            <div className="px-4">
              <KommentarField value={kommentar} onChange={setKommentar} />
            </div>
          </>
        )}
      </DrawerBody>
      <DrawerFooter
        className={
          props.variant === 'sheet' ? BLATT_FUSS : 'mx-auto w-full max-w-sm'
        }
      >
        <GesamtZeile label="Gesamt" betrag={props.gesamtCents} />
        <VersuchsMeldung
          fehler={fehler}
          hinweis={versuchsHinweis(props.vorgang)}
        />
        <Button
          size="abschluss"
          disabled={loading || (noPositionenSelected && frei)}
          onClick={() => {
            void onSubmit()
          }}
        >
          {loading ? <Spinner /> : null} Bestellung aufnehmen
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
    </>
  )

  return (
    <AbschlussContainer
      variant={props.variant}
      pending={loading}
      sheetClassName="flach:max-h-dvh"
    >
      {inhalt}
    </AbschlussContainer>
  )
}
