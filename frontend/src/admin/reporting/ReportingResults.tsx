import { Printer } from 'lucide-react'

import type {
  AbgeschlosseneSitzung,
  ReportingData,
} from '@/admin/components/reporting/types'
import { Button } from '@/components/ui/button'
import { STEUERSATZ_LABEL } from '@/lib/produktSchemas'
import {
  formatDatumLang,
  formatEuro,
  formatEuroMitVorzeichen,
  formatUhrzeit,
} from '@/lib/utils'

import { AbrechnungAufschluesselung } from './AbrechnungAufschluesselung'
import { StornoItem } from './StornoItem'
import { StornoMarker } from './StornoServicekraft'
import { formatServicekraft } from './utils'
import { VerkaufStatistik } from './VerkaufStatistik'

function BerichtsMeta({
  datum,
  result,
}: {
  datum: string
  result: ReportingData
}) {
  const { metadaten } = result
  const teile: string[] = [formatDatumLang(datum)]
  if (metadaten.eroeffnetAm) {
    teile.push(`eröffnet ${formatUhrzeit(metadaten.eroeffnetAm)}`)
  }
  if (metadaten.abgeschlossenAm) {
    const von = metadaten.abgeschlossenVon
      ? ` von ${metadaten.abgeschlossenVon}`
      : ''
    teile.push(
      `abgeschlossen ${formatUhrzeit(metadaten.abgeschlossenAm)}${von}`,
    )
  }
  if (metadaten.kassensturzDifferenzCents !== null) {
    // Das Event trägt Soll − Ist (`abschlussBestand.differenzCents`); angezeigt
    // wird die Kassenperspektive Ist − Soll: negativ = Fehlbetrag.
    teile.push(
      `Kassensturz-Differenz ${formatEuroMitVorzeichen(-metadaten.kassensturzDifferenzCents)}`,
    )
  }
  return (
    <p className="mt-1 text-sm text-muted-foreground">{teile.join(' · ')}</p>
  )
}

function Kennzahl({
  label,
  wert,
  destructive,
}: {
  label: string
  wert: string
  destructive?: boolean
}) {
  return (
    <div className="rounded-lg bg-sidebar p-3">
      <div className="text-xs text-muted-foreground">{label}</div>
      <div
        className={`mt-0.5 text-lg font-bold ${destructive ? 'text-destructive' : ''}`}
      >
        {wert}
      </div>
    </div>
  )
}

// Tabelle für Bildschirm und Ausdruck; am Handy stehen die Werte je Steuersatz
// untereinander und tragen ihre Beschriftung selbst.
const STEUER_SPALTEN =
  'grid grid-cols-[1.6fr_1fr_1fr_1fr] gap-x-3 max-sm:not-print:grid-cols-1'

function SteuerWert({
  label,
  cents,
  className,
}: {
  label: string
  cents: number
  className?: string
}) {
  return (
    <span className="flex justify-end max-sm:not-print:justify-between">
      <span className="hidden text-muted-foreground max-sm:not-print:inline">
        {label}
      </span>
      <span className={className}>{formatEuro(cents)}</span>
    </span>
  )
}

