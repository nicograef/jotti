import { Package } from 'lucide-react'

import type { DruckstationConfig } from '@/admin/components/druck/DruckstationBackend'
import { EmptyState } from '@/components/common/EmptyState'
import type { Produkt } from '@/lib/produktSchemas'

import { HinweisKarte } from '../components/HinweisKarte'
import { groupProdukteByKategorie, kategorieZusatz } from './produktGrouping'
import { ProduktItem } from './ProduktItem'

interface ProdukteProps {
  loading: boolean
  produkte: Produkt[]
  druckstationen: DruckstationConfig[]
  onEdit: (produkt: Produkt) => void
  onDelete: (produktId: number) => Promise<void>
  // Jede Änderung ohne eigene Meldung: die Liste lädt neu.
  onChanged: () => void
  onVarianteCreated: (variante: { name: string }) => void
  onVarianteDeleted: () => void
}

export function Produkte(props: ProdukteProps) {
  if (props.produkte.length === 0 && !props.loading) {
    return (
      <EmptyState
        icon={Package}
        title="Keine Produkte vorhanden"
        description="Erstelle ein neues Produkt und füge Varianten mit Preisen hinzu."
      />
    )
  }

  const gruppen = groupProdukteByKategorie(props.produkte)

  return (
    <div className="my-4 flex flex-col gap-8">
      {gruppen.map((gruppe) => {
        const zusatz = kategorieZusatz(
          gruppe.kategorie,
          gruppe.produkte,
          props.druckstationen,
        )
        return (
          <section key={gruppe.kategorie}>
            <h2 className="mb-2 text-sm font-semibold uppercase tracking-wide text-muted-foreground">
              {gruppe.label}
              {zusatz !== '' && (
                <span className="font-normal normal-case tracking-normal">
                  {' · '}
                  {zusatz}
                </span>
              )}
            </h2>
            <div className="rounded-lg border px-4">
              {gruppe.produkte.map((produkt, index) => (
                <ProduktItem
                  key={produkt.id}
                  loading={props.loading}
                  produkt={produkt}
                  katalog={props.produkte}
                  isFirst={index === 0}
                  isLast={index === gruppe.produkte.length - 1}
                  onEdit={props.onEdit}
                  onDelete={props.onDelete}
                  onChanged={props.onChanged}
                  onVarianteCreated={props.onVarianteCreated}
                  onVarianteDeleted={props.onVarianteDeleted}
                />
              ))}
            </div>
          </section>
        )
      })}

      <HinweisKarte>
        <strong className="text-foreground">Ausverkauft?</strong> Schalter aus
        statt löschen — die Variante verschwindet sofort von den Service-Handys,
        bleibt aber in allen Berichten. Löschen ist im „···"-Menü möglich.
      </HinweisKarte>
    </div>
  )
}
