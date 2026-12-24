import { ChevronDown } from 'lucide-react'

import { StatusDot, type StatusDotZustand } from '@/admin/components/StatusDot'
import { useTSEAmpel, useTSEStoerungen } from '@/admin/components/tse/hooks'
import type {
  TSESignaturQueue,
  TSEStoerung,
} from '@/admin/components/tse/TSEBackend'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible'
import { cn, formatAnzahl } from '@/lib/utils'

function formatDauer(sekunden: number): string {
  if (sekunden < 60) return `${String(sekunden)} s`
  const minuten = Math.floor(sekunden / 60)
  const rest = sekunden % 60
  return rest === 0
    ? `${String(minuten)} min`
    : `${String(minuten)} min ${String(rest)} s`
}

const STOERUNG_GRUND_LABEL: Record<TSEStoerung['grundArt'], string> = {
  tse_fehler: 'TSE-Fehler',
  rueckstand: 'Signatur-Rückstand',
  keine_konfiguration: 'TSE nicht konfiguriert',
}

function Kennzahl({
  label,
  wert,
  breit,
}: {
  label: string
  wert: string
  breit?: boolean
}) {
  return (
    <div
      className={cn(
        'flex flex-col rounded-md border p-3',
        breit && 'col-span-2',
      )}
    >
      <span className="text-sm text-muted-foreground">{label}</span>
      <span
        className={cn(
          'font-semibold',
          breit ? 'text-sm break-words' : 'text-lg tabular-nums',
        )}
      >
        {wert}
      </span>
    </div>
  )
}

function DetailCollapsible({
  label,
  children,
}: {
  label: string
  children: React.ReactNode
}) {
  return (
    <Collapsible className="mt-1">
      <CollapsibleTrigger className="group flex items-center gap-1 text-xs text-muted-foreground hover:underline">
        {label}
        <ChevronDown className="size-3 transition-transform group-data-[state=open]:rotate-180" />
      </CollapsibleTrigger>
      <CollapsibleContent className="mt-2">{children}</CollapsibleContent>
    </Collapsible>
  )
}

function ohneDaten(laedt: boolean): string {
  return laedt ? 'Wird geprüft.' : 'Gerade nicht abrufbar.'
}

// Fehlgeschlagene Signaturen stehen vorn: sie bleiben unabhängig von der
// Warteschlange liegen, bis der Kassenabschluss sie als Ausfall ausweist.
function signaturKlartext(
  queue: TSESignaturQueue,
  rueckstand: boolean,
): string {
  const offene = queue.offeneAuftraege
  const fehlgeschlagen = queue.fehlgeschlageneAuftraege

  const saetze: string[] = []
  if (fehlgeschlagen > 0) {
    saetze.push(
      `${formatAnzahl(fehlgeschlagen, 'Vorgang ist', 'Vorgänge sind')} fehlgeschlagen.`,
    )
  }
  if (offene === 0) {
    saetze.push('Keine Vorgänge in der Warteschlange.')
  } else {
    const warten = `${formatAnzahl(offene, 'Vorgang wartet', 'Vorgänge warten')} (ältester ${formatDauer(queue.rueckstandSekunden)})`
    if (rueckstand) {
      saetze.push(`${warten} — der Rückstand ist zu groß.`)
    } else if (fehlgeschlagen === 0) {
      // „normal" nur, wenn nichts fehlgeschlagen ist — neben einem gemeldeten
      // Fehler wäre es ein Widerspruch.
      saetze.push(`${warten} — normal bei vollem Betrieb.`)
    } else {
      saetze.push(`${warten}.`)
    }
  }
  if (fehlgeschlagen === 0) {
    saetze.push('Kein Vorgang fehlgeschlagen.')
  }
  return saetze.join(' ')
}

