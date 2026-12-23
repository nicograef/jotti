import { Check, Copy, Printer } from 'lucide-react'
import { useState } from 'react'

import { useBetreiber } from '@/admin/components/betreiber/hooks'
import { useTSEKonfiguration } from '@/admin/components/tse/hooks'
import {
  type TSEEinrichtenErgebnis,
  type TSEVerbindungStatus,
} from '@/admin/components/tse/TSEBackend'
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { useActionSubmit } from '@/hooks/use-action-submit'
import { useOffenerVorgang } from '@/hooks/use-offener-vorgang'

export function ErgebnisSchritt({
  ergebnis,
  status,
  onStatus,
  onFertig,
}: {
  ergebnis: TSEEinrichtenErgebnis
  status: TSEVerbindungStatus | null
  onStatus: (status: TSEVerbindungStatus) => void
  onFertig: () => void
}) {
  const [verwahrt, setVerwahrt] = useState(false)
  const { testTSEVerbindung } = useTSEKonfiguration()

  const { loading, run } = useActionSubmit({
    actionLabel: 'Verbindung testen',
    byCode: {
      tse_nicht_konfiguriert:
        'Die TSE ist nicht konfiguriert. Bitte die Einrichtung erneut starten.',
      tse_verbindung_fehlgeschlagen:
        'Verbindung zur TSE fehlgeschlagen. Bitte später erneut testen.',
    },
  })

  // Eine Neu-Anlage liefert PUK und PIN, ein PUK-Reset nur eine neue PIN, eine
  // reine Übernahme keine — dann entfällt die Verwahr-Bestätigung.
  const hatNeuenPuk = ergebnis.puk !== ''
  const hatNeuePin = ergebnis.adminPin !== ''
  const hatNeueGeheimnisse = hatNeuenPuk || hatNeuePin
  const abschlussFreigegeben = !hatNeueGeheimnisse || verwahrt

  // Die neuen Geheimnisse stehen genau einmal auf dem Schirm und sind nirgends
  // gespeichert — ein Reload macht sie unwiederbringlich. Der Haken „verwahrt"
  // gibt den Vorgang bewusst nicht frei, bis der Schritt verlassen wird.
  useOffenerVorgang(hatNeueGeheimnisse)

  const handleAbschluss = async () => {
    await run(async () => {
      onStatus(await testTSEVerbindung())
    })
  }

  return (
    <div className="grid gap-4">
      {hatNeuenPuk ? (
        <Alert className="print:hidden">
          <AlertTitle>TSE erfolgreich eingerichtet</AlertTitle>
          <AlertDescription>
            Notiere PUK und PIN jetzt und verwahre sie sicher außerhalb von
            jotti. Sie werden nicht gespeichert und können nicht erneut
            angezeigt werden.
          </AlertDescription>
        </Alert>
      ) : hatNeuePin ? (
        <Alert className="print:hidden">
          <AlertTitle>Neue Admin-PIN gesetzt</AlertTitle>
          <AlertDescription>
            Notiere die neue Admin-PIN jetzt und verwahre sie sicher außerhalb
            von jotti. Dein bereits verwahrter Admin-PUK bleibt unverändert
            gültig. Die PIN wird nicht gespeichert und kann nicht erneut
            angezeigt werden.
          </AlertDescription>
        </Alert>
      ) : (
        <Alert className="print:hidden">
          <AlertTitle>TSE übernommen</AlertTitle>
          <AlertDescription>
            Die vorhandene TSE wurde übernommen und die Konfiguration
            gespeichert. Deine bereits verwahrten Admin-PUK und Admin-PIN gelten
            unverändert weiter.
          </AlertDescription>
        </Alert>
      )}

      {hatNeueGeheimnisse && (
        <GeheimnisVerwahrung
          ergebnis={ergebnis}
          verwahrt={verwahrt}
          onVerwahrtChange={setVerwahrt}
        />
      )}

      {status ? (
        <AbschlussTest status={status} />
      ) : (
        <Button
          className="w-fit print:hidden"
          onClick={() => void handleAbschluss()}
          disabled={!abschlussFreigegeben || loading}
        >
          {loading ? 'Teste Verbindung…' : 'Verbindung testen & abschließen'}
        </Button>
      )}

      {status && (
        <Button
          variant="outline"
          className="w-fit print:hidden"
          onClick={onFertig}
        >
          Fertig
        </Button>
      )}
    </div>
  )
}

// Ein Schritt nach dem Entstehen von PUK oder PIN ist gescheitert. Die
// Übernahme schließt die Einrichtung ab und braucht ab UNINITIALIZED die PIN.
export function UnvollstaendigSchritt({
  ergebnis,
  loading,
  onErneutPruefen,
}: {
  ergebnis: TSEEinrichtenErgebnis
  loading: boolean
  onErneutPruefen: () => void
}) {
  const [verwahrt, setVerwahrt] = useState(false)

  useOffenerVorgang(true)

  return (
    <div className="grid gap-4">
      <Alert variant="destructive" className="print:hidden">
        <AlertTitle>Einrichtung nicht abgeschlossen</AlertTitle>
        <AlertDescription>
          {ergebnis.puk !== ''
            ? 'Notiere Admin-PUK und Admin-PIN jetzt und verwahre sie sicher außerhalb von jotti.'
            : 'Notiere die neue Admin-PIN jetzt und verwahre sie sicher außerhalb von jotti.'}{' '}
          Sie werden nicht gespeichert und können nicht erneut angezeigt werden.
          Prüfe danach die TSE: jotti bietet die angelegte TSE zur Übernahme an.
        </AlertDescription>
      </Alert>

      <GeheimnisVerwahrung
        ergebnis={ergebnis}
        verwahrt={verwahrt}
        onVerwahrtChange={setVerwahrt}
      />

      <Button
        className="w-fit print:hidden"
        onClick={onErneutPruefen}
        disabled={!verwahrt || loading}
      >
        {loading ? 'Prüfe…' : 'TSE erneut prüfen'}
      </Button>
    </div>
  )
}

