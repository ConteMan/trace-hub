import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import i18n, { listSupportedLocales, setLocale as applyLocale } from '@/i18n'

export type ThemeMode = 'system' | 'light' | 'dark'

const themeStorageKey = 'trace-hub-theme-mode'
const sidebarStorageKey = 'trace-hub-sidebar-collapsed'
const themeModes: ThemeMode[] = ['system', 'light', 'dark']

function readThemeMode(): ThemeMode {
  if (typeof window === 'undefined') return 'system'
  const saved = window.localStorage.getItem(themeStorageKey)
  return themeModes.includes(saved as ThemeMode) ? (saved as ThemeMode) : 'system'
}

function readSidebarCollapsed(): boolean {
  if (typeof window === 'undefined') return false
  return window.localStorage.getItem(sidebarStorageKey) === 'true'
}

function readSystemPrefersDark(): boolean {
  return typeof window !== 'undefined' && window.matchMedia('(prefers-color-scheme: dark)').matches
}

export const useAppStore = defineStore('app', () => {
  const backendOnline = ref(false)
  const locale = ref(i18n.global.locale.value)
  const supportedLocales = listSupportedLocales()
  const themeMode = ref<ThemeMode>(readThemeMode())
  const sidebarCollapsed = ref(readSidebarCollapsed())
  const systemPrefersDark = ref(readSystemPrefersDark())

  const effectiveTheme = computed<'light' | 'dark'>(() => {
    if (themeMode.value === 'system') return systemPrefersDark.value ? 'dark' : 'light'
    return themeMode.value
  })

  if (typeof window !== 'undefined') {
    const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
    mediaQuery.addEventListener('change', (event) => {
      systemPrefersDark.value = event.matches
    })
  }

  watch(themeMode, (mode) => {
    if (typeof window !== 'undefined') {
      window.localStorage.setItem(themeStorageKey, mode)
    }
  }, { immediate: true })

  watch(sidebarCollapsed, (collapsed) => {
    if (typeof window !== 'undefined') {
      window.localStorage.setItem(sidebarStorageKey, String(collapsed))
    }
  }, { immediate: true })

  watch(effectiveTheme, (theme) => {
    if (typeof document !== 'undefined') {
      document.documentElement.dataset.theme = theme
      document.documentElement.style.colorScheme = theme
    }
  }, { immediate: true })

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

  function setThemeMode(nextMode: ThemeMode) {
    if (themeModes.includes(nextMode)) {
      themeMode.value = nextMode
    }
  }

  function cycleThemeMode() {
    const index = themeModes.indexOf(themeMode.value)
    themeMode.value = themeModes[(index + 1) % themeModes.length]
  }

  function toggleSidebarCollapsed() {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  return {
    backendOnline,
    locale,
    supportedLocales,
    themeMode,
    themeModes,
    effectiveTheme,
    sidebarCollapsed,
    checkHealth,
    setLocale,
    setThemeMode,
    cycleThemeMode,
    toggleSidebarCollapsed,
  }
})
