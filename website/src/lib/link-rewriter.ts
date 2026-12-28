import { dirname, join } from 'node:path/posix'

// Die Links in `docs/` bleiben repo-relativ, damit GitHub und Editor sie auflösen.

export interface RewriteDocLinkOptions {
  /** Link-Ziel wie im Markdown geschrieben, z. B. `steuerrecht.md#anker`, `../TERMS.md`. */
  target: string
  /** Pfad des Quelldokuments relativ zu `docs/`, z. B. `verfahrensdokumentation.md`. */
  sourcePath: string
  /** Veröffentlichte Dokumente als Pfade relativ zu `docs/`. */
  publishedDocs: readonly string[]
  /** Basis-URL für GitHub-`blob`-Links, z. B. `https://github.com/nicograef/jotti/blob/main`. */
  repoBaseUrl: string
}

export function rewriteDocLink({
  target,
  sourcePath,
  publishedDocs,
  repoBaseUrl,
}: RewriteDocLinkOptions): string {
  if (/^(https?:|mailto:)/i.test(target)) return target

  const hashIndex = target.indexOf('#')
  const path = hashIndex === -1 ? target : target.slice(0, hashIndex)
  const anchor = hashIndex === -1 ? '' : target.slice(hashIndex)

  if (path === '') return target

  // `../TERMS.md` aus `docs/` wird zu `TERMS.md` im Repo-Wurzelverzeichnis.
  const resolved = join(dirname(join('docs', sourcePath)), path)

  if (resolved === 'TERMS.md') return `/nutzungsbedingungen/${anchor}`

  const docsRelative = resolved.startsWith('docs/')
    ? resolved.slice('docs/'.length)
    : null

  if (docsRelative !== null && publishedDocs.includes(docsRelative)) {
    const slug = docsRelative.replace(/\.[^./]+$/, '')
    return `/docs/${slug}/${anchor}`
  }

  // Nicht veröffentlicht: auf die GitHub-Quelle zeigen.
  return `${repoBaseUrl}/${resolved}${anchor}`
}
