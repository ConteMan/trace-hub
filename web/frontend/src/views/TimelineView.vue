<template>
  <div class="view timeline">
    <h1 class="view-title">{{ t('timeline.title') }}</h1>

    <!-- Filters -->
    <div class="filter-bar">
      <select v-model="filter.source_type" class="filter-select" @change="search">
        <option value="">{{ t('timeline.allSources') }}</option>
        <option value="github_stars">{{ t('sourceTypes.github_stars') }}</option>
        <option value="browser_history">{{ t('sourceTypes.browser_history') }}</option>
        <option value="downloads">{{ t('sourceTypes.downloads') }}</option>
        <option value="git_activity">{{ t('sourceTypes.git_activity') }}</option>
      </select>
      <select v-model="filter.event_type" class="filter-select" @change="search">
        <option value="">{{ t('timeline.allTypes') }}</option>
        <option value="star">{{ t('eventTypes.star') }}</option>
        <option value="visit">{{ t('eventTypes.visit') }}</option>
        <option value="download">{{ t('eventTypes.download') }}</option>
        <option value="git_commit">{{ t('eventTypes.git_commit') }}</option>
      </select>
      <input
        v-model="filter.q"
        type="search"
        class="filter-input"
        :placeholder="t('timeline.searchPlaceholder')"
        @input="debouncedSearch"
      />
    </div>

    <div v-if="loading" class="loading">{{ t('common.loading') }}</div>
    <div v-else-if="error" class="error">{{ error }}</div>
    <template v-else>
      <ul class="timeline-list">
        <li v-for="ev in events" :key="ev.id" class="timeline-item">
          <span class="tl-time">{{ formatDate(ev.occurred_at) }}</span>
          <span :class="['tl-badge', `badge-${ev.event_type}`]">{{ t(`eventTypes.${ev.event_type}`) }}</span>
          <span class="tl-title">
            <a v-if="ev.url" :href="ev.url" target="_blank" rel="noopener noreferrer">{{ ev.title || ev.object_id }}</a>
            <span v-else>{{ ev.title || ev.object_id }}</span>
          </span>
          <span v-if="ev.summary" class="tl-summary">{{ ev.summary }}</span>
        </li>
      </ul>

      <!-- Pagination -->
      <div class="pagination">
        <button :disabled="page <= 1" @click="goPage(page - 1)">{{ t('common.previousPage') }}</button>
        <span>{{ t('common.pageSummary', { page, totalPages, total }) }}</span>
        <button :disabled="page >= totalPages" @click="goPage(page + 1)">{{ t('common.nextPage') }}</button>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { eventsApi } from '@/api/events'
import type { Event, EventFilter } from '@/types/api'
import { formatDateTime } from '@/utils/datetime'

const events = ref<Event[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)
const error = ref<string | null>(null)
const filter = ref<EventFilter>({ source_type: '', event_type: '', q: '' })
const { t } = useI18n()

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))

let debounceTimer: ReturnType<typeof setTimeout>

function debouncedSearch() {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => search(), 300)
}

async function search() {
  page.value = 1
  await fetchEvents()
}

async function goPage(p: number) {
  page.value = p
  await fetchEvents()
}

async function fetchEvents() {
  loading.value = true
  error.value = null
  try {
    const res = await eventsApi.list({
      ...filter.value,
      page: page.value,
      page_size: pageSize,
    })
    events.value = res.items
    total.value = res.total
  } catch (e: any) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

function formatDate(iso: string): string {
  return formatDateTime(iso, {
    year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit',
  })
}

onMounted(fetchEvents)
</script>
