import { afterEach, describe, expect, it, vi } from 'vitest'
import i18n from 'i18next'
import { initI18n, loadUILanguage, supportedLanguages } from './i18n'
import en from '../locales/en.json'
import ru from '../locales/ru.json'
import de from '../locales/de.json'
import es from '../locales/es.json'
import zhCN from '../locales/zh-CN.json'

function leaves(value: Record<string, unknown>, prefix = ''): string[] {
  return Object.entries(value).flatMap(([key, child]) => {
    const current = prefix ? `${prefix}.${key}` : key
    return typeof child === 'string' ? [current] : leaves(child as Record<string, unknown>, current)
  })
}

describe('i18n', () => {
  afterEach(() => vi.unstubAllGlobals())
  it('supports all five languages and falls back to English for unsupported input', async () => {
    expect(supportedLanguages).toEqual(['en', 'ru', 'de', 'es', 'zh-CN'])
    for (const language of supportedLanguages) {
      await initI18n(language)
      expect(document.documentElement.lang).toBe(language)
      expect(i18n.t('auth.signIn')).not.toBe('')
      expect(i18n.t('navigation.devices')).not.toBe('')
      expect(i18n.t('unlock.submit')).not.toBe('')
      expect(i18n.t('runStatus.failed')).not.toBe('')
      expect(i18n.t('navigation.settings')).not.toBe('')
      expect(i18n.t('common.deleteFailed')).toContain('{{details}}')
    }
    await initI18n('unsupported')
    expect(i18n.language).toBe('en')
  })
  it('has matching non-empty dictionaries', () => {
    for (const dictionary of [ru, de, es, zhCN]) expect(leaves(dictionary).sort()).toEqual(leaves(en).sort())
    for (const dictionary of [en, ru, de, es, zhCN]) for (const key of leaves(dictionary)) {
      expect(key.split('.').reduce<unknown>((value, part) => (value as Record<string, unknown>)[part], dictionary)).not.toBe('')
    }
  })
  it('loads the configured public language', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(JSON.stringify({ language: 'ru' }), { status: 200 })))
    await expect(loadUILanguage()).resolves.toBe('ru')
  })
  it('falls back to English on HTTP failure', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 500 })))
    await expect(loadUILanguage()).resolves.toBe('en')
  })
})
