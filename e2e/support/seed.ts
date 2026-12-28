import type { APIRequestContext } from '@playwright/test'
import { expect } from '@playwright/test'

// startseite: Muster der URL, auf die die Anmeldung je Rolle weiterleitet.
export interface Zugangsdaten {
  username: string
  password: string
  startseite: RegExp
}

export interface SeedZugangsdaten {
  admin: Zugangsdaten
  serviceleitung: Zugangsdaten
  service: Zugangsdaten
}

// Servicekräfte landen im zuletzt genutzten Arbeitsmodus; in einem frischen Browser
// ist das die Tischauswahl.
const STARTSEITE_ADMIN = /\/admin\/auswertung$/
const STARTSEITE_SERVICE = /\/service\/(tische|direktverkauf)$/

type SeedAntwort = Record<
  keyof SeedZugangsdaten,
  Omit<Zugangsdaten, 'startseite'>
>

// Der Endpunkt existiert nur, wenn der Stack mit JOTTI_ENABLE_TEST_API=1 läuft.
export async function resetAndSeed(
  request: APIRequestContext,
): Promise<SeedZugangsdaten> {
  const response = await request.post('/api/test/reset-and-seed')
  expect(
    response.ok(),
    `reset-and-seed muss erfolgreich sein (Status ${response.status().toString()}: ${await response.text()})`,
  ).toBeTruthy()
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the API answers untyped JSON
  const antwort = (await response.json()) as SeedAntwort
  return {
    admin: { ...antwort.admin, startseite: STARTSEITE_ADMIN },
    serviceleitung: {
      ...antwort.serviceleitung,
      startseite: STARTSEITE_SERVICE,
    },
    service: { ...antwort.service, startseite: STARTSEITE_SERVICE },
  }
}
