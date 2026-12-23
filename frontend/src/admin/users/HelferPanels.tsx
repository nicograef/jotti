import type { ReactNode } from 'react'

function OnboardingSchritt({
  nummer,
  children,
}: {
  nummer: number
  children: ReactNode
}) {
  return (
    <div className="flex gap-2.5 text-sm leading-relaxed text-muted-foreground">
      <span className="flex size-5 shrink-0 items-center justify-center rounded-full border bg-background text-xs font-bold text-foreground">
        {nummer}
      </span>
      <span>{children}</span>
    </div>
  )
}

export function HelferPanels() {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-col gap-2.5 rounded-lg border bg-sidebar p-4">
        <span className="text-sm font-semibold">So kommt ein Helfer rein</span>
        <OnboardingSchritt nummer={1}>
          „Neuer Helfer“ anlegen — jotti erzeugt ein{' '}
          <strong className="text-foreground">Einmalpasswort</strong>.
        </OnboardingSchritt>
        <OnboardingSchritt nummer={2}>
          Passwort dem Helfer zeigen.
        </OnboardingSchritt>
        <OnboardingSchritt nummer={3}>
          Helfer wählt am eigenen Handy ein eigenes Passwort, meldet sich an und
          kann sofort arbeiten.
        </OnboardingSchritt>
      </div>

      <div className="flex flex-col gap-2 rounded-lg border p-4">
        <span className="text-sm font-semibold">Was Rollen dürfen</span>
        <span className="text-sm leading-relaxed text-muted-foreground">
          <strong className="text-foreground">Service</strong> bestellt &amp;
          kassiert · <strong className="text-foreground">Serviceleitung</strong>{' '}
          darf zusätzlich stornieren ·{' '}
          <strong className="text-foreground">Admin</strong> verwaltet alles
          hier.
        </span>
        <span className="text-sm leading-relaxed text-muted-foreground">
          Passwort vergessen? „···“ →{' '}
          <strong className="text-foreground">Passwort zurücksetzen</strong>{' '}
          erzeugt ein neues Einmalpasswort.
        </span>
      </div>
    </div>
  )
}
