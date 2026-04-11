<template>
  <div class="app-shell">
    <nav class="sidebar">
      <div class="sidebar-brand">
        <span class="brand-icon">◈</span>
        <span class="brand-name">Trace Hub</span>
      </div>
      <ul class="nav-links">
        <li v-for="link in navLinks" :key="link.to">
          <RouterLink :to="link.to" :class="['nav-link', { active: route.path === link.to }]">
            <span class="nav-icon">{{ link.icon }}</span>
            <span>{{ link.label }}</span>
          </RouterLink>
        </li>
      </ul>
      <div class="sidebar-footer">
        <label class="locale-switch">
          <span class="status-text">{{ t('nav.language') }}</span>
          <select :value="appStore.locale" class="locale-select" @change="onLocaleChange">
            <option v-for="item in appStore.supportedLocales" :key="item" :value="item">
              {{ item === 'zh-CN' ? t('common.chinese') : t('common.english') }}
            </option>
          </select>
        </label>
        <span :class="['status-dot', appStore.backendOnline ? 'online' : 'offline']"></span>
        <span class="status-text">{{ appStore.backendOnline ? t('nav.backendOnline') : t('nav.backendOffline') }}</span>
      </div>
    </nav>
    <main class="main-content">
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useI18n } from 'vue-i18n'

const route = useRoute()
const appStore = useAppStore()
const { t } = useI18n()

const navLinks = computed(() => [
  { to: '/', label: t('nav.overview'), icon: '◎' },
  { to: '/timeline', label: t('nav.timeline'), icon: '◷' },
  { to: '/sources', label: t('nav.sources'), icon: '◈' },
  { to: '/debug', label: t('nav.debug'), icon: '◉' },
])

onMounted(() => {
  appStore.checkHealth()
  setInterval(() => appStore.checkHealth(), 30_000)
})

function onLocaleChange(event: Event) {
  const target = event.target as HTMLSelectElement
  appStore.setLocale(target.value)
}
</script>
