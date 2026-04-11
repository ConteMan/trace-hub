<template>
  <div class="view overview">
    <h1 class="view-title">概览</h1>

    <!-- Summary cards -->
    <div class="card-grid">
      <div class="card">
        <div class="card-label">今日事件</div>
        <div class="card-value">{{ summary?.events_today ?? '—' }}</div>
      </div>
      <div class="card">
        <div class="card-label">近 7 天</div>
        <div class="card-value">{{ summary?.events_7d ?? '—' }}</div>
      </div>
      <template v-if="summary?.top_event_types">
        <div v-for="et in summary.top_event_types.slice(0, 3)" :key="et.event_type" class="card">
          <div class="card-label">{{ eventTypeLabel(et.event_type) }}</div>
          <div class="card-value">{{ et.count }}</div>
        </div>
      </template>
    </div>

    <div v-if="loading" class="loading">加载中…</div>
    <div v-if="error" class="error">{{ error }}</div>

    <!-- Top domains -->
    <div v-if="domains.length" class="section">
      <h2 class="section-title">热门域名</h2>
      <ul class="domain-list">
        <li v-for="d in domains.slice(0, 10)" :key="d.domain" class="domain-item">
          <span class="domain-name">{{ d.domain }}</span>
          <span class="domain-count">{{ d.count }}</span>
        </li>
      </ul>
    </div>

    <!-- Recent events by type -->
    <RecentList title="最近 Star" event-type="star" />
    <RecentList title="最近访问网页" event-type="visit" />
    <RecentList title="最近下载" event-type="download" />
    <RecentList title="最近 Git 提交" event-type="git_commit" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, computed } from 'vue'
import { useDashboardStore } from '@/stores/dashboard'
import RecentList from '@/components/dashboard/RecentList.vue'

const store = useDashboardStore()
const summary = computed(() => store.summary)
const domains = computed(() => store.domains)
const loading = computed(() => store.loading)
const error = computed(() => store.error)

onMounted(() => {
  store.fetchSummary()
  store.fetchDomains()
})

function eventTypeLabel(t: string): string {
  const map: Record<string, string> = {
    star: 'Stars', visit: '访问', download: '下载', git_commit: 'Commits',
  }
  return map[t] ?? t
}
</script>
