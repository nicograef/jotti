import { zodResolver } from '@hookform/resolvers/zod'
import { useForm } from 'react-hook-form'
import { z } from 'zod'

import { userBackend } from '@/admin/components/benutzer/hooks'
import type { User } from '@/admin/components/benutzer/User'
import { UpdateUserSchema } from '@/admin/components/benutzer/UserBackend'
import { NameField, UsernameField } from '@/components/common/FormFields'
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
} from '@/components/ui/dialog'
import { FieldGroup } from '@/components/ui/field'
import { Spinner } from '@/components/ui/spinner'
import { useFormActionSubmit } from '@/hooks/use-form-action-submit'

import { RoleField } from './RoleField'

const FormDataSchema = UpdateUserSchema.omit({ id: true })
type FormData = z.infer<typeof FormDataSchema>

interface EditUserDialogProps {
  user: User
  // Beim eigenen Konto bleibt die Rolle gesperrt: eine Herabstufung sperrte den
  // letzten Admin aus. Das Backend lehnt sie zusätzlich mit cannot_demote_self ab.
  isSelf: boolean
  updated: () => void
  close: () => void
}

export function EditUserDialog(props: EditUserDialogProps) {
  const form = useForm<FormData>({
    defaultValues: props.user,
    resolver: zodResolver(FormDataSchema),
    mode: 'onTouched',
  })

  const { loading, run: runSave } = useFormActionSubmit({
    form,
    actionLabel: 'Helfer speichern',
    fieldErrorsByCode: {
      username_already_exists: {
        username: 'Dieser Benutzername ist bereits vergeben.',
      },
    },
  })

  const onOpenChange = (isOpen: boolean) => {
    if (!isOpen) {
      form.reset()
      props.close()
    }
  }

  const onSubmit = async (data: FormData) => {
    await runSave(async () => {
      await userBackend.updateUser({
        id: props.user.id,
        ...data,
      })
      props.updated()
      props.close()
    })
  }

  return (
    <Dialog open onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[425px]">
        <DialogHeader className="mb-4">
          <DialogTitle>{props.user.name}</DialogTitle>
          <DialogDescription>
            {props.isSelf
              ? 'Du kannst Name und Benutzername ändern. Die eigene Rolle bleibt gesperrt, damit du dich nicht aussperrst.'
              : 'Du kannst Name, Benutzername und Rolle des Helfers ändern.'}
          </DialogDescription>
        </DialogHeader>
        <DialogBody>
          <form
            id="user-form"
            onSubmit={(e) => {
              e.preventDefault()
              void form.handleSubmit(onSubmit)()
            }}
          >
            <FieldGroup>
              <NameField form={form} placeholder="Vor- und Nachname eingeben" />
              <UsernameField form={form} withLabel />
              <RoleField form={form} disabled={props.isSelf} />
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
            form="user-form"
            disabled={loading || !form.formState.isValid}
          >
            {loading ? <Spinner /> : null} Speichern
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
