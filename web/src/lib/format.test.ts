import { describe, expect, it } from 'vitest'
import { localeDateTime } from './format'

describe('localeDateTime', () => {
  it('uses a dash for empty and zero dates', () => {
    expect(localeDateTime('', 'en')).toBe('—')
    expect(localeDateTime('0001-01-01T00:00:00Z', 'ru')).toBe('—')
  })
  it('formats dates for English and Russian', () => {
    expect(localeDateTime('2026-11-16T12:34:56Z', 'en', { timeZone: 'UTC', dateStyle: 'medium' })).toContain('Nov')
    expect(localeDateTime('2026-11-16T12:34:56Z', 'ru', { timeZone: 'UTC', dateStyle: 'medium' })).toContain('нояб')
  })
})
