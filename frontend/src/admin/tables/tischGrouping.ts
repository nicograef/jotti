import type { Tisch } from '@/admin/components/tische/Tisch'

const WEITERE_GRUPPE = 'Weitere'

export interface TischGruppe {
  name: string
  tische: Tisch[]
}

// 'Zelt 3' → { praefix: 'Zelt', nummer: 3 }; ohne abschließende Zahl gibt es
// keinen Präfix (nummer null).
function zerlegeNamen(name: string): {
  praefix: string
  nummer: number | null
} {
  const match = /^(.*?)(\d+)\s*$/.exec(name)
  const [, praefix, nummer] = match ?? []
  if (praefix === undefined || nummer === undefined) {
    return { praefix: '', nummer: null }
  }
  return { praefix: praefix.trim(), nummer: Number(nummer) }
}

// Tische without a trailing number, or with an empty prefix like '12', go to the group 'Weitere', always last.
// Within a group sort by the trailing number; groups keep first-appearance order (the backend sorts by ID).
export function gruppiereTische(tische: Tisch[]): TischGruppe[] {
  const gruppen = new Map<string, Tisch[]>()

  for (const tisch of tische) {
    const { praefix, nummer } = zerlegeNamen(tisch.name)
    const gruppenName =
      praefix !== '' && nummer !== null ? praefix : WEITERE_GRUPPE
    const bestehend = gruppen.get(gruppenName)
    if (bestehend) {
      bestehend.push(tisch)
    } else {
      gruppen.set(gruppenName, [tisch])
    }
  }

  const result: TischGruppe[] = []
  for (const [name, gruppenTische] of gruppen) {
    if (name === WEITERE_GRUPPE) {
      continue
    }
    result.push({
      name,
      tische: [...gruppenTische].sort(
        (a, b) =>
          (zerlegeNamen(a.name).nummer ?? 0) -
          (zerlegeNamen(b.name).nummer ?? 0),
      ),
    })
  }

  const weitere = gruppen.get(WEITERE_GRUPPE)
  if (weitere) {
    result.push({ name: WEITERE_GRUPPE, tische: weitere })
  }

  return result
}
