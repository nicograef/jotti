import { zodResolver } from '@hookform/resolvers/zod'
import { useQueryClient } from '@tanstack/react-query'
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
import { AuthSingleton } from '@/lib/Auth'
import { authBackend, LoginSchema } from '@/lib/AuthBackend'
import { getActionErrorMessage } from '@/lib/errorMessages'
import { rueckwegNachLogin } from '@/lib/rueckweg'

import { PasswordField, UsernameField } from './FormFields'
import { Wortmarke } from './Wortmarke'

type FormData = z.infer<typeof LoginSchema>

export function LoginForm() {
  const navigate = useNavigate()
  const [suche] = useSearchParams()
  const queryClient = useQueryClient()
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
      const token = await authBackend.login(data.username, data.password)
      AuthSingleton.validateAndSetToken(token)
      // Jeder Weg zur Anmeldung (Abmelden, abgelaufenes Token) endet hier; auf
      // einem geteilten Gerät sähe die neue Servicekraft sonst kurz fremde Daten.
      queryClient.clear()
      await navigate(
        rueckwegNachLogin(suche) ?? (AuthSingleton.isAdmin ? '/admin' : '/'),
      )
    } catch (error: unknown) {
      console.error(error)
      form.setError('root', {
        type: 'manual',
        message: getActionErrorMessage({
          actionLabel: 'Anmeldung',
          error,
          byCode: {
            // Ohne zentrale Meldung.
            invalid_credentials: 'Benutzername oder Passwort ungültig.',
            // Die zentrale Meldung fordert zum Vergeben eines Passworts auf —
            // das kann nur ein Admin, nicht der Anmeldende selbst.
            no_password_set:
              'Für dieses Konto wurde noch kein Passwort festgelegt.',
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
