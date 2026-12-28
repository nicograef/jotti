import type { Produkt, Variante } from '@/lib/produktSchemas'
import type { Position } from '@/service/tisch/Bestellung'
import type { UnbezahltePosition } from '@/service/tisch/Tisch'

export const testVariante: Variante = {
  id: 1,
  name: 'Normal',
  preisCents: 350,
  status: 'active',
  pfandVarianteId: null,
}

export const testProdukt: Produkt = {
  id: 1,
  name: 'Bratwurst',
  kategorie: 'essen',
  steuersatz: 'ermaessigt',
  pfand: false,
  status: 'active',
  varianten: [testVariante],
}

export const testPfandProdukt: Produkt = {
  ...testProdukt,
  id: 9,
  name: 'Pfand',
  kategorie: 'sonstiges',
  steuersatz: 'regel',
  pfand: true,
  varianten: [{ ...testVariante, id: 19, name: 'Glas', preisCents: 200 }],
}

export function testPosition(overrides: Partial<Position> = {}): Position {
  return {
    positionId: '00000000-0000-4000-8000-000000000001',
    varianteId: 1,
    produktName: 'Bratwurst',
    varianteName: 'Normal',
    kategorie: 'essen',
    steuersatz: 'regel',
    einzelpreisCents: 350,
    menge: 1,
    bestellerUserId: 1,
    bestellerName: 'Tester',
    ...overrides,
  }
}

// Ohne Override die eigene Position der anfragenden Servicekraft.
export function testUnbezahltePosition(
  overrides: Partial<UnbezahltePosition> = {},
): UnbezahltePosition {
  return { ...testPosition(overrides), eigene: true, ...overrides }
}