function GeheimnisVerwahrung({
  ergebnis,
  verwahrt,
  onVerwahrtChange,
}: {
  ergebnis: TSEEinrichtenErgebnis
  verwahrt: boolean
  onVerwahrtChange: (verwahrt: boolean) => void
}) {
  const hatNeuenPuk = ergebnis.puk !== ''
  const geheimnisse = [
    { label: 'Admin-PUK', wert: ergebnis.puk },
    { label: 'Admin-PIN', wert: ergebnis.adminPin },
  ].filter(({ wert }) => wert !== '')

  const vereinsname = useBetreiber().betreiber?.vereinsname.trim()
  const [datum] = useState(() => new Date().toLocaleDateString('de-DE'))
  const [kopieren, setKopieren] = useState<'bereit' | 'kopiert' | 'fehler'>(
    'bereit',
  )

  // Ohne HTTPS fehlt navigator.clipboard; der Zugriff wirft dann.
  const handleKopieren = async () => {
    try {
      await navigator.clipboard.writeText(
        geheimnisse.map(({ label, wert }) => `${label}: ${wert}`).join('\n'),
      )
      setKopieren('kopiert')
    } catch {
      setKopieren('fehler')
    }
  }

  return (
    <>
      {/* Der Kasten ist zugleich das Blatt: Alles andere auf der Seite trägt print:hidden. */}
      <div className="grid gap-3 rounded-md border p-4 print:border-black print:bg-white print:text-black">
        {vereinsname ? (
          <p className="hidden text-lg font-bold print:block">{vereinsname}</p>
        ) : (
          <p className="hidden h-12 border-b border-black text-xs print:block">
            Verein
          </p>
        )}
        <div className="hidden print:block">
          <Geheimnis label="TSS-ID" wert={ergebnis.tssId} />
        </div>
        {geheimnisse.map(({ label, wert }) => (
          <Geheimnis key={label} label={label} wert={wert} />
        ))}
        <p className="hidden text-sm print:block">Datum: {datum}</p>
        <p className="hidden text-sm font-medium print:block">
          Getrennt von der Kasse aufbewahren.
        </p>
      </div>

      <div className="flex flex-wrap items-center gap-2 print:hidden">
        <Button
          variant="outline"
          size="sm"
          onClick={() => void handleKopieren()}
        >
          {kopieren === 'kopiert' ? (
            <Check className="size-4" />
          ) : (
            <Copy className="size-4" />
          )}
          {kopieren === 'kopiert' ? 'Kopiert' : 'Kopieren'}
        </Button>
        <Button
          variant="outline"
          size="sm"
          onClick={() => {
            window.print()
          }}
        >
          <Printer className="size-4" />
          Blatt drucken
        </Button>
        {kopieren === 'fehler' && (
          <p role="alert" className="text-sm text-destructive">
            Kopieren ist nicht möglich. Bitte abschreiben.
          </p>
        )}
      </div>

      <label className="flex items-start gap-2 text-sm print:hidden">
        <Checkbox
          checked={verwahrt}
          onCheckedChange={(checked) => {
            onVerwahrtChange(checked === true)
          }}
          className="mt-0.5"
        />
        <span>
          {hatNeuenPuk
            ? 'Ich habe Admin-PUK und Admin-PIN sicher verwahrt.'
            : 'Ich habe die neue Admin-PIN sicher verwahrt.'}
        </span>
      </label>
    </>
  )
}

function AbschlussTest({ status }: { status: TSEVerbindungStatus }) {
  if (status.signiertfaehig) {
    return (
      <Alert className="print:hidden">
        <AlertTitle>Verbindung bestätigt</AlertTitle>
        <AlertDescription>
          Die TSE ist einsatzbereit (Umgebung {status.umgebung}, TSE-Zustand{' '}
          {status.tssState}, Kassen-Anmeldung {status.clientState}).
        </AlertDescription>
      </Alert>
    )
  }

  return (
    <Alert variant="destructive" className="print:hidden">
      <AlertTitle>Verbindung mit Auffälligkeiten</AlertTitle>
      <AlertDescription>
        Umgebung {status.umgebung}, TSE-Zustand {status.tssState},
        Kassen-Anmeldung {status.clientState}, Seriennummern-Abgleich{' '}
        {status.seriennummerKorrekt ? 'korrekt' : 'abweichend'}. Bitte die
        Einrichtung unten prüfen.
      </AlertDescription>
    </Alert>
  )
}

function Geheimnis({ label, wert }: { label: string; wert: string }) {
  return (
    <div className="grid gap-0.5">
      <span className="text-xs text-muted-foreground print:text-black">
        {label}
      </span>
      <span className="font-mono text-base font-semibold break-all select-all">
        {wert}
      </span>
    </div>
  )
}
