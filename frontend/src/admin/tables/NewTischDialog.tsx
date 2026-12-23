import { zodResolver } from '@hookform/resolvers/zod'
import { Plus } from 'lucide-react'
import { useId, useState } from 'react'
import { Controller, useForm, useWatch } from 'react-hook-form'
import { z } from 'zod'

import { tischBackend } from '@/admin/components/tische/hooks'
import type { Tisch } from '@/admin/components/tische/Tisch'
import {
  CreateTischSchema,
  TischAnzahlSchema,
} from '@/admin/components/tische/TischBackend'
import { NameField } from '@/components/common/FormFields'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogBody,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import { Switch } from '@/components/ui/switch'
import { useFormActionSubmit } from '@/hooks/use-form-action-submit'

// anzahl null: ein einzelner Tisch; NaN: Reihe gewählt, Anzahl noch leer.
const FormDataSchema = CreateTischSchema.extend({
  anzahl: TischAnzahlSchema.nullable(),
})
type FormData = z.infer<typeof FormDataSchema>

// Nur Anzeige: Verbindlich nummeriert das Backend (NaechsteNamen in
// domain/tisch/namen.go) nach derselben Regel.
function reihenVorschau(
  name: string,
  anzahl: number | null,
  tische: Tisch[],
): string | null {
  const basis = name.trim()
  if (basis === '' || !TischAnzahlSchema.safeParse(anzahl).success) return null
  const nummern = tische
    .filter((t) => t.name.startsWith(`${basis} `))
    .map((t) => t.name.slice(basis.length + 1))
    .filter((rest) => /^\d+$/.test(rest) && Number(rest) < 2 ** 31)
    .map(Number)
  const erste = Math.max(0, ...nummern) + 1
  const letzte = erste + Number(anzahl) - 1
  return erste === letzte
    ? `${basis} ${String(erste)}`
    : `${basis} ${String(erste)} bis ${basis} ${String(letzte)}`
}

interface NewTischDialogProps {
  tische: Tisch[]
  created: (tisch: FormData) => void
}

export function NewTischDialog(props: NewTischDialogProps) {
  const [open, setOpen] = useState(false)
  const mehrereId = useId()
  const anzahlId = useId()
  const form = useForm<FormData>({
    defaultValues: { name: '', anzahl: null },
    resolver: zodResolver(FormDataSchema),
    mode: 'onTouched',
  })

  const { loading, run } = useFormActionSubmit({
    form,
    actionLabel: 'Tisch anlegen',
    fieldErrorsByCode: {
      tisch_already_exists: { name: 'Dieser Name ist bereits vergeben.' },
      invalid_tisch_data: { name: 'Der Name ist mit der Nummer zu lang.' },
    },
  })

  const [name, anzahl] = useWatch({
    control: form.control,
    name: ['name', 'anzahl'],
  })
  const mehrere = anzahl !== null
  const vorschau = reihenVorschau(name, anzahl, props.tische)

  const onSubmit = async (data: FormData) => {
    await run(async () => {
      await tischBackend.createTisch({
        name: data.name,
        ...(data.anzahl !== null && { anzahl: data.anzahl }),
      })
      form.reset()
      setOpen(false)
      props.created(data)
    })
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(isOpen) => {
        setOpen(isOpen)
        if (!isOpen) form.reset()
      }}
    >
      <DialogTrigger asChild>
        <Button>
          <Plus /> Neuer Tisch
        </Button>
      </DialogTrigger>
      <DialogContent className="sm:max-w-[425px]">
        <DialogHeader className="mb-4">
          <DialogTitle>Neuen Tisch anlegen</DialogTitle>
          <DialogDescription>
            Den Namen kannst du später jederzeit ändern.
          </DialogDescription>
        </DialogHeader>
        <DialogBody>
          <form
            id="table-form"
            onSubmit={(e) => {
              e.preventDefault()
              void form.handleSubmit(onSubmit)()
            }}
          >
            <FieldGroup>
              <NameField
                form={form}
                placeholder={mehrere ? 'z.B. Tisch' : 'z.B. Tisch 34'}
              />
              <Controller
                name="anzahl"
                control={form.control}
                render={({ field, fieldState }) => (
                  <>
                    <Field orientation="horizontal">
                      <FieldLabel htmlFor={mehrereId}>
                        Mehrere Tische
                      </FieldLabel>
                      <Switch
                        id={mehrereId}
                        checked={mehrere}
                        onCheckedChange={(an) => {
                          field.onChange(an ? NaN : null)
                        }}
                      />
                    </Field>
                    {mehrere && (
                      <Field
                        data-invalid={fieldState.invalid}
                        className="gap-1"
                      >
                        <FieldLabel htmlFor={anzahlId}>Anzahl</FieldLabel>
                        <Input
                          id={anzahlId}
                          ref={field.ref}
                          name={field.name}
                          onBlur={field.onBlur}
                          value={Number.isNaN(anzahl) ? '' : String(anzahl)}
                          onChange={(e) => {
                            const ziffern = e.target.value.replace(/\D/g, '')
                            field.onChange(
                              ziffern === '' ? NaN : Number(ziffern),
                            )
                          }}
                          inputMode="numeric"
                          autoComplete="off"
                          placeholder="z.B. 20"
                          aria-invalid={fieldState.invalid}
                        />
                        {fieldState.invalid && (
                          <FieldError errors={[fieldState.error]} />
                        )}
                        {vorschau !== null && (
                          <FieldDescription>{vorschau}</FieldDescription>
                        )}
                      </Field>
                    )}
                  </>
                )}
              />
            </FieldGroup>
          </form>
        </DialogBody>

        <DialogFooter className="mt-4">
          <DialogClose asChild>
            <Button variant="outline" disabled={loading}>
              Abbrechen
            </Button>
          </DialogClose>
          <Button
            type="submit"
            form="table-form"
            disabled={loading || !form.formState.isValid}
          >
            {loading ? <Spinner /> : null}{' '}
            {mehrere ? 'Tische anlegen' : 'Tisch anlegen'}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
