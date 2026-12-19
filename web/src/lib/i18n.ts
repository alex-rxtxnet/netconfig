import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import en from '../locales/en.json'
import ru from '../locales/ru.json'
import de from '../locales/de.json'
import es from '../locales/es.json'
import zhCN from '../locales/zh-CN.json'

export const supportedLanguages = ['en', 'ru', 'de', 'es', 'zh-CN'] as const

type SupportedLanguage = typeof supportedLanguages[number]

export async function initI18n(language: string): Promise<string> {
  const selected = supportedLanguages.includes(language as SupportedLanguage) ? language : 'en'
  if (!i18n.isInitialized) {
    await i18n.use(initReactI18next).init({ resources: { en: { translation: en }, ru: { translation: ru }, de: { translation: de }, es: { translation: es }, 'zh-CN': { translation: zhCN } }, lng: selected, fallbackLng: 'en', interpolation: { escapeValue: false } })
  } else {
    await i18n.changeLanguage(selected)
  }
  document.documentElement.lang = i18n.resolvedLanguage || 'en'
  return i18n.language
}

export async function loadUILanguage(signal?: AbortSignal): Promise<string> {
  try {
    const response = await fetch('/api/v1/ui-config', { cache: 'no-store', signal })
    if (!response.ok) throw new Error('cannot load UI config')
    const config = await response.json() as { language?: string }
    return initI18n(config.language || 'en')
  } catch {
    return initI18n('en')
  }
}

export default i18n
