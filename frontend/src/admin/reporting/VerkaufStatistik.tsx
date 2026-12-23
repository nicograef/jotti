import { Fragment } from 'react'

import type { ProduktStatistik } from '@/admin/components/reporting/types'
import { KATEGORIE_LABEL } from '@/lib/produktSchemas'
import { formatEuro, formatPositionName } from '@/lib/utils'

// Die Reporting-Antwort trägt die Kategorie als freien String — auch einen, den
// dieses Frontend nicht kennt. Daher die String-Sicht auf die geteilten Labels
// und der Rückfall auf den Rohwert.
const labels: Record<string, string> = KATEGORIE_LABEL

function kategorieLabel(kategorie: string): string {
  return labels[kategorie] ?? kategorie
}

function StatistikZeile({
  label,
  ausgegebeneMenge,
  umsatzCents,
  bold = false,
  indent = false,
}: {
  label: string
  ausgegebeneMenge: number
  umsatzCents: number
  bold?: boolean
  indent?: boolean
}) {
  const betonung = bold ? 'font-semibold' : ''
  return (
    <div className="grid grid-cols-[1.6fr_1fr_1fr] gap-x-3 border-t px-3 py-2 text-sm">
      <span
        className={`${indent ? 'pl-4 text-muted-foreground' : ''} ${betonung}`}
      >
        {label}
      </span>
      <span className={`text-right tabular-nums ${betonung}`}>
        {ausgegebeneMenge}
      </span>
      <span className={`text-right tabular-nums ${betonung}`}>
        {formatEuro(umsatzCents)}
      </span>
    </div>
  )
}

// Der Umsatz ist der Bestellwert der ausgegebenen Portionen zu
// Bestellzeit-Preisen; das Backend liefert die Liste gruppiert und sortiert.
export function VerkaufStatistik({
  produktStatistik,
}: {
  produktStatistik: ProduktStatistik[]
}) {
  return (
    <div className="max-w-4xl">
      <div className="mb-2 text-sm font-semibold">Verkäufe pro Produkt</div>
      <p className="mb-2 text-xs text-muted-foreground">
        Zahlen basieren auf den aufgenommenen Bestellungen, nicht auf kassierten
        Zahlungen.
      </p>
      {produktStatistik.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Keine Verkäufe an diesem Kassentag.
        </p>
      ) : (
        <div className="max-h-[60vh] overflow-y-auto rounded-lg border print:max-h-none print:overflow-visible">
          <div className="sticky top-0 z-10 grid grid-cols-[1.6fr_1fr_1fr] gap-x-3 bg-sidebar px-3 py-2 text-xs font-semibold text-muted-foreground">
            <span>Produkt</span>
            <span className="text-right">Ausgegeben</span>
            <span className="text-right">Umsatz</span>
          </div>
          {produktStatistik.map((produkt, index) => {
            const neuerAbschnitt =
              produktStatistik[index - 1]?.kategorie !== produkt.kategorie
            const einzigeVariante =
              produkt.varianten.length === 1 ? produkt.varianten[0] : undefined

            return (
              <Fragment key={`${produkt.kategorie}-${produkt.produktName}`}>
                {neuerAbschnitt && (
                  <div className="border-t bg-muted/40 px-3 py-1.5 text-xs font-semibold">
                    {kategorieLabel(produkt.kategorie)}
                  </div>
                )}
                {einzigeVariante ? (
                  <StatistikZeile
                    label={formatPositionName(
                      produkt.produktName,
                      einzigeVariante.varianteName,
                    )}
                    ausgegebeneMenge={produkt.ausgegebeneMenge}
                    umsatzCents={produkt.umsatzCents}
                  />
                ) : (
                  <>
                    <StatistikZeile
                      label={produkt.produktName}
                      ausgegebeneMenge={produkt.ausgegebeneMenge}
                      umsatzCents={produkt.umsatzCents}
                      bold
                    />
                    {produkt.varianten.map((variante) => (
                      <StatistikZeile
                        key={`${String(variante.varianteId)}-${variante.varianteName}`}
                        label={variante.varianteName}
                        ausgegebeneMenge={variante.ausgegebeneMenge}
                        umsatzCents={variante.umsatzCents}
                        indent
                      />
                    ))}
                  </>
                )}
              </Fragment>
            )
          })}
        </div>
      )}
    </div>
  )
}
