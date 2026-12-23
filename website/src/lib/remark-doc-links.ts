import { dirname, relative } from 'node:path'

import { rewriteDocLink } from './link-rewriter'
import { publishedDocs } from './published-docs'

// mdast-Adapter für `rewriteDocLink`: stellt Quellpfad und Link-Knoten bei.
// Macht außerdem aus GitHub-Hinweisen (`> [!WARNING]`) Starlights Kästen.

export interface RemarkDocLinksOptions {
  /** Absoluter Pfad zum top-level `docs/`-Verzeichnis. */
  docsDir: string
  /** Basis-URL für GitHub-`blob`-Links, z. B. `https://github.com/nicograef/jotti/blob/main`. */
  repoBaseUrl: string
}

interface MdastNode {
  type: string
  url?: string
  value?: string
  name?: string
  children?: MdastNode[]
}

interface VFileLike {
  path?: string
  history?: string[]
}

export function remarkDocLinks({
  docsDir,
  repoBaseUrl,
}: RemarkDocLinksOptions) {
  return function transform(tree: MdastNode, file: VFileLike): void {
    const filePath = file.path ?? file.history?.at(-1)
    if (!filePath) return

    const sourcePath = relative(docsDir, filePath).split('\\').join('/')
    // Nur docs/ und Markdown im Repo-Wurzelverzeichnis (TERMS.md).
    if (sourcePath.startsWith('..') && dirname(sourcePath) !== '..') return

    visitLinks(tree, (node) => {
      if (node.url === undefined) return
      node.url = rewriteDocLink({
        target: node.url,
        sourcePath,
        publishedDocs,
        repoBaseUrl,
      })
    })
    wandleHinweise(tree, sourcePath)
  }
}

const hinweisArten = new Map([
  ['NOTE', 'note'],
  ['TIP', 'tip'],
  ['WARNING', 'caution'],
  ['CAUTION', 'danger'],
])

function wandleHinweise(node: MdastNode, sourcePath: string): void {
  for (const child of node.children ?? []) wandleHinweise(child, sourcePath)
  const text = node.children?.[0]?.children?.[0]
  if (node.type !== 'blockquote' || text?.value === undefined) return

  const marke = /^\[!([^\]]*)\]\s*/.exec(text.value)
  if (!marke) return

  const art = hinweisArten.get((marke[1] ?? '').toUpperCase())
  if (art === undefined) {
    throw new Error(
      `docs/${sourcePath}: unbekannter Hinweis ${marke[0].trim()}`,
    )
  }
  text.value = text.value.slice(marke[0].length)
  node.type = 'containerDirective'
  node.name = art
}

// Eigener Walk statt `unist-util-visit`: spart eine Abhängigkeit.
function visitLinks(node: MdastNode, fn: (node: MdastNode) => void): void {
  if (node.type === 'link' || node.type === 'definition') fn(node)
  for (const child of node.children ?? []) visitLinks(child, fn)
}
