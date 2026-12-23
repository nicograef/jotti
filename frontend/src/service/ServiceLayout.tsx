import { ChevronLeft } from 'lucide-react'
import { Link, Outlet, useMatch } from 'react-router'

import { UserDropdown } from '@/components/common/UserDropdown'
import { cn } from '@/lib/utils'

import { KassenstatusBanner } from './KassenstatusBanner'
import { VerbindungsBanner } from './VerbindungsBanner'

export function ServiceLayout() {
  const onTableDetail = useMatch('/service/tische/:tischId')
  const onDirektverkauf = useMatch('/service/direktverkauf')
  // Seiten mit fester Abschluss-Spalte füllen ab lg genau den Platz unter Kopf
  // und Bannern; der Knopf in der Spalte bleibt so immer im Bild.
  const festeHoehe = onTableDetail !== null || onDirektverkauf !== null
  const titel = onDirektverkauf ? 'Direktverkauf' : 'Tische'

  return (
    <div
      className={cn(
        'min-h-screen flex flex-col',
        festeHoehe && 'lg:h-dvh lg:min-h-0',
      )}
    >
      <header className="shrink-0 sticky top-0 h-14 border-b bg-background z-40 flex items-center justify-between px-4">
        <div className="flex h-full items-center gap-2">
          {onTableDetail ? (
            <Link
              to="/service/tische"
              className="-ml-4 flex h-full items-center gap-1 px-4 text-sm font-medium"
            >
              <ChevronLeft className="h-4 w-4" />
              Tische
            </Link>
          ) : (
            <span className="text-sm font-bold">{titel}</span>
          )}
        </div>
        <UserDropdown />
      </header>
      <VerbindungsBanner />
      <KassenstatusBanner />
      <main
        className={cn(
          'flex-1 px-4 py-2 md:px-8 md:py-4 xl:px-12 xl:py-6',
          festeHoehe && 'lg:min-h-0',
        )}
      >
        <Outlet />
      </main>
    </div>
  )
}
