import { defineStore } from 'pinia'
import { ref } from 'vue'
import i18n, { listSupportedLocales, setLocale as applyLocale } from '@/i18n'

export const useAppStore = defineStore('app', () => {
  const backendOnline = ref(false)
  const locale = ref(i18n.global.locale.value)
  const supportedLocales = listSupportedLocales()

  async function checkHealth() {
    try {
      const res = await fetch('/health')
      backendOnline.value = res.ok
    } catch {
      backendOnline.value = false
    }
  }

  function setLocale(nextLocale: string) {
    applyLocale(nextLocale)
    locale.value = i18n.global.locale.value
  }

  return { backendOnline, locale, supportedLocales, checkHealth, setLocale }
})