export function ReportingResults({
  result,
  sitzung,
}: {
  result: ReportingData
  sitzung: AbgeschlosseneSitzung
}) {
  const summary = result.summary
  const abrechnung = result.breakdowns.abrechnungProServicekraft
  const mitPfand = summary.anzahlPfandrueckgaben > 0

  return (
    <div className="flex flex-col gap-4 rounded-xl border p-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <h2 className="text-lg font-bold">
            Tagesbericht Nr. {sitzung.zNr} — {sitzung.bezeichnung}
          </h2>
          <BerichtsMeta datum={sitzung.datum} result={result} />
        </div>
        <Button
          variant="outline"
          size="sm"
          className="shrink-0 print:hidden"
          onClick={() => {
            window.print()
          }}
        >
          <Printer className="size-4" />
          Drucken
        </Button>
      </div>

      <div
        className={`grid grid-cols-2 gap-3 ${mitPfand ? 'xl:grid-cols-3 2xl:grid-cols-5' : 'xl:grid-cols-4'}`}
      >
        <Kennzahl
          label="Kassierter Umsatz"
          wert={formatEuro(summary.gesamtUmsatzCents)}
        />
        <Kennzahl
          label="Bestellungen"
          wert={String(summary.anzahlBestellungen)}
        />
        <Kennzahl
          label="Direktverkauf"
          wert={formatEuro(summary.direktverkaufUmsatzCents)}
        />
        <Kennzahl
          label="Storniert"
          wert={formatEuro(summary.gesamtStornierungenCents)}
          destructive={summary.gesamtStornierungenCents > 0}
        />
        {mitPfand && (
          <Kennzahl
            label="Pfandrückgaben"
            wert={`${String(summary.anzahlPfandrueckgaben)} · ${formatEuro(summary.pfandrueckgabenCents)}`}
          />
        )}
      </div>

      <div>
        <div className="mb-2 text-sm font-semibold">Umsatz nach Steuersatz</div>
        {result.umsatzProSteuersatz.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Keine steuerrelevanten Umsätze an diesem Kassentag.
          </p>
        ) : (
          <div className="divide-y overflow-hidden rounded-lg border">
            <div
              className={`${STEUER_SPALTEN} bg-sidebar px-3 py-2 text-xs font-semibold text-muted-foreground max-sm:not-print:hidden`}
            >
              <span>Steuersatz</span>
              <span className="text-right">Brutto</span>
              <span className="text-right">Netto</span>
              <span className="text-right">Steuer</span>
            </div>
            {result.umsatzProSteuersatz.map((umsatz) => (
              <div
                key={umsatz.satz}
                className={`${STEUER_SPALTEN} gap-y-1 px-3 py-2 text-sm`}
              >
                <span className="max-sm:not-print:font-medium">
                  {STEUERSATZ_LABEL[umsatz.satz]}
                </span>
                <SteuerWert
                  label="Brutto"
                  cents={umsatz.bruttoCents}
                  className="font-semibold"
                />
                <SteuerWert label="Netto" cents={umsatz.nettoCents} />
                <SteuerWert label="Steuer" cents={umsatz.steuerCents} />
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="grid grid-cols-1 gap-6 md:grid-cols-2">
        <div>
          <div className="mb-1 text-sm font-semibold">
            Abrechnung pro Servicekraft
          </div>
          <p className="mb-2 text-xs text-muted-foreground">
            Abzugeben = Kassiert − Rücknahmen − Pfand am Tisch. Direktverkäufe
            sind nicht enthalten.
          </p>
          {abrechnung.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              Keine Zahlungen und keine Stornos an diesem Kassentag.
            </p>
          ) : (
            <div className="flex flex-col text-sm">
              {abrechnung.map((sk) => (
                <div
                  key={sk.userId}
                  className="flex items-center justify-between gap-2 border-b py-2 last:border-b-0"
                >
                  <span className="flex flex-col gap-0.5">
                    {formatServicekraft(sk.userName, sk.name)}
                    <AbrechnungAufschluesselung {...sk} />
                    {sk.anzahlStornierungen > 0 && (
                      <StornoMarker anzahl={sk.anzahlStornierungen} />
                    )}
                  </span>
                  <span className="whitespace-nowrap font-semibold">
                    {formatEuro(sk.abzugebenCents)}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>

        <div>
          <div className="mb-2 text-sm font-semibold">
            Stornierungen{' '}
            <span className="font-normal text-muted-foreground">
              ({summary.anzahlStornierungen} ·{' '}
              {formatEuro(summary.gesamtStornierungenCents)})
            </span>
          </div>
          {result.stornierungen.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              Keine Stornierungen an diesem Kassentag.
            </p>
          ) : (
            <div className="flex flex-col gap-2">
              {result.stornierungen.map((storno) => (
                <StornoItem
                  key={`${storno.zeitpunkt}-${String(storno.tischId)}-${String(storno.akteur.userId)}`}
                  storno={storno}
                />
              ))}
            </div>
          )}
        </div>
      </div>

      <VerkaufStatistik produktStatistik={result.produktStatistik} />
    </div>
  )
}
