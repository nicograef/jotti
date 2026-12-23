import { useEffect, useId, useRef, useState } from 'react'
import type { SyntheticEvent } from 'react'
import { ArrowRight, Check, Copy } from 'lucide-react'

import type { AnfrageFehler, AnfrageFelder } from '../lib/anfrage-mailto'
import {
  artOptionen,
  buildAnfrageMail,
  buildMailtoUrl,
  hatFehler,
  validateAnfrage,
} from '../lib/anfrage-mailto'
import { nutzungsbedingungenUrl } from '../lib/links'

const feldKlassen =
  'w-full rounded-[11px] border border-card-border bg-background px-3.5 text-[15px] text-foreground outline-none transition-colors focus:border-brand focus:ring-[3px] focus:ring-[color:var(--ring)]'

const leereFelder: AnfrageFelder = {
  verein: '',
  sitz: '',
  name: '',
  email: '',
  art: artOptionen[0],
  message: '',
}

type Pflichtfeld = keyof AnfrageFehler

interface TextfeldProps {
  name: Pflichtfeld
  label: string
  placeholder: string
  type?: 'text' | 'email'
  value: string
  fehler: string | undefined
  onChange: (name: Pflichtfeld, value: string) => void
}

function Textfeld({
  name,
  label,
  placeholder,
  type = 'text',
  value,
  fehler,
  onChange,
}: TextfeldProps) {
  const fehlerId = useId()
  return (
    <label className="block">
      <span className="mb-1.5 block text-[15px] font-semibold">{label}</span>
      <input
        name={name}
        type={type}
        value={value}
        onChange={(event) => {
          onChange(name, event.target.value)
        }}
        placeholder={placeholder}
        required
        aria-invalid={fehler ? true : undefined}
        aria-describedby={fehler ? fehlerId : undefined}
        className={`${feldKlassen} h-[46px]`}
      />
      {fehler && (
        <p
          id={fehlerId}
          className="mt-1.5 text-[15px] text-[var(--sp-red-text)]"
        >
          {fehler}
        </p>
      )}
    </label>
  )
}

