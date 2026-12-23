import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { NavLink, useLocation, useNavigate } from 'react-router'
import type { z } from 'zod'

import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
} from '@/components/ui/card'
import { FieldGroup } from '@/components/ui/field'
import { Spinner } from '@/components/ui/spinner'
import { useAnmeldung } from '@/hooks/use-anmeldung'
import { useFormActionSubmit } from '@/hooks/use-form-action-submit'
import { authBackend, SetPasswordSchema } from '@/lib/AuthBackend'
import { leseEinladung } from '@/lib/einladung'

import { NewPasswordField, OTPField, UsernameField } from './FormFields'
import { Wortmarke } from './Wortmarke'

type FormData = z.infer<typeof SetPasswordSchema>

export function PasswordForm() {
  const navigate = useNavigate()
  const location = useLocation()
  const anmelden = useAnmeldung()
  const form = useForm<FormData>({
    resolver: zodResolver(SetPasswordSchema),
    mode: 'onTouched',
    defaultValues: { username: '', password: '', onetimePassword: '' },
  })

  // Der Router behält das Fragment im Speicher, auch nachdem es aus der Adresse
  // gelöscht ist.
  const eingeladen = leseEinladung(location.hash).benutzername !== ''

  useEffect(() => {
    if (location.hash === '') return
    const { benutzername, code } = leseEinladung(location.hash)
    if (benutzername !== '') form.setValue('username', benutzername)
    if (code !== '') form.setValue('onetimePassword', code)
    // Der Code darf weder in der Adresse noch im Verlauf stehen bleiben.
    window.history.replaceState(
      window.history.state,
      '',
      window.location.pathname + window.location.search,
    )
  }, [form, location])

  const { loading, run } = useFormActionSubmit({
    form,
    actionLabel: 'Passwort setzen',
    fieldErrorsByCode: {
      invalid_credentials: {
        username: 'Benutzername oder Einmalpasswort ungültig.',
        onetimePassword: 'Benutzername oder Einmalpasswort ungültig.',
      },
      already_has_password: {
        password: 'Dieses Konto hat bereits ein Passwort festgelegt.',
      },
    },
  })

  // Das Passwort ist gesetzt; scheitert nur die Anmeldung, bleibt der Weg über
  // die Anmeldeseite.
  const startseiteNachAnmeldung = async (data: FormData) => {
    try {
      return await anmelden(data.username, data.password)
    } catch (error: unknown) {
      console.error(error)
      return '/login'
    }
  }

  const onSubmit = async (data: FormData) => {
    await run(async () => {
      await authBackend.setPassword(
        data.username,
        data.password,
        data.onetimePassword,
      )
      await navigate(await startseiteNachAnmeldung(data))
    })
  }

  return (
    <Card className="w-full max-w-sm">
      <CardHeader>
        <Wortmarke as="h1" className="text-[38px] text-center" />
      </CardHeader>
      <CardDescription className="text-center mb-4 px-8">
        {eingeladen
          ? 'Leg zuerst dein eigenes Passwort fest.'
          : 'Lege ein neues Passwort für dein Konto fest.'}
      </CardDescription>
      <CardContent>
        <form
          id="password-form"
          onSubmit={(e) => {
            e.preventDefault()
            void form.handleSubmit(onSubmit)()
          }}
        >
          <FieldGroup className="gap-2">
            <UsernameField form={form} />
            <NewPasswordField form={form} />
          </FieldGroup>
          <FieldGroup className="my-8">
            <OTPField form={form} />
          </FieldGroup>
        </form>
      </CardContent>
      <CardFooter className="flex-col gap-4">
        <Button
          type="submit"
          form="password-form"
          className="w-full"
          disabled={loading}
        >
          {loading ? <Spinner /> : null} Passwort festlegen
        </Button>
        <Button asChild className="w-full" variant="link" disabled={loading}>
          <NavLink to="/login">Zum Login</NavLink>
        </Button>
      </CardFooter>
    </Card>
  )
}
