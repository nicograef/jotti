import { describe, expect, it } from 'vitest'

import { rueckwegNachLogin } from './rueckweg'

function rueckweg(weiter: string): string | null {
  return rueckwegNachLogin(new URLSearchParams({ weiter }))
}

describe('rueckwegNachLogin', () => {
  it.each([
    '/service/tische',
    '/service/tische/12',
    '/admin/tse-einrichtung',
    '/service/',
  ])('führt zurück auf %s', (pfad) => {
    expect(rueckweg(pfad)).toBe(pfad)
  })

  it.each([
    '',
    '/',
    '/login',
    '/servicefremd/tische',
    'service/tische',
    'https://boese.example/service/tische',
    'javascript:alert(1)//service/',
    '//boese.example/service/',
    '/\\boese.example/service/',
    '/\t/boese.example',
    '%2F%2Fboese.example',
    '/%2Fboese.example/service/',
    '/service//boese.example',
    '/service/\\boese.example',
    '/service/../../boese.example',
    '/service/..',
    '/service/%2e%2e/login',
    '/service/%252e%252e/login',
    '/service/..%2Flogin',
    '/admin/kasse?weiter=x',
    '/admin/kasse#x',
    '/service/tische\n',
  ])('verwirft %j', (pfad) => {
    expect(rueckweg(pfad)).toBeNull()
  })

  it('ergibt ohne weiter null', () => {
    expect(rueckwegNachLogin(new URLSearchParams())).toBeNull()
  })
})
