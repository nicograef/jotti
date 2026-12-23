import { z } from 'zod'

import type { BackendClient } from '@/lib/Backend'
import {
  KategorieSchema,
  type Produkt,
  ProduktIdSchema,
  ProduktSchema,
  SteuersatzSchema,
  VarianteIdSchema,
} from '@/lib/produktSchemas'

import {
  NameEingabeSchema,
  PreisCentsEingabeSchema,
  type Richtung,
  RichtungSchema,
} from './Produkt'

const ProduktEingabeSchema = z.object({
  name: NameEingabeSchema,
  kategorie: KategorieSchema,
  steuersatz: SteuersatzSchema,
  pfand: z.boolean(),
})

export const CreateProduktSchema = ProduktEingabeSchema.extend({
  variante: z.object({
    name: NameEingabeSchema,
    preisCents: PreisCentsEingabeSchema,
  }),
})

export const UpdateProduktSchema = ProduktEingabeSchema.extend({
  id: ProduktIdSchema,
})

const VerschiebeProduktSchema = z.object({
  id: ProduktIdSchema,
  richtung: RichtungSchema,
})

export const CreateVarianteSchema = z.object({
  produktId: ProduktIdSchema,
  name: NameEingabeSchema,
  preisCents: PreisCentsEingabeSchema,
  pfandVarianteId: VarianteIdSchema.nullable(),
})

export const UpdateVarianteSchema = z.object({
  id: VarianteIdSchema,
  name: NameEingabeSchema,
  preisCents: PreisCentsEingabeSchema,
  pfandVarianteId: VarianteIdSchema.nullable(),
})

const VerschiebeVarianteSchema = z.object({
  id: VarianteIdSchema,
  richtung: RichtungSchema,
})

const ProduktIdBodySchema = z.object({
  produktId: ProduktIdSchema,
})

export class ProduktBackend {
  private readonly backend: BackendClient

  constructor(backend: BackendClient) {
    this.backend = backend
  }

  public async createProdukt(
    newProdukt: z.infer<typeof CreateProduktSchema>,
  ): Promise<number> {
    const body = CreateProduktSchema.parse(newProdukt)
    const { id } = await this.backend.post(
      'admin/create-produkt',
      body,
      z.object({ id: ProduktIdSchema }),
    )
    return id
  }

  public async updateProdukt(
    updatedProdukt: z.infer<typeof UpdateProduktSchema>,
  ): Promise<void> {
    const body = UpdateProduktSchema.parse(updatedProdukt)
    await this.backend.post('admin/update-produkt', body)
  }

  public async verschiebeProdukt(
    id: number,
    richtung: Richtung,
  ): Promise<void> {
    const body = VerschiebeProduktSchema.parse({ id, richtung })
    await this.backend.post('admin/verschiebe-produkt', body)
  }

  public async getAllProdukte(): Promise<Produkt[]> {
    const { produkte } = await this.backend.post(
      'admin/get-all-produkte',
      {},
      z.object({ produkte: z.array(ProduktSchema) }),
    )
    return produkte
  }

  public async createVariante(
    newVariante: z.infer<typeof CreateVarianteSchema>,
  ): Promise<number> {
    const body = CreateVarianteSchema.parse(newVariante)
    const { id } = await this.backend.post(
      'admin/create-variante',
      body,
      z.object({ id: VarianteIdSchema }),
    )
    return id
  }

  public async updateVariante(
    updatedVariante: z.infer<typeof UpdateVarianteSchema>,
  ): Promise<void> {
    const body = UpdateVarianteSchema.parse(updatedVariante)
    await this.backend.post('admin/update-variante', body)
  }

  public async verschiebeVariante(
    id: number,
    richtung: Richtung,
  ): Promise<void> {
    const body = VerschiebeVarianteSchema.parse({ id, richtung })
    await this.backend.post('admin/verschiebe-variante', body)
  }

  public async sortiereVariantenAlphabetisch(produktId: number): Promise<void> {
    const body = ProduktIdBodySchema.parse({ produktId })
    await this.backend.post('admin/sortiere-varianten', body)
  }

  public async aktiviereVariante(id: number): Promise<void> {
    const body = { id: VarianteIdSchema.parse(id) }
    await this.backend.post('admin/activate-variante', body)
  }

  public async deaktiviereVariante(id: number): Promise<void> {
    const body = { id: VarianteIdSchema.parse(id) }
    await this.backend.post('admin/deactivate-variante', body)
  }

  // Atomar im Backend: entweder alle aktiven Varianten oder keine.
  public async deaktiviereAlleVarianten(produktId: number): Promise<void> {
    const body = ProduktIdBodySchema.parse({ produktId })
    await this.backend.post('admin/deactivate-varianten', body)
  }

  public async deleteProdukt(id: number): Promise<void> {
    const body = { id: ProduktIdSchema.parse(id) }
    await this.backend.post('admin/delete-produkt', body)
  }

  public async deleteVariante(produktId: number, id: number): Promise<void> {
    const body = {
      produktId: ProduktIdSchema.parse(produktId),
      id: VarianteIdSchema.parse(id),
    }
    await this.backend.post('admin/delete-variante', body)
  }
}
