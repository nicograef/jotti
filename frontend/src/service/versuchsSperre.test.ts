import { describe, expect, it } from 'vitest'

import { dockKnoepfe } from './versuchsSperre'

describe('dockKnoepfe', () => {
  const ruhig = {
    leer: true,
    pfandAngebot: false,
    pfandCents: 0,
    zustand: 'frei',
    pfandZustand: 'frei',
  } as const

  it.each([
    {
      fall: 'unbeantwortete Zahlung ohne Auswahl',
      stand: { ...ruhig, zustand: 'ungeklaert', pfandAngebot: true },
      knoepfe: { kassieren: true, pfandZurueck: false },
    },
    {
      fall: 'unbeantwortetes Pfand ohne Pfand-Artikel',
      stand: { ...ruhig, pfandZustand: 'ungeklaert' },
      knoepfe: { kassieren: false, pfandZurueck: true },
    },
    {
      fall: 'nichts gewählt, kein Pfand-Artikel',
      stand: ruhig,
      knoepfe: { kassieren: false, pfandZurueck: false },
    },
  ] as const)('$fall', ({ stand, knoepfe }) => {
    expect(dockKnoepfe(stand)).toEqual(knoepfe)
  })
})
