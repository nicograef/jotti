import { ChevronRight, Circle, CircleCheck } from 'lucide-react'
import { NavLink } from 'react-router'

import { useAllUsers } from '@/admin/components/benutzer/hooks'
import { useBetreiber } from '@/admin/components/betreiber/hooks'
import { useDruckerEingerichtet } from '@/admin/components/druck/hooks'
import { useAllProdukte } from '@/admin/components/produkte/hooks'
import { useAllTische } from '@/admin/components/tische/hooks'
import { useTSEStatus } from '@/admin/components/tse/hooks'
import {
  istTestUmgebung,
  istTSEBereit,
  istTSEUnbekannt,
} from '@/admin/components/tse/tseAmpel'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { AuthSingleton } from '@/lib/Auth'
import { EntityStatus } from '@/lib/entityStatus'

import { AdminPageHeader } from '../components/AdminPageHeader'

interface Zeile {
  titel: string
  zusatz?: string | undefined
  // undefined = Abfrage gescheitert.
  erledigt: boolean | undefined
  ziel: string
}

function ErststartZeile({ titel, zusatz, erledigt, ziel }: Zeile) {
  const hinweis = erledigt === undefined ? 'gerade nicht abrufbar' : zusatz
  return (
    <li>
      <NavLink
        to={ziel}
        className="flex min-h-12 items-center gap-3 px-4 py-3 hover:bg-accent"
      >
        {erledigt ? (
          <CircleCheck
            className="size-5 shrink-0 text-primary"
            role="img"
            aria-label="erledigt"
          />
        ) : (
          <Circle
            className="size-5 shrink-0 text-muted-foreground"
            role="img"
            aria-label={erledigt === undefined ? 'unbekannt' : 'offen'}
          />
        )}
        <span className="flex min-w-0 flex-1 flex-wrap items-baseline gap-x-2">
          <span className="font-medium">{titel}</span>
          {hinweis !== undefined && (
            <span className="text-sm text-muted-foreground">{hinweis}</span>
          )}
        </span>
        <ChevronRight
          className="size-4 shrink-0 text-muted-foreground"
          aria-hidden
        />
      </NavLink>
    </li>
  )
}

export function ErststartListe() {
  const { betreiber, isPending: betreiberLaedt } = useBetreiber()
  const { tseStatus, isPending: tseLaedt } = useTSEStatus()
  const {
    produkte,
    isPending: produkteLaden,
    isLoadingError: produkteFehlen,
  } = useAllProdukte()
  const {
    tische,
    isPending: tischeLaden,
    isLoadingError: tischeFehlen,
  } = useAllTische()
  const {
    users,
    isPending: usersLaden,
    isLoadingError: usersFehlen,
  } = useAllUsers()
  const { druckerEingerichtet, isPending: druckerLaedt } =
    useDruckerEingerichtet()

  // Ohne alle Antworten wirkte Erledigtes kurz offen.
  if (
    betreiberLaedt ||
    tseLaedt ||
    produkteLaden ||
    tischeLaden ||
    usersLaden ||
    druckerLaedt
  ) {
    return (
      <div className="flex items-center justify-center py-16">
        <Spinner className="size-6 text-muted-foreground" />
      </div>
    )
  }

  const zeilen: Zeile[] = [
    {
      titel: 'Vereinsdaten',
      erledigt: betreiber?.istVollstaendig,
      ziel: '/admin/finanzamt',
    },
    {
      titel: 'TSE',
      zusatz: istTestUmgebung(tseStatus) ? 'nur zum Testen' : undefined,
      erledigt: istTSEUnbekannt(tseStatus)
        ? undefined
        : istTSEBereit(tseStatus),
      ziel: '/admin/finanzamt',
    },
    {
      titel: 'Produkte',
      erledigt: produkteFehlen
        ? undefined
        : produkte.some((p) =>
            p.varianten.some((v) => v.status === EntityStatus.ACTIVE),
          ),
      ziel: '/admin/produkte',
    },
    {
      titel: 'Tische',
      zusatz: 'nicht nötig für Direktverkauf',
      erledigt: tischeFehlen
        ? undefined
        : tische.some((t) => t.status === EntityStatus.ACTIVE),
      ziel: '/admin/tische',
    },
    {
      titel: 'Helfer',
      erledigt: usersFehlen
        ? undefined
        : users.some(
            (u) =>
              u.status === EntityStatus.ACTIVE && u.id !== AuthSingleton.userId,
          ),
      ziel: '/admin/benutzer',
    },
    {
      titel: 'Drucker',
      zusatz: 'freiwillig',
      erledigt: druckerEingerichtet,
      ziel: '/admin/druckstationen',
    },
  ]

  return (
    <div className="space-y-6">
      <AdminPageHeader
        titel="Übersicht"
        unterzeile="Das fehlt noch bis zum ersten Verkauf."
      />
      <ul className="max-w-xl divide-y rounded-xl border">
        {zeilen.map((zeile) => (
          <ErststartZeile key={zeile.titel} {...zeile} />
        ))}
        <li className="flex items-center gap-3 px-4 py-3">
          <Circle
            className="size-5 shrink-0 text-muted-foreground"
            role="img"
            aria-label="offen"
          />
          <span className="flex-1 font-medium">Kasse öffnen</span>
          <Button asChild>
            <NavLink to="/admin/kasse">Zum Kassentag</NavLink>
          </Button>
        </li>
      </ul>
    </div>
  )
}
