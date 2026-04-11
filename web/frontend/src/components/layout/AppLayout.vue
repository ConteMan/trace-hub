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
        <span :class="['status-dot', appStore.backendOnline ? 'online' : 'offline']"></span>
        <span class="status-text">{{ appStore.backendOnline ? '后端在线' : '后端离线' }}</span>
      </div>
    </nav>
    <main class="main-content">
      <RouterView />
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const appStore = useAppStore()

const navLinks = [
  { to: '/', label: '概览', icon: '◎' },
  { to: '/timeline', label: '时间线', icon: '◷' },
  { to: '/sources', label: '数据源', icon: '◈' },
  { to: '/debug', label: '调试', icon: '◉' },
]

onMounted(() => {
  appStore.checkHealth()
  setInterval(() => appStore.checkHealth(), 30_000)
})
</script>
