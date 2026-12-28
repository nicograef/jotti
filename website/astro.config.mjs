// @ts-check
import { unified } from '@astrojs/markdown-remark'
import react from '@astrojs/react'
import starlight from '@astrojs/starlight'
import tailwindcss from '@tailwindcss/vite'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'astro/config'

import { docGroups, docSlug } from './src/lib/published-docs.ts'
import { remarkDocLinks } from './src/lib/remark-doc-links.ts'
import { remarkStripComments } from './src/lib/remark-strip-comments.ts'
import { externalizeInlineScripts } from './src/lib/externalize-inline-scripts.ts'

const docsDir = fileURLToPath(new URL('../docs', import.meta.url))
const site = 'https://jotti.rocks'
const repoBaseUrl = 'https://github.com/nicograef/jotti/blob/main'

export default defineConfig({
  site,
  redirects: {
    '/docs/compliance': '/docs/leitfaden/pflichten/',
    '/docs/lizenzmodell': '/nutzungsbedingungen/',
    '/docs/produktbeschreibung': '/docs/leitfaden/was-ist-jotti/',
  },
  markdown: {
    processor: unified({
      remarkPlugins: [
        remarkStripComments,
        [remarkDocLinks, { docsDir, repoBaseUrl }],
      ],
    }),
  },
  integrations: [
    react(),
    starlight({
      title: 'jotti',
      // Starlights Inline-Theme-Init verletzt die CSP, siehe src/components/ThemeProvider.astro.
      components: {
        ThemeProvider: './src/components/ThemeProvider.astro',
        SocialIcons: './src/components/DocsLinks.astro',
      },
      logo: { src: './src/assets/jotti-symbol-klein.png', alt: '' },
      // Ohne den Eintrag verarbeitet Starlight nur Markdown unter src/content/docs.
      markdown: { processedDirs: ['../docs/'] },
      // Starlights Default zeigt auf ein fehlendes /favicon.svg.
      favicon: '/icons/jotti-icon-light-32.png',
      head: [
        {
          tag: 'meta',
          attrs: { property: 'og:image', content: `${site}/og.png` },
        },
        {
          tag: 'meta',
          attrs: { name: 'twitter:image', content: `${site}/og.png` },
        },
      ],
      // Root-Locale statt i18n-Routen: So sind auch die Framework-Texte deutsch.
      defaultLocale: 'root',
      locales: {
        root: { label: 'Deutsch', lang: 'de' },
      },
      customCss: ['./src/styles/starlight.css'],
      sidebar: docGroups.map((group) => ({
        label: group.label,
        items: group.items.map((item) => ({
          label: item.label,
          slug: docSlug(item.path),
        })),
      })),
    }),
    // Die Produktiv-CSP erlaubt nur `script-src 'self'`.
    externalizeInlineScripts(),
  ],
  vite: {
    plugins: [tailwindcss()],
    // Erzwingt externe Skriptdateien, auch für die React-Hydration (CSP).
    build: { assetsInlineLimit: 0 },
  },
})
