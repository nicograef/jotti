// Die Produktiv-CSP (reverse-proxy/Caddyfile.rocks) erlaubt nur `script-src 'self'`, Starlight
// liefert aber `is:inline`-Skripte. Nicht-ausführbare Typen wie JSON-LD blockt sie nicht.

import type { AstroIntegration } from 'astro'
import { createHash } from 'node:crypto'
import { readFile, writeFile, readdir, mkdir } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { join } from 'node:path'

// Der Kommentar steht zuerst, damit ein `<script>` darin mit verschluckt wird. Ein Skript kann
// laut HTML kein `</script>` enthalten, der nicht-gierige Body ist daher sicher.
const COMMENT_OR_SCRIPT_RE =
  /<!--[\s\S]*?-->|<script\b([^>]*)>([\s\S]*?)<\/script>/gi

// Fehlt das type-Attribut oder ist es leer, gilt das Skript als klassisches JS.
const EXECUTABLE_TYPES = new Set([
  'module',
  'text/javascript',
  'application/javascript',
  'text/ecmascript',
  'application/ecmascript',
])

function isExecutableScript(attrs: string): boolean {
  const match = /\btype\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))/i.exec(attrs)
  if (!match) return true
  // Unbeteiligte Gruppen sind zur Laufzeit undefined.
  const groups: readonly (string | undefined)[] = match
  const type = (groups[1] ?? groups[2] ?? groups[3] ?? '').trim().toLowerCase()
  return type === '' || EXECUTABLE_TYPES.has(type)
}

async function htmlFiles(dir: string): Promise<string[]> {
  const entries = await readdir(dir, { withFileTypes: true })
  const files: string[] = []
  for (const entry of entries) {
    const full = join(dir, entry.name)
    if (entry.isDirectory()) files.push(...(await htmlFiles(full)))
    else if (entry.name.endsWith('.html')) files.push(full)
  }
  return files
}

export function externalizeInlineScripts(): AstroIntegration {
  return {
    name: 'externalize-inline-scripts',
    hooks: {
      'astro:build:done': async ({ dir, logger }) => {
        const distDir = fileURLToPath(dir)
        const assetsDir = join(distDir, '_astro')
        await mkdir(assetsDir, { recursive: true })

        // hash → Skriptinhalt
        const scripts = new Map<string, string>()
        let externalized = 0

        for (const file of await htmlFiles(distDir)) {
          const html = await readFile(file, 'utf8')
          const rewritten = html.replace(
            COMMENT_OR_SCRIPT_RE,
            (match, attrs?: string, body?: string) => {
              // Ein HTML-Kommentar bleibt unverändert.
              if (attrs === undefined) return match
              if (/\ssrc\s*=/.test(attrs)) return match
              if (body === undefined || body.trim() === '') return match
              if (!isExecutableScript(attrs)) return match

              const hash = createHash('sha256')
                .update(body)
                .digest('hex')
                .slice(0, 16)
              scripts.set(hash, body)
              externalized++
              return `<script${attrs} src="/_astro/inline-${hash}.js"></script>`
            },
          )

          if (rewritten !== html) await writeFile(file, rewritten)
        }

        await Promise.all(
          [...scripts].map(([hash, body]) =>
            writeFile(join(assetsDir, `inline-${hash}.js`), body),
          ),
        )

        logger.info(
          `${String(externalized)} Inline-Skript(e) externalisiert (CSP: kein inline script).`,
        )
      },
    },
  }
}
