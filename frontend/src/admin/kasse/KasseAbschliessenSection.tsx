import { zodResolver } from '@hookform/resolvers/zod'
import { useQueryClient } from '@tanstack/react-query'
import { Calculator } from 'lucide-react'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { NavLink } from 'react-router'
import { toast } from 'sonner'
import { z } from 'zod'

import {
  kasseBackend,
  KASSENBESTAND_KEY,
  useKassenbestand,
} from '@/admin/components/kasse/hooks'
import {
  KasseAbschliessenSchema,
  type KassenabschlussErgebnis,
  SignaturenAusstehendDetailsSchema,
} from '@/admin/components/kasse/KasseBackend'
import {
  ABGESCHLOSSENE_KASSENSITZUNGEN_KEY,
  useLiveReporting,
} from '@/admin/components/reporting/hooks'
import type { LiveReportingData } from '@/admin/components/reporting/types'
import { WarnKarte } from '@/admin/components/WarnKarte'
import { EuroField } from '@/components/common/FormFields'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogBody,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { useActionSubmit } from '@/hooks/use-action-submit'
import { useOffenerVorgang } from '@/hooks/use-offener-vorgang'
import { BackendError } from '@/lib/Backend'
import {
  cn,
  formatAnzahl,
  formatEuro,
  formatEuroMitVorzeichen,
} from '@/lib/utils'

import { ZaehlhilfeDialog } from './ZaehlhilfeDialog'

function abschlussErfolgMeldung(ergebnis: KassenabschlussErgebnis): string {
  const hinweise: string[] = []
  if (ergebnis.ausfallResteAnzahl > 0) {
    hinweise.push(
      `${formatAnzahl(ergebnis.ausfallResteAnzahl, 'Vorgang wird', 'Vorgänge werden')} nach Rückkehr der TSE nachsigniert.`,
    )
  }
  if (ergebnis.fehlgeschlagenAnzahl > 0) {
    hinweise.push(
      `${formatAnzahl(ergebnis.fehlgeschlagenAnzahl, 'Vorgang', 'Vorgänge')} hat die TSE abgelehnt. ${ergebnis.fehlgeschlagenAnzahl === 1 ? 'Er bleibt' : 'Sie bleiben'} ohne Signatur.`,
    )
  }
  if (ergebnis.ohneKonfigurationAnzahl > 0) {
    hinweise.push(
      `${formatAnzahl(ergebnis.ohneKonfigurationAnzahl, 'Vorgang', 'Vorgänge')} ohne TSE-Signatur (keine TSE konfiguriert).`,
    )
  }
  return hinweise.length > 0
    ? `Kasse abgeschlossen. ${hinweise.join(' ')}`
    : 'Kasse abgeschlossen.'
}

function signaturenAusstehendMeldung(anzahl: number): string {
  const kern =
    anzahl <= 0
      ? 'Es sind noch Vorgänge nicht signiert'
      : anzahl === 1
        ? 'Ein Vorgang ist noch nicht signiert'
        : `${String(anzahl)} Vorgänge sind noch nicht signiert`
  return `Der Abschluss wartet: ${kern}. Die TSE holt gerade auf – bitte gleich erneut abschließen.`
}

// Ab diesem Betrag rät die Rückfrage zum Nachzählen.
const GROSSE_DIFFERENZ_CENTS = 2000

// Anzeige-Differenz als Ist − Soll: negativ = Fehlbetrag, positiv = Überschuss.
// Das gebuchte Event trägt Soll − Ist (`abschlussBestand.differenzCents`); nur das Anzeige-Vorzeichen ist gedreht.
function anzeigeDifferenz(
  sollCents: number | null,
  istCents: number | null,
): number | null {
  return sollCents === null || istCents === null ? null : istCents - sollCents
}

