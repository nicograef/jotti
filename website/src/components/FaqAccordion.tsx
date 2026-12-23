import { useState } from 'react'
import { Plus } from 'lucide-react'

interface FaqItem {
  q: string
  a: string
}

const faqs: FaqItem[] = [
  {
    q: 'Was kostet jotti?',
    a: 'jotti selbst kostet 0 €. Dazu kommen die gesetzlich vorgeschriebene TSE, rund 13 € im Monat, und einmalig ein Bondrucker für 119–225 €. Ein eigener Server für ca. 10 € im Monat ist nur nötig, wenn ihr keinen Windows-Rechner habt. Der TSE-Betrag ist eine Orientierung: der Nettopreis eines Wiederverkäufers je Kasse, Stand 7. September 2026. fiskaly veröffentlicht keinen Preis. Fragt vor dem Vertrag nach Mindestlaufzeit und Mindestabnahme.',
  },
  {
    q: 'Warum nicht Excel oder eine Profi-Kasse?',
    a: 'Stift und Papier oder eine Excel-Tabelle bieten keine gemeinsame Tisch-Übersicht und erfüllen die gesetzlichen Kassenregeln (TSE, Belegausgabe) nicht. Eine Profi-Kasse kann das, ist aber für den täglichen Gastrobetrieb gemacht. jotti ist für zwei, drei Feste im Jahr gedacht: Es ist kostenlos, läuft auf euren eigenen Handys und bringt TSE-Anbindung, Kassenbelege und den Export fürs Finanzamt mit.',
  },
  {
    q: 'Ist jotti wirklich TSE-konform?',
    a: 'jotti bringt die fiskalischen Bausteine mit: eine BSI-zertifizierte Cloud-TSE von fiskaly, Belegausgabe nach § 146a AO, ein Kassenjournal, das jede Buchung unveränderbar festhält (GoBD), und den DSFinV-K-Export v2.4. Den konformen Betrieb — TSE-Vertrag, Kassenmeldung, Aufbewahrung — verantwortet der Verein als Betreiber.',
  },
  {
    q: 'Brauchen wir spezielle Hardware?',
    a: 'Ja, einen Bondrucker. Er kostet einmalig 119–225 €, druckt auf 80 mm breites Papier, versteht ESC/POS und hängt per Kabel oder WLAN in eurem Netzwerk. Alles andere habt ihr meist schon: einen Windows-Rechner, WLAN mit Internet und die Handys eurer Helfer.',
  },
  {
    q: 'Können die Helfer ihre eigenen Handys nutzen?',
    a: 'Genau dafür ist jotti gebaut. Servicekräfte öffnen die Adresse im Browser, melden sich per Einmalpasswort an und kassieren sofort — die App lässt sich als Icon auf den Startbildschirm legen (PWA), ganz ohne App Store.',
  },
  {
    q: 'Wie installieren wir jotti?',
    a: 'Ihr ladet das Release als ZIP von der GitHub-Releases-Seite herunter, entpackt es und startet den enthaltenen Starter — dafür braucht ihr Docker Desktop auf dem Rechner. Der Leitfaden für Vereine führt euch Schritt für Schritt durch die Einrichtung.',
  },
  {
    q: 'Gibt es Unterstützung beim Einrichten?',
    a: 'Ja. Die Software bleibt kostenlos — wer sich Einrichtung, Hosting oder Schulung der Helfer nicht allein zutraut, kann diese Unterstützung auf Anfrage kostenpflichtig dazubuchen. Sie ist freiwillig und unabhängig von jotti; die Verantwortung für den Betrieb bleibt bei eurem Verein. Schreibt einfach kurz, was ihr braucht.',
  },
  {
    q: 'Für welche Vereine ist jotti gedacht?',
    a: 'Für eingetragene Vereine (e.V.) und andere Organisationen ohne Gewinnerzielungsabsicht mit temporären Veranstaltungen — Vereinsfeste, Sommerfeste, Weihnachtsmärkte, Konzerte. Nicht für Dauerbetrieb (Restaurants, Cafés) oder Kartenzahlung.',
  },
  {
    q: 'Ist der Quellcode offen?',
    a: 'Der Quellcode ist öffentlich einsehbar (source-available) — zum Lernen, Evaluieren und für Sicherheitsprüfungen. jotti ist kein Open-Source-Projekt im OSI-Sinn; jede Nutzung setzt eine kostenlose Nutzungsvereinbarung mit dem Autor voraus.',
  },
]

export default function FaqAccordion() {
  // Index des offenen Items, -1 = alle geschlossen. Das erste ist offen, damit
  // die erste Antwort im SSR-HTML auch ohne JavaScript sichtbar ist.
  const [open, setOpen] = useState(0)

  return (
    <div className="mt-10 flex flex-col gap-3">
      {faqs.map((item, index) => {
        const isOpen = index === open
        const buttonId = `faq-button-${String(index)}`
        const panelId = `faq-panel-${String(index)}`
        return (
          <div
            key={item.q}
            className="overflow-hidden rounded-[15px] border transition-colors"
            style={{
              borderColor: isOpen ? 'var(--primary)' : 'var(--border)',
              background: isOpen
                ? 'color-mix(in srgb, var(--primary) 4%, var(--card))'
                : 'var(--card)',
            }}
          >
            <h3 className="m-0">
              <button
                type="button"
                id={buttonId}
                aria-expanded={isOpen}
                aria-controls={panelId}
                onClick={() => {
                  setOpen(isOpen ? -1 : index)
                }}
                className="flex w-full items-center justify-between gap-4 px-[22px] py-[19px] text-left focus-visible:outline-2 focus-visible:outline-offset-[-2px] focus-visible:outline-brand"
              >
                <span className="font-brand text-[17px] font-semibold">
                  {item.q}
                </span>
                <span
                  className="shrink-0 text-muted transition-transform duration-200"
                  style={{ transform: isOpen ? 'rotate(45deg)' : 'none' }}
                  aria-hidden="true"
                >
                  <Plus size={20} />
                </span>
              </button>
            </h3>
            <div
              id={panelId}
              role="region"
              aria-labelledby={buttonId}
              hidden={!isOpen}
              className="max-w-[64ch] px-[22px] pb-[21px] text-[15px] leading-[1.62] text-muted"
            >
              {item.a}
            </div>
          </div>
        )
      })}
    </div>
  )
}
