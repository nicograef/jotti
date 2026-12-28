import { z } from 'zod'

// The backend never returns soft-deleted entities, so `deleted` is missing here.
export const EntityStatus = {
  ACTIVE: 'active',
  INACTIVE: 'inactive',
} as const
export const EntityStatusSchema = z.enum(EntityStatus)