function OffeneTischeWarnung({
  liveData,
  abschlussUnterbrochen,
}: {
  liveData: LiveReportingData | null
  abschlussUnterbrochen: boolean
}) {
  if (liveData === null || liveData.offeneTische.length === 0) return null
  const { offeneTische: tische, offeneSaldiCents: saldoCents } = liveData
  return (
    <WarnKarte className="mt-4">
      <p>
        <strong className="text-destructive">
          {`${formatAnzahl(tische.length, 'Tisch ist', 'Tische sind')} noch offen (${formatEuro(saldoCents)}).`}
        </strong>{' '}
        {abschlussUnterbrochen
          ? 'Schließ erneut ab, danach lassen sich die Tische abrechnen.'
          : 'Erst abrechnen lassen — solange Tische offen sind, lehnt jotti den Abschluss ab.'}
      </p>
      <ul className="mt-2 flex flex-wrap gap-x-4 gap-y-1">
        {tische.map((tisch) => (
          <li key={tisch.tischId}>
            <NavLink
              to={`/service/tische/${String(tisch.tischId)}`}
              className="underline underline-offset-4"
            >
              {`${tisch.tischName}: ${formatEuro(tisch.saldoCents)}`}
            </NavLink>
          </li>
        ))}
      </ul>
    </WarnKarte>
  )
}

function euroOderStrich(
  cents: number | null,
  format: (cents: number) => string = formatEuro,
): string {
  return cents === null ? '—' : format(cents)
}

function VergleichsWert({
  label,
  children,
  className,
}: {
  label: string
  children: string
  className?: string
}) {
  return (
    <div className="sm:text-right">
      <div className="text-muted-foreground">{label}</div>
      <div className={cn('text-base', className ?? 'font-semibold')}>
        {children}
      </div>
    </div>
  )
}

// Live-Rechnung neben dem Eingabefeld; negativ = Fehlbetrag in Rot.
function BestandVergleich({
  sollBestandCents,
  gezaehltCents,
  differenzCents,
}: {
  sollBestandCents: number | null
  gezaehltCents: number | null
  differenzCents: number | null
}) {
  return (
    <div className="flex flex-wrap gap-x-6 gap-y-2 text-sm">
      <VergleichsWert label="Soll">
        {euroOderStrich(sollBestandCents)}
      </VergleichsWert>
      <VergleichsWert label="Gezählt">
        {euroOderStrich(gezaehltCents)}
      </VergleichsWert>
      <VergleichsWert
        label="Differenz"
        className={cn(
          'font-bold',
          differenzCents !== null && differenzCents < 0 && 'text-destructive',
        )}
      >
        {euroOderStrich(differenzCents, formatEuroMitVorzeichen)}
      </VergleichsWert>
    </div>
  )
}

function Zeile({
  label,
  wert,
  hervorgehoben = false,
  warnend = false,
}: {
  label: string
  wert: string
  hervorgehoben?: boolean
  warnend?: boolean
}) {
  return (
    <div
      className={cn(
        'flex justify-between gap-4',
        hervorgehoben && 'font-medium',
        warnend && 'text-destructive',
      )}
    >
      <dt className={hervorgehoben ? undefined : 'text-muted-foreground'}>
        {label}
      </dt>
      <dd>{wert}</dd>
    </div>
  )
}

function AbschlussBestaetigungDialog({
  open,
  onOpenChange,
  loading,
  sollBestandCents,
  istBestandCents,
  summary,
  onAbschliessen,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  loading: boolean
  sollBestandCents: number | null
  istBestandCents: number | null
  summary: LiveReportingData['summary'] | null
  onAbschliessen: () => void
}) {
  const differenzCents = anzeigeDifferenz(sollBestandCents, istBestandCents)
  const grosseDifferenz =
    differenzCents !== null &&
    Math.abs(differenzCents) >= GROSSE_DIFFERENZ_CENTS
  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Kasse abschließen?</AlertDialogTitle>
          <AlertDialogDescription>
            Kassensturz und Tagesabschluss (Z-Bon) werden in einem Schritt
            gebucht. Dieser Vorgang kann nicht rückgängig gemacht werden.
          </AlertDialogDescription>
        </AlertDialogHeader>

        <AlertDialogBody className="space-y-4 text-sm">
          <dl className="space-y-1">
            <Zeile
              label="Soll-Bestand"
              wert={euroOderStrich(sollBestandCents)}
            />
            <Zeile
              label="Ist-Bestand (gezählt)"
              wert={euroOderStrich(istBestandCents)}
            />
            <Zeile
              label="Differenz"
              wert={euroOderStrich(differenzCents, formatEuroMitVorzeichen)}
              hervorgehoben
              warnend={grosseDifferenz}
            />
          </dl>
          {grosseDifferenz && (
            <p className="text-destructive">
              Das ist viel. Zähl das Bargeld noch einmal, bevor du abschließt.
            </p>
          )}

          <div>
            <p className="mb-1 font-medium">Z-Bon-Vorschau</p>
            <dl className="space-y-1">
              <Zeile
                label="Umsatz"
                wert={euroOderStrich(summary?.gesamtUmsatzCents ?? null)}
              />
              <Zeile
                label="Stornierungen"
                wert={euroOderStrich(summary?.gesamtStornierungenCents ?? null)}
              />
              <Zeile
                label="Geldtransit"
                wert={euroOderStrich(summary?.geldtransitCents ?? null)}
              />
            </dl>
          </div>
        </AlertDialogBody>

        <AlertDialogFooter>
          <AlertDialogCancel disabled={loading}>Abbrechen</AlertDialogCancel>
          <AlertDialogAction
            variant="warn"
            disabled={loading}
            onClick={(e) => {
              e.preventDefault()
              onAbschliessen()
            }}
          >
            Kasse abschließen
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}

