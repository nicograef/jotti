import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { toast } from 'sonner'
import { z } from 'zod'

import { kasseBackend } from '@/admin/components/kasse/hooks'
import { KassensitzungEroeffnenSchema } from '@/admin/components/kasse/KasseBackend'
import { useTSEStatus } from '@/admin/components/tse/hooks'
import {
  istTestUmgebung,
  istTSEUnbekannt,
  TSE_TEST_WARNUNG,
} from '@/admin/components/tse/tseAmpel'
import type { TSEStatus } from '@/admin/components/tse/TSEBackend'
import { EuroField, TextField } from '@/components/common/FormFields'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { FieldGroup } from '@/components/ui/field'
import { useActionSubmit } from '@/hooks/use-action-submit'

type FormData = z.infer<typeof KassensitzungEroeffnenSchema>

interface Rueckfrage {
  titel: string
  text: string
}

const TSE_LAEDT: Rueckfrage = {
  titel: 'TSE wird geprüft',
  text: 'jotti weiß noch nicht, ob die TSE gültig signiert. Trotzdem eröffnen?',
}

const TSE_UNBEKANNT: Rueckfrage = {
  titel: 'TSE-Status unbekannt',
  text: 'jotti kann gerade nicht prüfen, ob die TSE gültig signiert. Trotzdem eröffnen?',
}

// Der Status traf ein, während der Dialog schon offen war.
const TSE_BEREIT: Rueckfrage = {
  titel: 'TSE ist bereit',
  text: 'Die TSE ist eingerichtet. Kassentag jetzt eröffnen?',
}

// null heißt: Die TSE ist eingerichtet und läuft nicht in der Test-Umgebung.
function tseRueckfrage(
  tseStatus: TSEStatus | undefined,
  laedt: boolean,
): Rueckfrage | null {
  if (laedt) return TSE_LAEDT
  if (istTestUmgebung(tseStatus)) {
    return {
      titel: 'TSE läuft in der Test-Umgebung',
      text: `${TSE_TEST_WARNUNG} Trotzdem eröffnen?`,
    }
  }
  if (tseStatus?.istKonfiguriert === false) {
    return {
      titel: 'Keine TSE konfiguriert',
      text: 'Es ist keine technische Sicherheitseinrichtung (TSE) eingerichtet. Vorgänge dieses Kassentags werden nicht nach § 146a AO signiert. Trotzdem eröffnen?',
    }
  }
  return istTSEUnbekannt(tseStatus) ? TSE_UNBEKANNT : null
}

export function EroeffnenSection({ onSuccess }: { onSuccess: () => void }) {
  const { tseStatus, isPending: tseLaedt } = useTSEStatus()
  const rueckfrage = tseRueckfrage(tseStatus, tseLaedt)
  const [tseDialogOpen, setTseDialogOpen] = useState(false)
  const [pendingData, setPendingData] = useState<FormData | null>(null)

  const form = useForm<FormData>({
    defaultValues: {
      bezeichnung: '',
      betragCents: 0,
    },
    resolver: zodResolver(KassensitzungEroeffnenSchema),
    mode: 'onTouched',
  })

  const { loading, run } = useActionSubmit({
    actionLabel: 'Kassentag eröffnen',
    onCode: {
      // Retry nach verlorener Antwort: der erste Versuch hat schon eröffnet.
      kasse_bereits_geoeffnet: () => {
        toast.info('Die Kasse ist bereits geöffnet.')
        setTseDialogOpen(false)
        onSuccess()
      },
    },
  })

  const eroeffnen = async (data: FormData) => {
    await run(async () => {
      await kasseBackend.kassensitzungEroeffnen(
        data.bezeichnung,
        data.betragCents,
      )
      toast.success('Kassentag eröffnet.')
      setTseDialogOpen(false)
      onSuccess()
    })
  }

  const onSubmit = async (data: FormData) => {
    if (rueckfrage === null) {
      await eroeffnen(data)
      return
    }
    setPendingData(data)
    setTseDialogOpen(true)
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Kassentag eröffnen</CardTitle>
        <CardDescription>Die Kasse für den Verkaufstag öffnen</CardDescription>
      </CardHeader>
      <CardContent>
        <p className="text-muted-foreground text-sm mb-4">
          Trage den Anfangsbestand ein, also das Wechselgeld, das beim Start in
          der Kasse liegt. Der Kassentag läuft, bis die Kasse am Ende des Tages
          abgeschlossen wird.
        </p>
        <form
          onSubmit={(e) => {
            e.preventDefault()
            void form.handleSubmit(onSubmit)()
          }}
        >
          <FieldGroup>
            <TextField
              form={form}
              name="bezeichnung"
              label="Bezeichnung"
              placeholder="z.B. Sommerfest Tag 1"
              className="w-72"
            />
            <EuroField
              form={form}
              name="betragCents"
              label="Anfangsbestand"
              placeholder="z.B. 150,00"
              className="w-44"
            />
            <div>
              <Button type="submit" disabled={loading}>
                Kassentag eröffnen
              </Button>
            </div>
          </FieldGroup>
        </form>

        <AlertDialog open={tseDialogOpen} onOpenChange={setTseDialogOpen}>
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>
                {(rueckfrage ?? TSE_BEREIT).titel}
              </AlertDialogTitle>
              <AlertDialogDescription>
                {(rueckfrage ?? TSE_BEREIT).text}
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel disabled={loading}>
                Abbrechen
              </AlertDialogCancel>
              <AlertDialogAction
                disabled={loading}
                onClick={(e) => {
                  e.preventDefault()
                  if (pendingData) void eroeffnen(pendingData)
                }}
              >
                {rueckfrage === null ? 'Jetzt eröffnen' : 'Trotzdem eröffnen'}
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </CardContent>
    </Card>
  )
}
