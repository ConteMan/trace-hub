<template>
  <div class="recent-section">
    <h2 class="section-title">{{ title }}</h2>
    <div v-if="loading" class="loading-sm">{{ t('common.loading') }}</div>
    <ul v-else-if="events.length" class="event-list">
      <li v-for="ev in events" :key="ev.id" class="event-item">
        <span class="event-time">{{ formatDate(ev.occurred_at) }}</span>
        <span class="event-title">
          <a v-if="ev.url" :href="ev.url" target="_blank" rel="noopener noreferrer">{{ ev.title || ev.object_id }}</a>
          <span v-else>{{ ev.title || ev.object_id }}</span>
        </span>
        <span v-if="ev.summary" class="event-summary">{{ ev.summary }}</span>
      </li>
    </ul>
    <p v-else class="empty-hint">{{ t('recent.empty') }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { eventsApi } from '@/api/events'
import type { Event } from '@/types/api'
import { formatDateTime } from '@/utils/datetime'

const props = defineProps<{ title: string; eventType: string }>()
const { t } = useI18n()

const events = ref<Event[]>([])
const loading = ref(false)

onMounted(async () => {
  loading.value = true
  try {
    const res = await eventsApi.list({ event_type: props.eventType, page_size: 5 })
    events.value = res.items
  } finally {
    loading.value = false
  }
})

function formatDate(iso: string): string {
  return formatDateTime(iso, {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
  })
}
</script>
