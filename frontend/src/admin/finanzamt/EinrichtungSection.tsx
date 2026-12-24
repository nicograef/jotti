import { Check, Copy } from 'lucide-react'
import { useState } from 'react'
import { NavLink } from 'react-router'
import { toast } from 'sonner'

import {
  useBetreiber,
  useKassenidentitaet,
} from '@/admin/components/betreiber/hooks'
import { StatusDot } from '@/admin/components/StatusDot'
import { useTSEStatus } from '@/admin/components/tse/hooks'
import {
  istTestUmgebung,
  istTSEBereit,
  istTSEUnbekannt,
  TSE_TEST_WARNUNG,
} from '@/admin/components/tse/tseAmpel'
import type { TSEStatus } from '@/admin/components/tse/TSEBackend'
import { WarnKarte } from '@/admin/components/WarnKarte'
import { LadefehlerAlert } from '@/components/common/LadefehlerAlert'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { useActionSubmit } from '@/hooks/use-action-submit'
import { formatDatum } from '@/lib/utils'

import { BetreiberForm } from './BetreiberForm'

const LEITFADEN_URL = 'https://jotti.rocks/docs/leitfaden/finanzamt-anmelden/'

// Den Fehlerzustand eines Schritts rendert stattdessen die WarnKarte, damit die
// Destructive-Token an einer Stelle wohnen.
function SchrittKarte({
  nummer,
  titel,
  erledigt,
  punktLabel = 'offen',
  children,
}: {
  nummer: number
  titel: string
  erledigt: boolean
  punktLabel?: string
  children: React.ReactNode
}) {
  return (
    <div className="flex flex-col gap-1.5 rounded-lg border bg-sidebar p-4">
      <span className="flex items-center gap-2 text-sm font-semibold">
        {erledigt ? (
          <Check className="size-4 text-primary" aria-hidden />
        ) : (
          <StatusDot zustand="neutral" label={punktLabel} />
        )}
        {nummer} · {titel}
      </span>
      {children}
    </div>
  )
}

function TSEEinrichtenLink() {
  return (
    <NavLink
      to="/admin/tse-einrichtung"
      className="w-fit text-sm font-medium text-primary hover:underline"
    >
      TSE einrichten
    </NavLink>
  )
}

function TSESchritt({
  tseStatus,
  laedt,
}: {
  tseStatus: TSEStatus | undefined
  laedt: boolean
}) {
  if (istTSEUnbekannt(tseStatus)) {
    return (
      <SchrittKarte
        nummer={2}
        titel={laedt ? 'TSE wird geprüft' : 'TSE-Status unbekannt'}
        erledigt={false}
        punktLabel={laedt ? 'wird geprüft' : 'unbekannt'}
      >
        <span className="text-sm leading-relaxed text-muted-foreground">
          {laedt
            ? 'Der Status der TSE wird geladen.'
            : 'Der Status der TSE ist gerade nicht abrufbar.'}
        </span>
        <TSEEinrichtenLink />
      </SchrittKarte>
    )
  }

  if (istTSEBereit(tseStatus)) {
    return (
      <SchrittKarte nummer={2} titel="TSE aktiv" erledigt>
        <span className="text-sm leading-relaxed text-muted-foreground">
          {`Cloud-TSE verbunden (Umgebung ${tseStatus.umgebung}). Signiert jeden Vorgang automatisch.`}
        </span>
        {/* Einziger Einstieg in den Assistenten: ohne ihn käme man von
            TEST nicht nach LIVE. */}
        <TSEEinrichtenLink />
      </SchrittKarte>
    )
  }

  return (
    <WarnKarte title="2 · TSE aktiv">
      <div className="flex flex-col items-start gap-1.5">
        <span className="text-muted-foreground">
          {istTestUmgebung(tseStatus)
            ? TSE_TEST_WARNUNG
            : 'Ohne aktive TSE darf nicht kassiert werden.'}
        </span>
        <Button asChild variant="outline" size="sm" className="w-fit">
          <NavLink to="/admin/tse-einrichtung">TSE einrichten</NavLink>
        </Button>
      </div>
    </WarnKarte>
  )
}

