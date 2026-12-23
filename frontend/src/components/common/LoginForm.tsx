import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { NavLink, useNavigate, useSearchParams } from 'react-router'
import { z } from 'zod'

import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
} from '@/components/ui/card'
import { FieldError, FieldGroup } from '@/components/ui/field'
import { Spinner } from '@/components/ui/spinner'
import { useAnmeldung } from '@/hooks/use-anmeldung'
import { LoginSchema } from '@/lib/AuthBackend'
import { BackendError } from '@/lib/Backend'
import { getActionErrorMessage } from '@/lib/errorMessages'
import { rueckwegNachLogin } from '@/lib/rueckweg'

import { PasswordField, UsernameField } from './FormFields'
import { Wortmarke } from './Wortmarke'

type FormData = z.infer<typeof LoginSchema>

export function LoginForm() {
  const navigate = useNavigate()
  const [suche] = useSearchParams()
  const anmelden = useAnmeldung()
  const [loading, setLoading] = useState(false)
  const form = useForm<FormData>({
    resolver: zodResolver(LoginSchema),
    mode: 'onSubmit',
    defaultValues: { username: '', password: '' },
  })

  const onSubmit = async (data: FormData) => {
    setLoading(true)
    form.clearErrors('root')

    try {
      const startseite = await anmelden(data.username, data.password)
      await navigate(rueckwegNachLogin(suche) ?? startseite)
    } catch (error: unknown) {
      if (error instanceof BackendError && error.code === 'no_password_set') {
        await navigate(`/set-password#benutzer=${data.username}`)
        return
      }
      console.error(error)
      form.setError('root', {
        type: 'manual',
        message: getActionErrorMessage({
          actionLabel: 'Anmeldung',
          error,
          byCode: {
            // Ohne zentrale Meldung.
            invalid_credentials: 'Benutzername oder Passwort ungültig.',
          },
        }),
      })
    } finally {
      setLoading(false)
    }
  }

  return (
    <Card className="w-full max-w-sm">
      <CardHeader>
        <Wortmarke as="h1" className="text-[38px] text-center" />
      </CardHeader>
      {suche.get('abgelaufen') === '1' && (
        <CardDescription className="text-center px-8">
          Sitzung abgelaufen. Melde dich neu an, dann geht es hier weiter.
        </CardDescription>
      )}
      <CardContent>
        <form
          id="login-form"
          onSubmit={(e) => {
            e.preventDefault()
            void form.handleSubmit(onSubmit)()
          }}
        >
          <FieldGroup className="gap-2">
            <FieldError>{form.formState.errors.root?.message}</FieldError>
            <UsernameField form={form} />
            <PasswordField form={form} />
          </FieldGroup>
        </form>
      </CardContent>
      <CardFooter className="flex-col gap-4">
        <Button
          type="submit"
          form="login-form"
          className="w-full"
          disabled={loading}
        >
          {loading ? <Spinner /> : null} Anmelden
        </Button>
        <Button asChild className="w-full" variant="link" disabled={loading}>
          <NavLink to="/set-password">Neues Passwort festlegen</NavLink>
        </Button>
      </CardFooter>
    </Card>
  )
}
