import { ChevronRight, Circle, CircleCheck } from 'lucide-react'
import { NavLink } from 'react-router'

import { useAllUsers } from '@/admin/components/benutzer/hooks'
import { useBetreiber } from '@/admin/components/betreiber/hooks'
import { useDruckerEingerichtet } from '@/admin/components/druck/hooks'
import { useAllProdukte } from '@/admin/components/produkte/hooks'
import { useAllTische } from '@/admin/components/tische/hooks'
import { useTSEStatus } from '@/admin/components/tse/hooks'
import { istTestUmgebung } from '@/admin/components/tse/tseAmpel'
import { Button } from '@/components/ui/button'
import { Spinner } from '@/components/ui/spinner'
import { AuthSingleton } from '@/lib/Auth'
import { EntityStatus } from '@/lib/entityStatus'

import { AdminPageHeader } from '../components/AdminPageHeader'

interface Zeile {
  titel: string
  zusatz?: string | undefined
  erledigt: boolean
  ziel: string
}

export function ErststartListe() {
  const { betreiber, isPending: betreiberLaedt } = useBetreiber()
  const { tseStatus, isPending: tseLaedt } = useTSEStatus()
  const { produkte, isPending: produkteLaden } = useAllProdukte()
  const { tische, isPending: tischeLaden } = useAllTische()
  const { users, isPending: usersLaden } = useAllUsers()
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

  const tseTest = istTestUmgebung(tseStatus)
  const zeilen: Zeile[] = [
    {
      titel: 'Vereinsdaten',
      erledigt: betreiber?.istVollstaendig === true,
      ziel: '/admin/finanzamt',
    },
    {
      titel: 'TSE',
      zusatz: tseTest ? 'nur zum Testen' : undefined,
      erledigt: tseStatus?.istKonfiguriert === true && !tseTest,
      ziel: '/admin/finanzamt',
    },
    {
      titel: 'Produkte',
      erledigt: produkte.some((p) =>
        p.varianten.some((v) => v.status === EntityStatus.ACTIVE),
      ),
      ziel: '/admin/produkte',
    },
    {
      titel: 'Tische',
      zusatz: 'nicht nötig für Direktverkauf',
      erledigt: tische.some((t) => t.status === EntityStatus.ACTIVE),
      ziel: '/admin/tische',
    },
    {
      titel: 'Helfer',
      erledigt: users.some(
        (u) =>
          u.status === EntityStatus.ACTIVE && u.id !== AuthSingleton.userId,
      ),
      ziel: '/admin/benutzer',
    },
    {
      titel: 'Drucker',
      zusatz: 'freiwillig',
      erledigt: druckerEingerichtet === true,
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
          <li key={zeile.titel}>
            <NavLink
              to={zeile.ziel}
              className="flex min-h-12 items-center gap-3 px-4 py-3 hover:bg-accent"
            >
              {zeile.erledigt ? (
                <CircleCheck
                  className="size-5 shrink-0 text-primary"
                  role="img"
                  aria-label="erledigt"
                />
              ) : (
                <Circle
                  className="size-5 shrink-0 text-muted-foreground"
                  role="img"
                  aria-label="offen"
                />
              )}
              <span className="flex min-w-0 flex-1 flex-wrap items-baseline gap-x-2">
                <span className="font-medium">{zeile.titel}</span>
                {zeile.zusatz !== undefined && (
                  <span className="text-sm text-muted-foreground">
                    {zeile.zusatz}
                  </span>
                )}
              </span>
              <ChevronRight
                className="size-4 shrink-0 text-muted-foreground"
                aria-hidden
              />
            </NavLink>
          </li>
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
