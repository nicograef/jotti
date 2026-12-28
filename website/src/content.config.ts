import { docsSchema } from '@astrojs/starlight/schema'
import { glob } from 'astro/loaders'
import { defineCollection } from 'astro:content'

import { docSlug, publishedDocs } from './lib/published-docs'

export const collections = {
  docs: defineCollection({
    loader: glob({
      base: '../docs',
      pattern: [...publishedDocs],
      // Damit die Landing `/` frei bleibt.
      generateId: ({ entry }) => docSlug(entry),
    }),
    schema: docsSchema(),
  }),
}