const ZaehlungSchema = KasseAbschliessenSchema.pick({ istBestandCents: true })
type FormEingabe = z.input<typeof ZaehlungSchema>
type FormData = z.output<typeof ZaehlungSchema>

export function KasseAbschliessenSection({
  kassensitzungNr,
  abschlussUnterbrochen,
  onSuccess,
}: {
  kassensitzungNr: number
  abschlussUnterbrochen: boolean
  onSuccess: () => void
}) {
  const queryClient = useQueryClient()
  const { kassenbestand } = useKassenbestand(kassensitzungNr)
  const {
    liveData,
    isPending: tischeLaden,
    isError: tischeFehler,
  } = useLiveReporting()
  const [dialogOpen, setDialogOpen] = useState(false)
  const [zaehlhilfeOpen, setZaehlhilfeOpen] = useState(false)
  // Die bestätigte Zählung samt dem Soll-Bestand, gegen den gezählt wurde. Ein
  // späterer Abruf darf ihn nicht verschieben, sonst gälte ein Verkauf als Fehlbetrag.
  const [zaehlung, setZaehlung] = useState<{
    istBestandCents: number
    sollBestandCents: number
  } | null>(null)

  const form = useForm<FormEingabe, unknown, FormData>({
    defaultValues: { istBestandCents: null },
    resolver: zodResolver(ZaehlungSchema),
    mode: 'onTouched',
  })

  // Eingetippter Ist-Bestand und offene Rückfrage sind offene Vorgänge; den
  // laufenden Abschluss meldet useActionSubmit.
  useOffenerVorgang(form.formState.isDirty || dialogOpen)

  const verwirfZaehlung = () => {
    setDialogOpen(false)
    form.reset()
    setZaehlung(null)
  }

  // Ohne den Abschluss im Cache zeigte die Übersicht kurz die Erststart-Liste.
  const abgeschlossen = () => {
    verwirfZaehlung()
    queryClient.removeQueries({
      queryKey: [ABGESCHLOSSENE_KASSENSITZUNGEN_KEY],
    })
    onSuccess()
  }

  // Ein gescheiterter Versuch kann die Differenz schon gebucht haben; das
  // verschiebt den Soll-Bestand.
  const ladeKassenbestandNeu = () => {
    void queryClient.invalidateQueries({ queryKey: [KASSENBESTAND_KEY] })
  }

  const { loading, run } = useActionSubmit({
    actionLabel: 'Kasse abschließen',
    onCode: {
      // Gate-Block bei noch ausstehenden Signaturen (409): der Dialog bleibt
      // offen, derselbe Button fordert den Abschluss erneut an.
      signaturen_ausstehend: (error) => {
        const details = SignaturenAusstehendDetailsSchema.safeParse(
          error.details,
        )
        toast.warning(
          signaturenAusstehendMeldung(
            details.success ? details.data.anzahl : 0,
          ),
        )
        ladeKassenbestandNeu()
      },
      // Retry nach verlorener Antwort: der erste Versuch hat schon abgeschlossen.
      kasse_nicht_geoeffnet: () => {
        toast.info('Die Kasse ist bereits abgeschlossen.')
        abgeschlossen()
      },
    },
    // Ein abgebrochener Abschluss kann die Sitzung in wird_abgeschlossen
    // zurücklassen; erst der neu geladene Status zeigt das an.
    onError: (error) => {
      if (
        error instanceof BackendError &&
        error.code === 'buchungen_nach_kassensturz'
      ) {
        verwirfZaehlung()
      }
      ladeKassenbestandNeu()
      onSuccess()
    },
  })

  const sollBestandCents = kassenbestand?.sollBestandCents ?? null
  // Live-Rechnung mit dem aktuell eingetippten Wert; useWatch ist memoisierbar
  // (anders als form.watch).
  const gezaehltCents = useWatch({
    control: form.control,
    name: 'istBestandCents',
  })
  const liveDifferenzCents = anzeigeDifferenz(sollBestandCents, gezaehltCents)

  // Im unterbrochenen Abschluss lehnt das Backend jede Zahlung ab; erst ein
  // neuer Versuch gibt die Tische frei. Ohne Tischdaten entscheidet das Backend.
  const tischeSperren =
    !abschlussUnterbrochen &&
    !tischeFehler &&
    (tischeLaden || liveData?.offeneTische.length !== 0)

  const onSubmit = (data: FormData) => {
    if (sollBestandCents === null) return
    setZaehlung({ istBestandCents: data.istBestandCents, sollBestandCents })
    setDialogOpen(true)
  }

  const handleAbschliessen = async () => {
    if (zaehlung === null) return
    await run(async () => {
      const ergebnis = await kasseBackend.kasseAbschliessen(
        zaehlung.istBestandCents,
        zaehlung.sollBestandCents,
      )
      toast.success(abschlussErfolgMeldung(ergebnis))
      abgeschlossen()
    })
  }

  return (
    <>
      <p className="text-muted-foreground text-sm">
        Bargeld zählen, Betrag eintragen — Kassensturz und Tagesabschluss
        (Z-Bon) werden in einem Schritt gebucht. Das lässt sich nicht rückgängig
        machen.
      </p>

      <OffeneTischeWarnung
        liveData={liveData}
        abschlussUnterbrochen={abschlussUnterbrochen}
      />

      <form
        onSubmit={(e) => {
          e.preventDefault()
          void form.handleSubmit(onSubmit)()
        }}
        className="mt-4 flex flex-col gap-4 rounded-lg border p-4"
      >
        <div className="flex flex-wrap items-end gap-4">
          <EuroField
            form={form}
            name="istBestandCents"
            label="Gezählter Ist-Bestand"
            placeholder="z.B. 342,50"
            className="w-44"
            leerIstNull
          />
          <Button
            type="button"
            variant="outline"
            onClick={() => {
              setZaehlhilfeOpen(true)
            }}
          >
            <Calculator />
            Zählhilfe öffnen
          </Button>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-4 border-t pt-4">
          <BestandVergleich
            sollBestandCents={sollBestandCents}
            gezaehltCents={gezaehltCents}
            differenzCents={liveDifferenzCents}
          />
          <Button
            type="submit"
            variant="warn"
            className="h-auto min-h-9 max-w-full whitespace-normal"
            disabled={sollBestandCents === null || tischeSperren}
          >
            Kasse endgültig abschließen…
          </Button>
        </div>

        <span className="text-muted-foreground text-xs">
          Kleine Differenzen sind normal und werden automatisch dokumentiert.
        </span>
      </form>

      <ZaehlhilfeDialog
        open={zaehlhilfeOpen}
        onOpenChange={setZaehlhilfeOpen}
        onUebernehmen={(summeCents) => {
          form.setValue('istBestandCents', summeCents, {
            shouldValidate: true,
            shouldDirty: true,
          })
        }}
      />

      <AbschlussBestaetigungDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        loading={loading}
        sollBestandCents={zaehlung?.sollBestandCents ?? null}
        istBestandCents={zaehlung?.istBestandCents ?? null}
        summary={liveData?.summary ?? null}
        onAbschliessen={() => void handleAbschliessen()}
      />
    </>
  )
}