export function EinrichtungSection() {
  const {
    betreiber,
    isPending: betreiberLoading,
    isLoadingError: betreiberError,
    refetchBetreiber,
    saveBetreiber,
    setElsterMeldung,
    nimmElsterMeldungZurueck,
  } = useBetreiber()
  const { tseStatus, isPending: tseLaedt } = useTSEStatus()
  const { kassenidentitaet } = useKassenidentitaet()

  const [formOffen, setFormOffen] = useState(false)
  const [kopieren, setKopieren] = useState<'bereit' | 'kopiert' | 'fehler'>(
    'bereit',
  )

  const { loading: meldungLaeuft, run: runMeldung } = useActionSubmit({
    actionLabel: 'ELSTER-Meldung aktualisieren',
  })

  if (betreiberLoading) {
    return (
      <Card>
        <CardContent className="py-6">
          <p className="text-muted-foreground text-sm">Lade Einrichtung…</p>
        </CardContent>
      </Card>
    )
  }

  // Expliziter Ladefehler statt der leeren Checkliste — sonst wirkt der Verein
  // fälschlich unkonfiguriert und der Admin gibt seine Daten erneut ein.
  if (betreiberError) {
    return (
      <Card>
        <CardContent className="py-6">
          <LadefehlerAlert
            titel="Vereinsdaten konnten nicht geladen werden"
            onErneutVersuchen={() => void refetchBetreiber()}
          />
        </CardContent>
      </Card>
    )
  }

  const daten = betreiber ?? {
    vereinsname: '',
    strasse: '',
    plz: '',
    ort: '',
    steuernummer: null,
    ustId: null,
    elsterGemeldetAm: null,
    istVollstaendig: false,
  }

  const vereinsdatenOk = daten.istVollstaendig
  const tseOk = istTSEBereit(tseStatus)
  const gemeldetAm = daten.elsterGemeldetAm
  const meldungOk = gemeldetAm !== null

  const erledigteSchritte = [vereinsdatenOk, tseOk, meldungOk].filter(
    Boolean,
  ).length

  const handleCopy = async () => {
    if (!kassenidentitaet) return
    // Ohne HTTPS fehlt navigator.clipboard; der Zugriff wirft dann.
    try {
      await navigator.clipboard.writeText(kassenidentitaet.seriennummer)
    } catch {
      setKopieren('fehler')
      return
    }
    setKopieren('kopiert')
    setTimeout(() => {
      setKopieren((stand) => (stand === 'kopiert' ? 'bereit' : stand))
    }, 2000)
  }

  const handleSetMeldung = () =>
    void runMeldung(async () => {
      await setElsterMeldung()
      toast.success('Kassenmeldung als erledigt markiert.')
    })

  const handleResetMeldung = () =>
    void runMeldung(async () => {
      await nimmElsterMeldungZurueck()
      toast.success('Kassenmeldung zurückgesetzt.')
    })

  return (
    <Card>
      <CardHeader>
        <CardTitle>
          Einrichtung — {erledigteSchritte} von 3 Schritten erledigt
        </CardTitle>
      </CardHeader>
      <CardContent className="grid gap-3">
        <div className="grid grid-cols-1 gap-3 xl:grid-cols-3">
          <SchrittKarte
            nummer={1}
            titel="Vereinsdaten"
            erledigt={vereinsdatenOk}
          >
            <span className="text-sm leading-relaxed text-muted-foreground">
              {vereinsdatenOk
                ? `${daten.vereinsname}, ${daten.strasse}, ${daten.plz} ${daten.ort} — steht auf jedem Beleg.`
                : 'Name und Adresse des Vereins fehlen noch. Sie erscheinen auf jedem Kassenbeleg (§ 6 KassenSichV).'}
            </span>
            <button
              type="button"
              onClick={() => {
                setFormOffen((v) => !v)
              }}
              className="w-fit text-sm font-medium text-primary hover:underline"
            >
              {formOffen ? 'Schließen' : 'Bearbeiten'}
            </button>
          </SchrittKarte>

          <TSESchritt tseStatus={tseStatus} laedt={tseLaedt} />

          {meldungOk ? (
            <SchrittKarte
              nummer={3}
              titel="Kasse beim Finanzamt melden"
              erledigt
            >
              <span className="text-sm leading-relaxed text-primary">
                Gemeldet am {formatDatum(gemeldetAm)}.
              </span>
              <button
                type="button"
                onClick={handleResetMeldung}
                disabled={meldungLaeuft}
                className="w-fit text-sm font-medium text-muted-foreground hover:underline disabled:opacity-50"
              >
                Zurücknehmen
              </button>
            </SchrittKarte>
          ) : (
            <WarnKarte title="3 · Kasse beim Finanzamt melden">
              <div className="flex flex-col gap-1.5">
                <span className="text-muted-foreground">
                  Noch offen — Frist: innerhalb 1 Monat nach Inbetriebnahme,
                  über ELSTER.{' '}
                  <span className="text-xs">(§ 146a Abs. 4 AO)</span>
                </span>
                {kassenidentitaet && (
                  // Vollbreites Feld statt truncated <code>: die Seriennummer
                  // muss zum Abtippen in ELSTER vollständig lesbar sein.
                  <div className="flex flex-col gap-1">
                    <span className="text-xs font-medium text-muted-foreground">
                      Seriennummer des elektronischen Aufzeichnungssystems
                    </span>
                    <div className="flex items-center gap-1.5">
                      <code className="min-w-0 flex-1 rounded-md border bg-background px-2 py-1 font-mono text-xs break-all">
                        {kassenidentitaet.seriennummer}
                      </code>
                      <Button
                        variant="outline"
                        size="icon"
                        className="size-7 shrink-0"
                        onClick={() => void handleCopy()}
                        aria-label="Seriennummer kopieren"
                      >
                        {kopieren === 'kopiert' ? (
                          <Check className="size-3.5" />
                        ) : (
                          <Copy className="size-3.5" />
                        )}
                      </Button>
                    </div>
                    {kopieren === 'fehler' && (
                      <p role="alert" className="text-xs text-destructive">
                        Kopieren ist nicht möglich. Bitte abschreiben.
                      </p>
                    )}
                    {/* Lokale Zeit: der Tag des ersten Starts beim Verein, nicht in UTC. */}
                    <span className="text-xs text-muted-foreground">
                      Inbetriebnahme (für ELSTER):{' '}
                      {new Date(kassenidentitaet.angelegtAm).toLocaleDateString(
                        'de-DE',
                        { day: '2-digit', month: '2-digit', year: 'numeric' },
                      )}
                    </span>
                  </div>
                )}
                <div className="flex flex-wrap items-center gap-3">
                  <a
                    href={LEITFADEN_URL}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="text-sm font-medium text-primary hover:underline"
                  >
                    Anleitung öffnen
                  </a>
                  <button
                    type="button"
                    onClick={handleSetMeldung}
                    disabled={meldungLaeuft}
                    className="text-sm font-medium text-muted-foreground hover:underline disabled:opacity-50"
                  >
                    Als erledigt markieren
                  </button>
                </div>
              </div>
            </WarnKarte>
          )}
        </div>

        {formOffen && (
          <div className="rounded-lg border p-4">
            <BetreiberForm
              initial={{
                vereinsname: daten.vereinsname,
                strasse: daten.strasse,
                plz: daten.plz,
                ort: daten.ort,
                steuernummer: daten.steuernummer,
                ustId: daten.ustId,
              }}
              onSave={async (b) => {
                await saveBetreiber(b)
                setFormOffen(false)
              }}
            />
          </div>
        )}
      </CardContent>
    </Card>
  )
}
