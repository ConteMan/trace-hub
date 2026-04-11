import { createI18n } from 'vue-i18n'
import { messages } from './messages'

export const defaultLocale = 'zh-CN'
const supportedLocales = ['zh-CN', 'en'] as const

function normalizeLocale(input?: string | null): 'zh-CN' | 'en' {
  const value = (input ?? '').toLowerCase()
  if (value.startsWith('zh')) return 'zh-CN'
  return 'en'
}

const savedLocale = typeof window !== 'undefined' ? window.localStorage.getItem('trace-hub-locale') : null
const browserLocale = typeof navigator !== 'undefined' ? navigator.language : defaultLocale
const locale = normalizeLocale(savedLocale ?? browserLocale)

const i18n = createI18n({
  legacy: false,
  locale,
  fallbackLocale: defaultLocale,
  messages,
})

export function setLocale(nextLocale: string) {
  const normalized = normalizeLocale(nextLocale)
  i18n.global.locale.value = normalized
  if (typeof window !== 'undefined') {
    window.localStorage.setItem('trace-hub-locale', normalized)
  }
}

export function listSupportedLocales() {
  return [...supportedLocales]
}

export default i18n
