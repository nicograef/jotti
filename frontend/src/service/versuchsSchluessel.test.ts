import { describe, expect, it } from 'vitest'

import { mitVersuchsSchluessel } from './versuchsSchluessel'

async function versuch(
  inhalt: unknown,
  gelingt: boolean,
  menge = 4,
): Promise<string> {
  let schluessel = ''
  await mitVersuchsSchluessel(inhalt, [{ positionId: 'p1', menge }], (s) => {
    schluessel = s
    return gelingt ? Promise.resolve() : Promise.reject(new Error('verloren'))
  }).catch(() => undefined)
  return schluessel
}

describe('mitVersuchsSchluessel', () => {
  it('behält den Schlüssel eines Inhalts über andere Versuche hinweg, bis einer gelingt', async () => {
    const erster = await versuch(['a', 1], false)
    const anderer = await versuch(['b', 1], false)
    const wiederholung = await versuch(['a', 1], true)
    const danach = await versuch(['a', 1], true)

    expect(anderer).not.toBe(erster)
    expect(wiederholung).toBe(erster)
    expect(danach).not.toBe(erster)
  })

  // Vier waren da, der erste Storno kam an, seine Antwort nicht: Auf dem frischen
  // Stand mit drei ist derselbe Storno ein zweiter.
  it('gibt demselben Inhalt einen neuen Schlüssel, wenn sich die verfügbare Menge geändert hat', async () => {
    const erster = await versuch(['c', 1], false, 4)
    const zweiter = await versuch(['c', 1], false, 3)

    expect(zweiter).not.toBe(erster)
    expect(await versuch(['c', 1], true, 4)).toBe(erster)
  })
})