function SignaturPanel({
  queue,
  laedt,
  rueckstand,
}: {
  queue: TSESignaturQueue | undefined
  laedt: boolean
  rueckstand: boolean
}) {
  return (
    <div className="flex flex-col gap-1 rounded-lg border p-4">
      <span className="text-sm font-semibold">Signatur-Warteschlange</span>
      <span className="text-sm leading-relaxed text-muted-foreground">
        {queue ? signaturKlartext(queue, rueckstand) : ohneDaten(laedt)}
      </span>
      {queue && (
        <DetailCollapsible label="Technische Details">
          <div className="grid grid-cols-2 gap-3">
            <Kennzahl
              label="Offene Aufträge"
              wert={String(queue.offeneAuftraege)}
            />
            <Kennzahl
              label="Ältester offen"
              wert={
                queue.offeneAuftraege === 0
                  ? '—'
                  : formatDauer(queue.rueckstandSekunden)
              }
            />
            <Kennzahl
              label="Signaturen/Minute"
              wert={queue.signaturenProMinute.toFixed(1)}
            />
            <Kennzahl
              label="Signierdauer p95"
              wert={`${queue.signierdauerP95Sekunden.toFixed(1)} s`}
            />
            <Kennzahl
              label="Fehlgeschlagen"
              wert={String(queue.fehlgeschlageneAuftraege)}
            />
            <Kennzahl
              label="Letzter Fehler"
              wert={queue.letzterFehler === '' ? '—' : queue.letzterFehler}
              breit
            />
          </div>
        </DetailCollapsible>
      )}
    </div>
  )
}

function StoerungRow({ stoerung }: { stoerung: TSEStoerung }) {
  const zeitraum = `${new Date(stoerung.beginn).toLocaleString('de-DE')} – ${
    stoerung.ende !== null
      ? new Date(stoerung.ende).toLocaleString('de-DE')
      : 'andauernd'
  }`

  return (
    <div className="flex flex-col gap-1 border-b py-3 last:border-b-0">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <div className="font-medium">
          {STOERUNG_GRUND_LABEL[stoerung.grundArt]}
        </div>
        <div className="text-sm text-muted-foreground">{zeitraum}</div>
      </div>
      {stoerung.fehlertext !== '' && (
        <p className="text-sm text-muted-foreground">{stoerung.fehlertext}</p>
      )}
    </div>
  )
}

function StoerungPanel({
  stoerungen,
  laedt,
}: {
  stoerungen: TSEStoerung[] | undefined
  laedt: boolean
}) {
  const anzahl = stoerungen?.length ?? 0
  const klartext =
    stoerungen === undefined
      ? ohneDaten(laedt)
      : anzahl === 0
        ? 'Keine dokumentierte Störung — die TSE-Signierung läuft ohne Ausfall.'
        : `${formatAnzahl(anzahl, 'dokumentierte Störung', 'dokumentierte Störungen')}. Wird automatisch für die gesetzliche Ausfalldokumentation geführt.`

  return (
    <div className="flex flex-col gap-1 rounded-lg border p-4">
      <span className="text-sm font-semibold">Störungsprotokoll</span>
      <span className="text-sm leading-relaxed text-muted-foreground">
        {klartext}
      </span>
      {stoerungen !== undefined && anzahl > 0 && (
        <DetailCollapsible label="Protokoll ansehen">
          <div className="max-h-96 overflow-auto rounded-md border px-4">
            {stoerungen.map((stoerung) => (
              <StoerungRow key={stoerung.id} stoerung={stoerung} />
            ))}
          </div>
        </DetailCollapsible>
      )}
    </div>
  )
}

const ZUSTAND_TEXT: Record<StatusDotZustand, string> = {
  ok: 'text-primary',
  fehler: 'text-destructive',
  neutral: 'text-muted-foreground',
}

export function LaeuftAllesSection() {
  const { queue, queueLaedt, ...ampel } = useTSEAmpel()
  const { stoerungen, isPending: stoerungenLaden } = useTSEStoerungen()
  const zustand: StatusDotZustand = ampel.fehler
    ? 'fehler'
    : ampel.unbekannt
      ? 'neutral'
      : 'ok'

  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between gap-4 space-y-0">
        <CardTitle>Läuft alles?</CardTitle>
        <span
          className={cn(
            'inline-flex items-center gap-2 text-sm font-medium',
            ZUSTAND_TEXT[zustand],
          )}
        >
          <StatusDot zustand={zustand} label={ampel.ueberschrift} />
          {ampel.ueberschrift}
        </span>
      </CardHeader>
      <CardContent className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <SignaturPanel
          queue={queue}
          laedt={queueLaedt}
          rueckstand={ampel.rueckstand}
        />
        <StoerungPanel stoerungen={stoerungen} laedt={stoerungenLaden} />
      </CardContent>
    </Card>
  )
}
