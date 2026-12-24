import type { Vorgang } from '@/hooks/use-vorgang'
import { BackendError } from '@/lib/Backend'
import type { Produkt } from '@/lib/produktSchemas'

import { toBelegPositionen, toPositionRefs } from '../drawerUtils'
import { KassierAbschluss } from '../kassieren/KassierAbschluss'
import type { PfandVorgang } from '../pfand/pfandAuswahl'
import type { Position } from './Bestellung'
import { tischBackend } from './hooks'
import { RestbetragZeile } from './RestbetragZeile'
import type { Tisch } from './Tisch'

interface ZahlungAbschlussProps {
  pfandProdukte: Produkt[]
  pfandVorgang: PfandVorgang
  tisch: Tisch
  // Zu kassierende Positionen; `menge` ist die Auswahl-Menge, nicht die volle Position.
  positionenToPay: Position[]
  gesamtCents: number
  // `null`, solange der Stand eine Buchung noch nicht enthält.
  restNachZahlungCents: number | null
  // Kassieren-Vorgang von TischPage: Kommentar und zahlungId überstehen wie die
  // Auswahl das Aushängen des Abschlusses.
  vorgang: Vorgang<string>
  zahlungKassiert: () => void
  onAbgewiesen: () => void
  pfandAusgezahlt: () => void
  hinweis: string | null
  variant: 'sheet' | 'spalte'
}

export function ZahlungAbschluss(props: ZahlungAbschlussProps) {
  return (
    <KassierAbschluss
      variant={props.variant}
      kopf={{
        eyebrow: 'Zahlung für',
        title: props.tisch.name,
        description: `Zahlung für ${props.tisch.name}`,
      }}
      leerHinweis="Positionen auswählen, um zu kassieren."
      aktion={{ button: 'Kassieren', fehlerLabel: 'Zahlung kassieren' }}
      belegPositionen={toBelegPositionen(props.positionenToPay)}
      gesamtCents={props.gesamtCents}
      kommentar={props.vorgang.kommentar}
      setKommentar={props.vorgang.setKommentar}
      kommentarAufTipp
      kassieren={({ kommentar, ...eingabe }) =>
        props.vorgang
          .absenden(
            { positionen: toPositionRefs(props.positionenToPay), ...eingabe },
            (zahlungId, inhalt) =>
              tischBackend.zahlungKassieren({
                zahlungId,
                tischId: props.tisch.id,
                ...inhalt,
                kommentar,
              }),
          )
          .catch((error: unknown) => {
            if (
              error instanceof BackendError &&
              error.code === 'position_nicht_bezahlbar'
            ) {
              props.onAbgewiesen()
            }
            throw error
          })
      }
      zustand={props.vorgang.zustand}
      hinweis={props.hinweis}
      kassiert={props.zahlungKassiert}
      pfandProdukte={props.pfandProdukte}
      pfandVorgang={props.pfandVorgang}
      pfandTischId={props.tisch.id}
      pfandAusgezahlt={props.pfandAusgezahlt}
      spaltenFuss={<RestbetragZeile cents={props.restNachZahlungCents} />}
    />
  )
}
