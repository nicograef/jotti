import {
  createBrowserRouter,
  type LoaderFunctionArgs,
  redirect,
  replace,
} from 'react-router'
import { toast } from 'sonner'

import { getArbeitsmodus, setArbeitsmodus } from '@/lib/arbeitsmodus'
import { AuthSingleton } from '@/lib/Auth'
import { leseEinladung } from '@/lib/einladung'
import { seite } from '@/lib/seitencode'

import App from './App'
import { ErrorPage, NotFoundPage } from './pages/ErrorPage'
import { HydrateFallbackPage } from './pages/HydrateFallbackPage'
import { LoginPage } from './pages/LoginPage'
import { PasswordPage } from './pages/PasswordPage'

// replace, not redirect: a /set-password address carries the one-time code, which must not stay in the history.
export function AuthRedirect() {
  if (!AuthSingleton.isAuthenticated) return undefined

  // The router strips the fragment from the loader's request, so read the address itself.
  const { pathname, hash } = window.location
  if (pathname === '/set-password' && leseEinladung(hash).code !== '') {
    toast.info('Hier ist noch jemand angemeldet. Melde dich zuerst ab.')
  }

  return replace(AuthSingleton.isAdmin ? '/admin' : '/service')
}

export function AdminGuard() {
  if (!AuthSingleton.isAuthenticated || !AuthSingleton.isAdmin) {
    return redirect('/')
  }
  return undefined
}

// Every role the token schema admits may use /service.
export function ServiceGuard() {
  if (!AuthSingleton.isAuthenticated) {
    return redirect('/')
  }
  return undefined
}

export function ServiceTableGuard({ params }: LoaderFunctionArgs) {
  const tischId = Number(params.tischId)
  if (!Number.isInteger(tischId) || tischId <= 0) {
    return redirect('/service/tische')
  }
  setArbeitsmodus('tischservice')
  return undefined
}

export function ServiceIndexRedirect() {
  return redirect(
    getArbeitsmodus() === 'direktverkauf' ? 'direktverkauf' : 'tische',
  )
}

// Deep-Links und Lesezeichen zählen so als „zuletzt genutzt".
export function ServiceTischauswahlLoader() {
  setArbeitsmodus('tischservice')
  return null
}

export function ServiceDirektverkaufLoader() {
  setArbeitsmodus('direktverkauf')
  return null
}

const tischauswahl = seite(
  async () =>
    (await import('./service/table/TableSelectionPage')).TableSelectionPage,
)
const direktverkauf = seite(
  async () =>
    (await import('./service/direktverkauf/DirektverkaufPage'))
      .DirektverkaufPage,
)
const tischseite = seite(
  async () => (await import('./service/table/TablePage')).TablePage,
)

export const router = createBrowserRouter([
  {
    path: '/',
    Component: App,
    ErrorBoundary: ErrorPage,
    HydrateFallback: HydrateFallbackPage,
    children: [
      { index: true, loader: () => redirect('login') },
      { path: 'login', Component: LoginPage, loader: AuthRedirect },
      { path: 'set-password', Component: PasswordPage, loader: AuthRedirect },
      {
        path: 'admin',
        lazy: seite(
          async () => (await import('./admin/AdminLayout')).AdminLayout,
        ),
        loader: AdminGuard,
        children: [
          { index: true, loader: () => redirect('auswertung') },
          {
            path: 'auswertung',
            lazy: seite(
              async () =>
                (await import('./admin/reporting/AdminDashboardPage'))
                  .AdminDashboardPage,
            ),
          },
          {
            path: 'kassenberichte',
            lazy: seite(
              async () =>
                (await import('./admin/reporting/KassenberichtePage'))
                  .KassenberichtePage,
            ),
          },
          {
            path: 'produkte',
            lazy: seite(
              async () =>
                (await import('./admin/products/AdminProductsPage'))
                  .AdminProductsPage,
            ),
          },
          {
            path: 'tische',
            lazy: seite(
              async () =>
                (await import('./admin/tables/AdminTablesPage'))
                  .AdminTablesPage,
            ),
          },
          {
            path: 'benutzer',
            lazy: seite(
              async () =>
                (await import('./admin/users/AdminUsersPage')).AdminUsersPage,
            ),
          },
          {
            path: 'kasse',
            lazy: seite(
              async () =>
                (await import('./admin/kasse/KassensitzungPage'))
                  .KassensitzungPage,
            ),
          },
          {
            path: 'druckstationen',
            lazy: seite(
              async () =>
                (await import('./admin/settings/DruckstationConfigPage'))
                  .DruckstationConfigPage,
            ),
          },
          {
            path: 'finanzamt',
            lazy: seite(
              async () =>
                (await import('./admin/finanzamt/FinanzamtPage')).FinanzamtPage,
            ),
          },
          {
            path: 'tse-einrichtung',
            lazy: seite(
              async () =>
                (await import('./admin/tse/TSEEinrichtungPage'))
                  .TSEEinrichtungPage,
            ),
          },
        ],
      },
      {
        path: 'service',
        lazy: seite(async () => {
          // Alle Service-Seiten gleich mitladen, damit ein Funkloch später keinen
          // Seitenwechsel bricht. Ein Fehlschlag zählt erst beim Öffnen der Seite.
          void Promise.allSettled([
            tischauswahl(),
            direktverkauf(),
            tischseite(),
          ])
          return (await import('./service/ServiceLayout')).ServiceLayout
        }),
        loader: ServiceGuard,
        children: [
          { index: true, loader: ServiceIndexRedirect },
          {
            path: 'tische',
            loader: ServiceTischauswahlLoader,
            lazy: tischauswahl,
          },
          {
            path: 'direktverkauf',
            loader: ServiceDirektverkaufLoader,
            lazy: direktverkauf,
          },
          {
            path: 'tische/:tischId',
            lazy: tischseite,
            loader: ServiceTableGuard,
          },
        ],
      },
      { path: '*', Component: NotFoundPage },
    ],
  },
])
