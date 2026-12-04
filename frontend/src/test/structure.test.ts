import { expect, test } from 'vitest'

const sources = import.meta.glob<string>('/src/admin/**/*.{ts,tsx}', {
  query: '?raw',
  import: 'default',
  eager: true,
})

const SPECIFIER = /(?:from|import)\s*\(?\s*['"]([^'"]+)['"]/g

// Every folder below src/admin is a feature, except components: the shared admin layer.
const features = new Set(
  Object.keys(sources)
    .map((file) => /^\/src\/admin\/([^/]+)\//.exec(file)?.[1])
    .filter((name) => name !== undefined && name !== 'components'),
)

function featureOf(path: string): string | undefined {
  const name = /^\/src\/admin\/([^/]+)\//.exec(path)?.[1]
  return name !== undefined && features.has(name) ? name : undefined
}

function target(file: string, specifier: string): string {
  if (specifier.startsWith('@/')) return `/src/${specifier.slice(2)}`
  if (specifier.startsWith('.'))
    return new URL(specifier, `file://${file}`).pathname
  return specifier
}

test('no admin feature imports a sibling feature', () => {
  const offenders = Object.entries(sources).flatMap(([file, text]) =>
    [...text.matchAll(SPECIFIER)]
      .map((match) => match[1] ?? '')
      .filter((specifier) => {
        const other = featureOf(`${target(file, specifier)}/`)
        return other !== undefined && other !== featureOf(file)
      })
      .map((specifier) => `${file} imports ${specifier}`),
  )
  expect(offenders).toEqual([])
})
