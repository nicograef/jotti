import { useState } from 'react'
import { isRouteErrorResponse, useNavigate, useRouteError } from 'react-router'

import { AuthLayout } from '@/components/common/AuthLayout'
import { Wortmarke } from '@/components/common/Wortmarke'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardFooter, CardHeader } from '@/components/ui/card'
import { Spinner } from '@/components/ui/spinner'
import { BackendSingleton, VerbindungsFehler } from '@/lib/Backend'
import { HealthBackend } from '@/lib/HealthBackend'
import { Seite } from '@/lib/reload'

const healthBackend = new HealthBackend(BackendSingleton)

interface FehlerAnzeigeProps {
  titel: string
  text: string
  onErneutVersuchen?: () => Promise<void>
}

function FehlerAnzeige({ titel, text, onErneutVersuchen }: FehlerAnzeigeProps) {
  const navigate = useNavigate()
  const [loading, setLoading] = useState(false)

  return (
    <AuthLayout>
      <Card className="w-full max-w-sm">
        <CardHeader>
          <Wortmarke as="h1" className="text-[38px] text-center" />
        </CardHeader>
        <CardContent className="text-center space-y-2">
          <h2 className="text-lg font-semibold">{titel}</h2>
          <p className="text-muted-foreground text-sm">{text}</p>
        </CardContent>
        <CardFooter>
          {onErneutVersuchen ? (
            <Button
              className="w-full"
              disabled={loading}
              onClick={() => {
                setLoading(true)
                void onErneutVersuchen().finally(() => {
                  setLoading(false)
                })
              }}
            >
              {loading ? <Spinner /> : null} Erneut versuchen
            </Button>
          ) : (
            <Button className="w-full" onClick={() => void navigate('/')}>
              Zurück zur Startseite
            </Button>
          )}
        </CardFooter>
      </Card>
    </AuthLayout>
  )
}

// Der Browser darf einen gescheiterten Import behalten, und nach einem Update fehlt die alte
// Datei. Nur das Neuladen hilft, ohne Kasse im Netz führte es aber auf eine Browserfehlerseite.
async function ladeSeiteNeu() {
  try {
    await healthBackend.getVersion()
  } catch (error: unknown) {
    if (error instanceof VerbindungsFehler) return
  }
  Seite.neuLaden()
}

export function ErrorPage() {
  const error = useRouteError()
  if (error instanceof VerbindungsFehler) {
    return (
      <FehlerAnzeige
        titel="Keine Verbindung zur Kasse"
        text="Prüfe das WLAN und tippe nochmal."
        onErneutVersuchen={ladeSeiteNeu}
      />
    )
  }
  const istUnbekannterPfad = isRouteErrorResponse(error) && error.status === 404

  return istUnbekannterPfad ? (
    <NotFoundPage />
  ) : (
    <FehlerAnzeige
      titel="Ein Fehler ist aufgetreten"
      text="Etwas ist schiefgelaufen. Bitte versuche es erneut."
    />
  )
}

export function NotFoundPage() {
  return (
    <FehlerAnzeige
      titel="Seite nicht gefunden"
      text="Die aufgerufene Seite existiert nicht."
    />
  )
}