export default function AnfrageFormular() {
  const [felder, setFelder] = useState<AnfrageFelder>(leereFelder)
  const [fehler, setFehler] = useState<AnfrageFehler>({})
  const [gesendet, setGesendet] = useState(false)
  const [ankuendigung, setAnkuendigung] = useState('')
  const [kopieren, setKopieren] = useState<'idle' | 'kopiert' | 'fehler'>(
    'idle',
  )

  const formRef = useRef<HTMLFormElement>(null)
  const gesendetRef = useRef<HTMLHeadingElement>(null)

  // Die Karte ist kürzer als das Formular: Ohne Sprung läge ihr Text am Handy
  // oberhalb des sichtbaren Bereichs.
  useEffect(() => {
    if (!gesendet) return
    gesendetRef.current?.focus({ preventScroll: true })
    gesendetRef.current?.scrollIntoView({ block: 'start' })
  }, [gesendet])

  function setFeld<K extends keyof AnfrageFelder>(
    key: K,
    value: AnfrageFelder[K],
  ) {
    setFelder((current) => ({ ...current, [key]: value }))
    if (key in fehler) {
      setFehler((current) =>
        Object.fromEntries(
          Object.entries(current).filter(([feld]) => feld !== key),
        ),
      )
    }
  }

  function onSubmit(event: SyntheticEvent<HTMLFormElement>) {
    event.preventDefault()
    const gefunden = validateAnfrage(felder)
    if (hatFehler(gefunden)) {
      setFehler(gefunden)
      setAnkuendigung(
        'Der E-Mail-Entwurf konnte nicht geöffnet werden. Bitte füllt die markierten Pflichtfelder aus.',
      )
      const erstesFeld = (['verein', 'sitz', 'name', 'email'] as const).find(
        (key) => gefunden[key],
      )
      if (erstesFeld) {
        formRef.current
          ?.querySelector<HTMLElement>(`[name="${erstesFeld}"]`)
          ?.focus()
      }
      return
    }
    setAnkuendigung('')
    // JS-Navigation statt eines nativen <form action="mailto:">, das die
    // Produktiv-CSP (form-action 'self') blockt.
    window.location.href = buildMailtoUrl(felder)
    setKopieren('idle')
    setGesendet(true)
  }

  if (gesendet) {
    const mail = buildAnfrageMail(felder)

    // navigator.clipboard fehlt in unsicheren Kontexten und alten Browsern
    // und wirft dann synchron — deshalb try/catch statt .then/.catch.
    async function kopiereText() {
      try {
        await navigator.clipboard.writeText(mail.text)
        setKopieren('kopiert')
        window.setTimeout(() => {
          setKopieren('idle')
        }, 2000)
      } catch {
        setKopieren('fehler')
      }
    }

    return (
      <div
        role="status"
        aria-atomic="false"
        className="relative overflow-hidden rounded-[22px] border border-card-border bg-card p-8 text-center shadow-[var(--shadow)]"
      >
        <div
          className="absolute inset-x-0 top-0 h-[5px]"
          style={{ background: 'var(--spectral)' }}
          aria-hidden="true"
        ></div>
        <div className="flex flex-col items-center">
          <div
            className="pop-in flex h-[88px] w-[88px] items-center justify-center rounded-full text-brand"
            style={{
              background: 'color-mix(in srgb, var(--primary) 16%, transparent)',
            }}
          >
            <Check size={46} strokeWidth={2.4} aria-hidden="true" />
          </div>
          <h3
            ref={gesendetRef}
            tabIndex={-1}
            className="font-brand mt-6 outline-none text-[26px] font-bold tracking-[-0.02em]"
          >
            E-Mail-Entwurf geöffnet
          </h3>
          <p className="mt-3 max-w-[34em] text-[15.5px] leading-relaxed text-muted">
            Der Entwurf ist geöffnet. Prüft ihn in eurem Mailprogramm und{' '}
            <strong>sendet ihn ab</strong>. Erst damit ist die
            Nutzungsvereinbarung geschlossen.
          </p>
          <a
            href="#herunterladen"
            className="btn btn-primary mt-5 max-[359px]:px-4"
          >
            Weiter zu Schritt 2
            <ArrowRight size={17} aria-hidden="true" />
          </a>
          <div className="mt-5 w-full text-left">
            <p className="text-[15px] text-muted">
              Öffnet sich kein Entwurf oder habt ihr kein Mailprogramm? Kopiert
              die Angaben unten und verschickt die E-Mail selbst.
            </p>
            <dl className="mt-2.5 flex flex-col gap-1 text-[15px]">
              <div className="flex gap-1.5">
                <dt className="font-semibold">An:</dt>
                <dd className="min-w-0 break-words select-all">
                  {mail.empfaenger}
                </dd>
              </div>
              <div className="flex gap-1.5">
                <dt className="font-semibold">Betreff:</dt>
                <dd className="min-w-0 break-words select-all">
                  {mail.betreff}
                </dd>
              </div>
            </dl>
            <label className="mt-2.5 block">
              <span className="mb-1 block text-[15px] font-semibold">Text</span>
              <textarea
                readOnly
                value={mail.text}
                rows={7}
                className="w-full resize-y rounded-[11px] border border-card-border bg-background px-3.5 py-2.5 text-[15px] leading-relaxed text-foreground outline-none focus:border-brand focus:ring-[3px] focus:ring-[color:var(--ring)]"
              />
            </label>
            <button
              type="button"
              onClick={() => {
                void kopiereText()
              }}
              className="btn btn-ghost mt-2.5"
            >
              {kopieren === 'kopiert' ? (
                <>
                  <Check size={16} aria-hidden="true" />
                  Kopiert
                </>
              ) : (
                <>
                  <Copy size={16} aria-hidden="true" />
                  Kopieren
                </>
              )}
            </button>
            {kopieren === 'fehler' && (
              <p className="mt-1.5 text-[15px] text-[var(--sp-red-text)]">
                Kopieren war nicht möglich. Bitte den Text im Feld markieren und
                manuell kopieren.
              </p>
            )}
          </div>
          <button
            type="button"
            onClick={() => {
              setKopieren('idle')
              setGesendet(false)
            }}
            className="btn btn-ghost mt-7"
          >
            Zurück zum Formular
          </button>
        </div>
      </div>
    )
  }

  return (
    <form
      ref={formRef}
      onSubmit={onSubmit}
      noValidate
      className="relative overflow-hidden rounded-[22px] border border-card-border bg-card p-[30px] shadow-[var(--shadow)]"
    >
      <div
        className="absolute inset-x-0 top-0 h-[5px]"
        style={{ background: 'var(--spectral)' }}
        aria-hidden="true"
      ></div>

      <div role="alert" className="sr-only">
        {ankuendigung}
      </div>

      <div className="flex flex-col gap-[15px]">
        <Textfeld
          name="verein"
          label="Verein / Organisation"
          placeholder="TSV Musterhausen e.V."
          value={felder.verein}
          fehler={fehler.verein}
          onChange={setFeld}
        />
        <Textfeld
          name="sitz"
          label="Sitz"
          placeholder="Musterhausen"
          value={felder.sitz}
          fehler={fehler.sitz}
          onChange={setFeld}
        />
        <Textfeld
          name="name"
          label="Ansprechperson"
          placeholder="Vor- und Nachname"
          value={felder.name}
          fehler={fehler.name}
          onChange={setFeld}
        />
        <Textfeld
          name="email"
          label="E-Mail"
          placeholder="vorstand@musterhausen.de"
          type="email"
          value={felder.email}
          fehler={fehler.email}
          onChange={setFeld}
        />
        <label className="block">
          <span className="mb-1.5 block text-[15px] font-semibold">
            Rechtsform
          </span>
          <select
            name="art"
            value={felder.art}
            onChange={(event) => {
              setFeld('art', event.target.value)
            }}
            className={`${feldKlassen} h-[46px]`}
          >
            {artOptionen.map((option) => (
              <option key={option} value={option}>
                {option}
              </option>
            ))}
          </select>
        </label>

        <label className="block">
          <span className="mb-1.5 block text-[15px] font-semibold">
            Nachricht <span className="font-normal text-muted">(optional)</span>
          </span>
          <textarea
            name="message"
            rows={3}
            value={felder.message}
            onChange={(event) => {
              setFeld('message', event.target.value)
            }}
            placeholder="Für welche Veranstaltung möchtet ihr jotti nutzen?"
            className={`${feldKlassen} resize-y py-[11px]`}
          />
        </label>
      </div>

      <div className="mt-[22px] text-[15px] leading-relaxed">
        <p>
          Mit der E-Mail nehmt ihr die{' '}
          <a
            href={nutzungsbedingungenUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="font-semibold text-brand hover:underline"
          >
            Nutzungsbedingungen
          </a>{' '}
          an. Das Wichtigste daraus:
        </p>
        <ul className="mt-2 list-disc space-y-1 pl-5 text-muted">
          <li>
            jotti ist für euren Verein kostenlos, für eure eigenen
            Veranstaltungen.
          </li>
          <li>
            Ihr betreibt jotti selbst und verantwortet TSE, Meldung und
            Aufbewahrung.
          </li>
          <li>Es gibt keine Gewähr und keinen Anspruch auf Support.</li>
          <li>Beide Seiten können die Vereinbarung jederzeit beenden.</li>
        </ul>
      </div>

      <button type="submit" className="btn btn-primary mt-[22px] w-full">
        Vereinbarung abschließen
        <ArrowRight size={17} aria-hidden="true" />
      </button>
      <p className="mt-3.5 text-center text-[15px] leading-[1.5] text-muted">
        Kostenlos für Organisationen ohne Gewinnerzielungsabsicht. Das Formular
        öffnet nur einen vorbefüllten E-Mail-Entwurf — absenden müsst ihr ihn
        selbst.
      </p>
    </form>
  )
}
