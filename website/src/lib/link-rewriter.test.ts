import { describe, expect, it } from 'vitest'

import { rewriteDocLink } from './link-rewriter'
import { publishedDocs } from './published-docs'

const repoBaseUrl = 'https://github.com/nicograef/jotti/blob/main'

function rewrite(target: string, sourcePath = 'verfahrensdokumentation.md') {
  return rewriteDocLink({ target, sourcePath, publishedDocs, repoBaseUrl })
}

describe('rewriteDocLink', () => {
  it('mappt ein veröffentlichtes Dokument auf seine Website-Route', () => {
    expect(rewrite('steuerrecht.md')).toBe('/docs/steuerrecht/')
  })

  it('hängt den Anker an die Website-Route an (Slug der Zielüberschrift)', () => {
    expect(rewrite('steuerrecht.md#5-pfand')).toBe('/docs/steuerrecht/#5-pfand')
  })

  it('löst Links aus einem Unterordner über `../` auf', () => {
    const href = rewriteDocLink({
      target: '../steuerrecht.md#5-pfand',
      sourcePath: 'leitfaden/installation.md',
      publishedDocs,
      repoBaseUrl,
    })
    expect(href).toBe('/docs/steuerrecht/#5-pfand')
  })

  it('erzeugt für veröffentlichte Dokumente in Unterordnern verschachtelte Routen', () => {
    const href = rewriteDocLink({
      target: 'checkliste.md',
      sourcePath: 'leitfaden/installation.md',
      publishedDocs: ['leitfaden/checkliste.md'],
      repoBaseUrl,
    })
    expect(href).toBe('/docs/leitfaden/checkliste/')
  })

  it('verweist auf private Dokumente per GitHub-URL', () => {
    expect(rewrite('handbuch.md#313-tse-architektur')).toBe(
      `${repoBaseUrl}/docs/handbuch.md#313-tse-architektur`,
    )
    expect(rewrite('compliance.md#3-tse')).toBe(
      `${repoBaseUrl}/docs/compliance.md#3-tse`,
    )
  })

  it('verweist auf Dateien außerhalb von docs/ per GitHub-URL', () => {
    expect(rewrite('../LICENSE', 'lizenzmodell.md')).toBe(
      `${repoBaseUrl}/LICENSE`,
    )
  })

  it('führt TERMS.md auf die Seite der Nutzungsbedingungen', () => {
    expect(rewrite('../../TERMS.md', 'leitfaden/checkliste.md')).toBe(
      '/nutzungsbedingungen/',
    )
  })

  it('löst Links aus dem Repo-Wurzelverzeichnis auf', () => {
    expect(rewrite('SERVICE.md', '../TERMS.md')).toBe(
      `${repoBaseUrl}/SERVICE.md`,
    )
  })

  it('lässt externe Links und mailto unverändert', () => {
    expect(rewrite('https://github.com/nicograef/jotti')).toBe(
      'https://github.com/nicograef/jotti',
    )
    expect(rewrite('mailto:graef.nico@gmail.com')).toBe(
      'mailto:graef.nico@gmail.com',
    )
  })

  it('lässt reine Anker (gleiches Dokument) unverändert', () => {
    expect(rewrite('#36-das-festzelt-muster')).toBe('#36-das-festzelt-muster')
  })
})
