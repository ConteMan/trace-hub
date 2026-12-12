<template>
  <div class="app-shell">
    <nav :class="['sidebar', { collapsed: appStore.sidebarCollapsed }]">
      <div class="sidebar-brand">
        <img class="brand-logo" src="/favicon.svg" alt="" />
        <span class="brand-name">Trace Hub</span>
      </div>
      <ul class="nav-links">
        <li v-for="link in navLinks" :key="link.to">
          <RouterLink
            :to="link.to"
            :class="['nav-link', { active: route.path === link.to }]"
            :title="link.label"
            :aria-label="link.label"
          >
            <span class="nav-short" aria-hidden="true">{{ link.short }}</span>
            <span class="nav-label">{{ link.label }}</span>
          </RouterLink>
        </li>
      </ul>
      <div class="sidebar-footer">
        <div class="sidebar-footer-actions">
          <button
            class="icon-button sidebar-collapse-button"
            type="button"
            :aria-label="appStore.sidebarCollapsed ? t('nav.expandSidebar') : t('nav.collapseSidebar')"
            :title="appStore.sidebarCollapsed ? t('nav.expandSidebar') : t('nav.collapseSidebar')"
            @click="appStore.toggleSidebarCollapsed"
          >
            {{ appStore.sidebarCollapsed ? '>' : '<' }}
          </button>
          <button
            class="icon-button"
            type="button"
            :aria-label="themeButtonLabel"
            :title="themeButtonLabel"
            @click="appStore.cycleThemeMode"
          >
            {{ themeIcon }}
          </button>
        </div>
        <div class="sidebar-settings-panel">
          <div class="sidebar-setting-row">
            <span class="sidebar-control-text">{{ t('nav.theme') }}</span>
            <BaseSelect
              :model-value="appStore.themeMode"
              :options="themeOptions"
              :aria-label="t('nav.theme')"
              @update:model-value="setThemeMode"
            />
          </div>
          <div class="sidebar-setting-row">
            <span class="sidebar-control-text">{{ t('nav.language') }}</span>
            <BaseSelect
              :model-value="appStore.locale"
              :options="localeOptions"
              :aria-label="t('nav.language')"
              @update:model-value="appStore.setLocale"
            />
          </div>
          <div
            class="backend-status"
            :title="appStore.backendOnline ? t('nav.backendOnline') : t('nav.backendOffline')"
            :aria-label="appStore.backendOnline ? t('nav.backendOnline') : t('nav.backendOffline')"
          >
            <span :class="['status-dot', appStore.backendOnline ? 'online' : 'offline']"></span>
            <span class="status-text">{{ appStore.backendOnline ? t('nav.backendOnline') : t('nav.backendOffline') }}</span>
          </div>
        </div>
      </div>
    </nav>
    <main class="main-content">
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import type { ThemeMode } from '@/stores/app'
import { useI18n } from 'vue-i18n'
import BaseSelect from '@/components/ui/BaseSelect.vue'

const route = useRoute()
const appStore = useAppStore()
const { t } = useI18n()
let healthTimer: ReturnType<typeof setInterval> | null = null

const navLinks = computed(() => [
  { to: '/', label: t('nav.overview'), short: t('navShort.overview') },
  { to: '/timeline', label: t('nav.timeline'), short: t('navShort.timeline') },
  { to: '/sources', label: t('nav.sources'), short: t('navShort.sources') },
  { to: '/diagnostics', label: t('nav.diagnostics'), short: t('navShort.diagnostics') },
  { to: '/settings', label: t('nav.settings'), short: t('navShort.settings') },
])

const themeOptions = computed(() => appStore.themeModes.map((mode) => ({
  value: mode,
  label: t(`themes.${mode}`),
})))

const themeIcon = computed(() => {
  if (appStore.themeMode === 'system') return 'Sy'
  return appStore.themeMode === 'dark' ? 'Da' : 'Li'
})

const localeOptions = computed(() => appStore.supportedLocales.map((locale) => ({
  value: locale,
  label: locale === 'zh-CN' ? t('common.chinese') : t('common.english'),
})))

const themeButtonLabel = computed(() => t('nav.themeToggle', {
  mode: t(`themes.${appStore.themeMode}`),
}))

onMounted(() => {
  appStore.checkHealth()
  healthTimer = setInterval(() => appStore.checkHealth(), 30_000)
})

onUnmounted(() => {
  if (healthTimer) clearInterval(healthTimer)
})

function setThemeMode(value: string) {
  appStore.setThemeMode(value as ThemeMode)
}
</script>
