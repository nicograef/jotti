import { describe, expect, it } from 'vitest'

import { leseEinladung } from './einladung'

describe('leseEinladung', () => {
  it.each([
    ['#benutzer=admin&code=123456', { benutzername: 'admin', code: '123456' }],
    ['#benutzer=petra', { benutzername: 'petra', code: '' }],
    ['#benutzer=admin&code=12345', { benutzername: 'admin', code: '' }],
    ['#benutzer=admin&code=1234567', { benutzername: 'admin', code: '' }],
    ['#benutzer=admin&code=12a456', { benutzername: 'admin', code: '' }],
    ['#code=123456', { benutzername: '', code: '123456' }],
    ['', { benutzername: '', code: '' }],
  ])('liest %j', (hash, erwartet) => {
    expect(leseEinladung(hash)).toEqual(erwartet)
  })
})
