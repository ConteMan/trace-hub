<template>
  <div class="view overview">
    <h1 class="view-title">{{ t('overview.title') }}</h1>

    <!-- Summary cards -->
    <div class="card-grid">
      <div class="card">
        <div class="card-label">{{ t('overview.todayEvents') }}</div>
        <div class="card-value">{{ summary?.events_today ?? t('common.emptyDash') }}</div>
      </div>
      <div class="card">
        <div class="card-label">{{ t('overview.events7d') }}</div>
        <div class="card-value">{{ summary?.events_7d ?? t('common.emptyDash') }}</div>
      </div>
      <template v-if="summary?.top_event_types">
        <div v-for="et in summary.top_event_types.slice(0, 3)" :key="et.event_type" class="card">
          <div class="card-label">{{ eventTypeLabel(et.event_type) }}</div>
          <div class="card-value">{{ et.count }}</div>
        </div>
      </template>
    </div>

    <div v-if="loading" class="loading">{{ t('common.loading') }}</div>
    <div v-if="error" class="error">{{ error }}</div>

    <section v-if="!loading && (summary?.events_7d ?? 0) === 0" class="empty-panel">
      <h2>{{ t('onboarding.title') }}</h2>
      <p>{{ t('onboarding.body') }}</p>
      <RouterLink class="btn-primary link-button" to="/sources">{{ t('onboarding.goSources') }}</RouterLink>
    </section>

    <!-- Top domains -->
    <div v-if="domains.length" class="section">
      <h2 class="section-title">{{ t('overview.topDomains') }}</h2>
      <ul class="domain-list">
        <li v-for="d in domains.slice(0, 10)" :key="d.domain" class="domain-item">
          <span class="domain-name">{{ d.domain }}</span>
          <span class="domain-count">{{ d.count }}</span>
        </li>
      </ul>
    </div>

    <!-- Recent events by type -->
    <RecentList :title="t('overview.recentStar')" event-type="star" />
    <RecentList :title="t('overview.recentVisit')" event-type="visit" />
    <RecentList :title="t('overview.recentDownload')" event-type="download" />
    <RecentList :title="t('overview.recentGitCommit')" event-type="git_commit" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useDashboardStore } from '@/stores/dashboard'
import RecentList from '@/components/dashboard/RecentList.vue'

const store = useDashboardStore()
const { t } = useI18n()
const summary = computed(() => store.summary)
const domains = computed(() => store.domains)
const loading = computed(() => store.loading)
const error = computed(() => store.error)

onMounted(() => {
  store.fetchSummary()
  store.fetchDomains()
})

function eventTypeLabel(eventType: string): string {
  return eventType ? t(`eventTypes.${eventType}`) : eventType
}
</script>
