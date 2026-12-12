<template>
  <div class="view timeline">
    <div class="timeline-toolbar">
      <div class="timeline-toolbar-head">
        <h1 class="view-title timeline-toolbar-title">{{ t('timeline.title') }}</h1>
        <span class="timeline-count">
          {{ loading && events.length > 0 ? t('timeline.refreshing') : t('timeline.loadedSummary', { shown: events.length, total }) }}
        </span>
      </div>

      <div class="timeline-filter-grid">
        <BaseSelect
          v-model="sourceTypeModel"
          :options="sourceTypeOptions"
          :aria-label="t('timeline.allSources')"
          @change="onSourceTypeChange"
        />
        <BaseSelect
          v-model="eventTypeModel"
          :options="eventTypeSelectOptions"
          :aria-label="t('timeline.allTypes')"
          @change="onEventTypeChange"
        />
        <input
          v-model="filter.q"
          type="search"
          class="filter-input timeline-search"
          :placeholder="t('timeline.searchPlaceholder')"
          @input="debouncedSearch"
        />
        <BaseSelect
          v-model="timeRange"
          :options="timeRangeOptions"
          :aria-label="t('timeline.timeRange')"
          @change="onTimeRangeChange"
        />
        <input
          v-if="timeRange === 'custom'"
          v-model="customDate"
          type="date"
          class="filter-input timeline-date-input"
          :aria-label="t('timeline.customDate')"
          @change="onTimeRangeChange"
        />
        <BaseSelect
          v-model="sortByModel"
          :options="sortByOptions"
          :aria-label="t('timeline.sortBy')"
          @change="onSortChange"
        />
        <BaseSelect
          v-model="sortDirModel"
          :options="sortDirOptions"
          :aria-label="t('timeline.sortDirection')"
          @change="onSortChange"
        />
      </div>

      <section class="timeline-heatmap-panel" :aria-label="t('timeline.heatmapTitle')">
        <div class="heatmap-header">
          <div>
            <h2>{{ t('timeline.heatmapTitle') }}</h2>
            <p>{{ t('timeline.heatmapSummary', { total: calendarTotal }) }}</p>
          </div>
          <span v-if="calendarLoading" class="heatmap-status">{{ t('common.loading') }}</span>
          <span v-else-if="calendarError" class="heatmap-status error-text">{{ calendarError }}</span>
          <span v-else class="heatmap-status">{{ t('timeline.heatmapRange') }}</span>
        </div>
        <div class="heatmap-body">
          <div class="heatmap-weekdays" aria-hidden="true">
            <span></span>
            <span>{{ t('timeline.weekdayMon') }}</span>
            <span></span>
            <span>{{ t('timeline.weekdayWed') }}</span>
            <span></span>
            <span>{{ t('timeline.weekdayFri') }}</span>
            <span></span>
          </div>
          <div class="heatmap-grid" role="list">
            <button
              v-for="day in heatmapDays"
              :key="day.key"
              :class="['heatmap-cell', `level-${day.level}`, { empty: !day.inRange, selected: day.key === selectedHeatmapDate }]"
              type="button"
              role="listitem"
              :disabled="!day.inRange"
              :title="heatmapCellTitle(day)"
              @click="selectHeatmapDay(day)"
            ></button>
          </div>
        </div>
        <div class="heatmap-legend" aria-hidden="true">
          <span>{{ t('timeline.less') }}</span>
          <span class="heatmap-cell level-0"></span>
          <span class="heatmap-cell level-1"></span>
          <span class="heatmap-cell level-2"></span>
          <span class="heatmap-cell level-3"></span>
          <span class="heatmap-cell level-4"></span>
          <span>{{ t('timeline.more') }}</span>
        </div>
      </section>
    </div>

    <div v-if="loading && events.length === 0" class="loading">{{ t('common.loading') }}</div>
    <div v-else-if="error" class="error">{{ error }}</div>
    <section v-else-if="loaded && events.length === 0" class="empty-panel">
      <h2>{{ t('timeline.emptyTitle') }}</h2>
      <p>{{ t('timeline.emptyBody') }}</p>
      <RouterLink class="btn-primary link-button" to="/sources">{{ t('onboarding.goSources') }}</RouterLink>
    </section>
    <template v-else>
      <div class="timeline-current-day" aria-live="polite">
        {{ currentDayLabel }}
      </div>
      <div :class="['timeline-content', { 'has-detail': selectedDetail }]">
        <section class="timeline-stream">
          <section
            v-for="group in timelineGroups"
            :key="group.key"
            class="timeline-day-group"
            :data-timeline-day="group.key"
          >
            <h2 class="timeline-day-label">{{ group.label }}</h2>
            <section v-for="hourGroup in group.groups" :key="hourGroup.key" class="timeline-hour-group">
              <header class="timeline-hour-header">
                <span>{{ hourGroup.label }}</span>
                <span>{{ t('timeline.groupCount', { count: hourGroup.items.length }) }}</span>
              </header>
              <ol class="timeline-feed">
                <li v-for="ev in hourGroup.items" :key="ev.id" class="timeline-entry">
                  <div class="timeline-rail" aria-hidden="true">
                    <span class="timeline-dot"></span>
                  </div>
                  <article :class="['timeline-card', { selected: selectedDetail?.event.id === ev.id }]">
                    <header class="timeline-card-header">
                      <div class="timeline-meta-row">
                        <span class="tl-source">{{ sourceLabel(ev) }}</span>
                        <span :class="['tl-badge', `badge-${ev.event_type}`]">{{ eventTypeLabel(ev.event_type) }}</span>
                        <time class="tl-time" :datetime="ev.occurred_at" :title="formatFullDateTime(ev.occurred_at)">
                          {{ t('timeline.occurredAtShort') }} {{ formatTime(ev.occurred_at) }}
                        </time>
                      </div>
                      <h3 class="tl-title">
                        <a v-if="ev.url" :href="ev.url" target="_blank" rel="noopener noreferrer">{{ ev.title || ev.object_id }}</a>
                        <span v-else>{{ ev.title || ev.object_id }}</span>
                      </h3>
                    </header>
                    <p v-if="ev.summary" class="tl-summary">{{ ev.summary }}</p>
                    <div class="tl-actions">
                      <button class="btn-link" type="button" @click="showDetail(ev.id)">{{ t('common.detail') }}</button>
                    </div>
                  </article>
                </li>
              </ol>
            </section>
          </section>

          <div ref="loadSentinel" class="load-sentinel" aria-live="polite">
            <span v-if="loadingMore">{{ t('timeline.loadingMore') }}</span>
            <template v-else-if="loadMoreError">
              <span class="load-more-error">{{ loadMoreError }}</span>
              <button class="btn-secondary" type="button" @click="loadMore(true)">
                {{ t('timeline.retryLoad') }}
              </button>
            </template>
            <template v-else-if="hasMore">
              <span>{{ t('timeline.autoLoadHint') }}</span>
              <button class="btn-secondary" type="button" @click="loadMore(true)">
                {{ t('timeline.loadMore') }}
              </button>
            </template>
            <span v-else>{{ t('timeline.noMore') }}</span>
          </div>
        </section>

        <aside v-if="selectedDetail" class="timeline-detail detail-panel">
          <div class="detail-header">
            <h2>{{ selectedDetail.event.title || selectedDetail.event.object_id }}</h2>
            <button class="btn-secondary" @click="selectedDetail = null">{{ t('common.close') }}</button>
          </div>
          <dl class="detail-list">
            <dt>{{ t('common.source') }}</dt>
            <dd>{{ selectedDetail.source?.name ?? sourceLabel(selectedDetail.event) }}</dd>
            <dt>{{ t('common.status') }}</dt>
            <dd>{{ selectedDetail.event.event_type }} / {{ selectedDetail.event.object_type }}</dd>
            <dt>{{ t('timeline.occurredAt') }}</dt>
            <dd>{{ formatFullDateTime(selectedDetail.event.occurred_at) }}</dd>
            <dt>{{ t('timeline.createdAt') }}</dt>
            <dd>{{ formatFullDateTime(selectedDetail.event.created_at) }}</dd>
            <dt>Raw</dt>
            <dd>{{ selectedDetail.raw_record?.id ?? t('common.emptyDash') }}</dd>
          </dl>
          <pre v-if="selectedDetail.raw_record" class="raw-json">{{ formatJSON(selectedDetail.raw_record.payload_json) }}</pre>
        </aside>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { eventsApi } from '@/api/events'
import { sourcesApi } from '@/api/sources'
import BaseSelect from '@/components/ui/BaseSelect.vue'
import type { Event, EventCalendarDay, EventDetail, EventFilter, Source, SourceDescriptor } from '@/types/api'
import { formatDateTime } from '@/utils/datetime'

type TimeRange = 'all' | 'today' | '7d' | '30d' | 'custom'

interface HeatmapDay {
  key: string
  count: number
  level: number
  inRange: boolean
}

const events = ref<Event[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(false)
const loadingMore = ref(false)
const loaded = ref(false)
const error = ref<string | null>(null)
const loadMoreError = ref<string | null>(null)
const filter = ref<EventFilter>({
  source_type: '',
  event_type: '',
  q: '',
  sort_by: 'occurred_at',
  sort_dir: 'desc',
})
const timeRange = ref<TimeRange>('all')
const customDate = ref(dateKeyFromDate(new Date()))
const descriptors = ref<SourceDescriptor[]>([])
const sources = ref<Source[]>([])
const selectedDetail = ref<EventDetail | null>(null)
const calendarDays = ref<EventCalendarDay[]>([])
const calendarLoading = ref(false)
const calendarError = ref<string | null>(null)
const currentDayKey = ref('')
const loadSentinel = ref<HTMLElement | null>(null)
const { t } = useI18n()
let loadObserver: IntersectionObserver | null = null
let scrollHost: HTMLElement | null = null
let scrollFrame = 0
let loadRequestSerial = 0

const sourceTypeOptions = computed(() => [
  { value: '', label: t('timeline.allSources') },
  ...descriptors.value.map((descriptor) => ({ value: descriptor.type, label: descriptor.name })),
])

const eventOptions = computed(() => {
  const seen = new Set<string>()
  const items: Array<{ event_type: string; label: string }> = []
  for (const descriptor of descriptors.value) {
    for (const event of descriptor.events ?? []) {
      if (seen.has(event.event_type)) continue
      seen.add(event.event_type)
      items.push({ event_type: event.event_type, label: event.label || t(`eventTypes.${event.event_type}`) })
    }
  }
  return items
})

const availableEventOptions = computed(() => {
  if (!filter.value.source_type) return eventOptions.value
  const descriptor = descriptors.value.find((item) => item.type === filter.value.source_type)
  return (descriptor?.events ?? []).map((event) => ({
    event_type: event.event_type,
    label: event.label || t(`eventTypes.${event.event_type}`),
  }))
})

const eventTypeSelectOptions = computed(() => [
  { value: '', label: t('timeline.allTypes') },
  ...availableEventOptions.value.map((item) => ({ value: item.event_type, label: item.label })),
])

const timeRangeOptions = computed(() => [
  { value: 'all', label: t('timeline.rangeAll') },
  { value: 'today', label: t('timeline.rangeToday') },
  { value: '7d', label: t('timeline.range7d') },
  { value: '30d', label: t('timeline.range30d') },
  { value: 'custom', label: t('timeline.rangeCustom') },
])

const sortByOptions = computed(() => [
  { value: 'occurred_at', label: t('timeline.sortOccurredAt') },
  { value: 'created_at', label: t('timeline.sortCreatedAt') },
])

const sortDirOptions = computed(() => [
  { value: 'desc', label: t('timeline.sortDesc') },
  { value: 'asc', label: t('timeline.sortAsc') },
])

const sourceById = computed(() => new Map(sources.value.map((source) => [source.id, source])))
const hasMore = computed(() => events.value.length < total.value)
const selectedHeatmapDate = computed(() => timeRange.value === 'custom' ? customDate.value : '')
const calendarTotal = computed(() => calendarDays.value.reduce((sum, day) => sum + day.count, 0))
const sourceTypeModel = computed({
  get: () => filter.value.source_type ?? '',
  set: (value: string) => { filter.value.source_type = value },
})
const eventTypeModel = computed({
  get: () => filter.value.event_type ?? '',
  set: (value: string) => { filter.value.event_type = value },
})
const sortByModel = computed({
  get: () => filter.value.sort_by ?? 'occurred_at',
  set: (value: string) => { filter.value.sort_by = value === 'created_at' ? 'created_at' : 'occurred_at' },
})
const sortDirModel = computed({
  get: () => filter.value.sort_dir ?? 'desc',
  set: (value: string) => { filter.value.sort_dir = value === 'asc' ? 'asc' : 'desc' },
})
const currentDayLabel = computed(() => {
  if (currentDayKey.value) return dateGroupLabel(currentDayKey.value)
  return timelineGroups.value[0]?.label ?? t('timeline.today')
})

const timelineGroups = computed(() => {
  const groups: Array<{
    key: string
    label: string
    groups: Array<{ key: string; label: string; items: Event[] }>
  }> = []
  const dayIndexes = new Map<string, number>()

  for (const event of events.value) {
    const dayKey = localDateKey(event.occurred_at)
    let dayIndex = dayIndexes.get(dayKey)
    if (dayIndex === undefined) {
      dayIndex = groups.length
      dayIndexes.set(dayKey, dayIndex)
      groups.push({ key: dayKey, label: dateGroupLabel(dayKey), groups: [] })
    }

    const day = groups[dayIndex]
    const hourKey = `${dayKey}|${sourceLabel(event)}|${event.event_type}|${localHour(event.occurred_at)}`
    let hourGroup = day.groups.find((item) => item.key === hourKey)
    if (!hourGroup) {
      hourGroup = {
        key: hourKey,
        label: `${sourceLabel(event)} · ${eventTypeLabel(event.event_type)} · ${hourRangeLabel(event.occurred_at)}`,
        items: [],
      }
      day.groups.push(hourGroup)
    }
    hourGroup.items.push(event)
  }

  return groups
})

const heatmapDays = computed<HeatmapDay[]>(() => {
  const countByDate = new Map(calendarDays.value.map((day) => [day.date, day.count]))
  const end = startOfLocalDay(new Date())
  const start = new Date(end)
  start.setDate(end.getDate() - 364)
  const gridStart = new Date(start)
  gridStart.setDate(start.getDate() - start.getDay())

  const days: HeatmapDay[] = []
  for (const day = new Date(gridStart); day <= end; day.setDate(day.getDate() + 1)) {
    const key = dateKeyFromDate(day)
    const inRange = day >= start
    const count = inRange ? countByDate.get(key) ?? 0 : 0
    days.push({ key, count, level: heatmapLevel(count), inRange })
  }
  return days
})

let debounceTimer: ReturnType<typeof setTimeout> | undefined

function debouncedSearch() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => search(true), 300)
}

async function onSourceTypeChange() {
  resetInvalidEventType()
  await search(true)
}

async function onEventTypeChange() {
  await search(true)
}

async function onTimeRangeChange() {
  if (timeRange.value === 'custom' && !customDate.value) {
    customDate.value = dateKeyFromDate(new Date())
  }
  await search(false)
}

async function onSortChange() {
  await search(false)
}

async function search(reloadCalendar: boolean) {
  page.value = 1
  selectedDetail.value = null
  applyDateRangeToFilter()
  await fetchEvents(false)
  if (reloadCalendar) {
    await loadCalendar()
  }
  scrollTimelineTop()
}

function resetInvalidEventType() {
  const eventType = filter.value.event_type
  if (!eventType) return
  if (!availableEventOptions.value.some((item) => item.event_type === eventType)) {
    filter.value.event_type = ''
  }
}

async function loadMore(force = false) {
  if (loading.value || loadingMore.value || !hasMore.value) return
  if (loadMoreError.value && !force) return
  page.value += 1
  await fetchEvents(true)
}

async function fetchEvents(append: boolean) {
  const serial = ++loadRequestSerial
  if (append) {
    loadingMore.value = true
    loadMoreError.value = null
  } else {
    loading.value = true
    loadingMore.value = false
    events.value = []
    loadMoreError.value = null
  }
  error.value = null
  try {
    const res = await eventsApi.list({
      ...filter.value,
      page: page.value,
      page_size: pageSize,
    })
    if (serial !== loadRequestSerial) return
    events.value = append ? [...events.value, ...res.items] : res.items
    total.value = res.total
    loaded.value = true
    await nextTick()
    updateCurrentDay()
  } catch (e: any) {
    if (serial !== loadRequestSerial) return
    if (append) {
      page.value = Math.max(1, page.value - 1)
      loadMoreError.value = e.message
    } else {
      error.value = e.message
      loaded.value = true
    }
  } finally {
    if (serial === loadRequestSerial) {
      loading.value = false
      loadingMore.value = false
    }
  }
}

async function loadCalendar() {
  calendarLoading.value = true
  calendarError.value = null
  const end = endOfLocalDay(new Date())
  const start = startOfLocalDay(new Date())
  start.setDate(start.getDate() - 364)
  try {
    calendarDays.value = await eventsApi.calendar({
      source_type: filter.value.source_type,
      event_type: filter.value.event_type,
      q: filter.value.q,
      from: start.toISOString(),
      to: end.toISOString(),
    })
  } catch (e: any) {
    calendarError.value = e.message
  } finally {
    calendarLoading.value = false
  }
}

function applyDateRangeToFilter() {
  let start: Date | undefined
  let end: Date | undefined
  const now = new Date()

  if (timeRange.value === 'today') {
    start = startOfLocalDay(now)
    end = endOfLocalDay(now)
  } else if (timeRange.value === '7d') {
    start = startOfLocalDay(now)
    start.setDate(start.getDate() - 6)
    end = endOfLocalDay(now)
  } else if (timeRange.value === '30d') {
    start = startOfLocalDay(now)
    start.setDate(start.getDate() - 29)
    end = endOfLocalDay(now)
  } else if (timeRange.value === 'custom') {
    const date = dateFromKey(customDate.value || dateKeyFromDate(now))
    start = startOfLocalDay(date)
    end = endOfLocalDay(date)
  }

  filter.value.from = start?.toISOString()
  filter.value.to = end?.toISOString()
}

function selectHeatmapDay(day: HeatmapDay) {
  if (!day.inRange) return
  timeRange.value = 'custom'
  customDate.value = day.key
  void search(false)
}

function heatmapCellTitle(day: HeatmapDay): string {
  if (!day.inRange) return ''
  return t('timeline.heatmapDayTitle', { date: day.key, count: day.count })
}

function heatmapLevel(count: number): number {
  if (count <= 0) return 0
  if (count < 3) return 1
  if (count < 10) return 2
  if (count < 25) return 3
  return 4
}

function localDateKey(iso: string): string {
  return dateKeyFromDate(new Date(iso))
}

function dateKeyFromDate(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function dateFromKey(key: string): Date {
  const [year, month, day] = key.split('-').map(Number)
  return new Date(year, month - 1, day)
}

function startOfLocalDay(date: Date): Date {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate(), 0, 0, 0, 0)
}

function endOfLocalDay(date: Date): Date {
  return new Date(date.getFullYear(), date.getMonth(), date.getDate(), 23, 59, 59, 999)
}

function dateGroupLabel(key: string): string {
  const today = new Date()
  const yesterday = new Date()
  yesterday.setDate(today.getDate() - 1)
  if (key === dateKeyFromDate(today)) return t('timeline.today')
  if (key === dateKeyFromDate(yesterday)) return t('timeline.yesterday')
  return formatDateTime(dateFromKey(key).toISOString(), {
    year: 'numeric', month: 'short', day: 'numeric', weekday: 'short',
  })
}

function localHour(iso: string): string {
  return String(new Date(iso).getHours()).padStart(2, '0')
}

function hourRangeLabel(iso: string): string {
  const hour = localHour(iso)
  return `${hour}:00-${hour}:59`
}

function formatTime(iso: string): string {
  return formatDateTime(iso, {
    hour: '2-digit', minute: '2-digit',
  })
}

function formatFullDateTime(iso: string): string {
  return formatDateTime(iso, {
    year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit',
  })
}

async function showDetail(id: number) {
  try {
    selectedDetail.value = await eventsApi.detail(id)
  } catch (e: any) {
    error.value = e.message
  }
}

function sourceLabel(event: Event): string {
  return sourceById.value.get(event.source_id)?.name ?? `${t('common.source')} #${event.source_id}`
}

function eventTypeLabel(eventType: string): string {
  return eventOptions.value.find((item) => item.event_type === eventType)?.label ?? t(`eventTypes.${eventType}`)
}

function scrollTimelineTop() {
  const scroller = document.querySelector('.main-content')
  if (scroller instanceof HTMLElement) {
    scroller.scrollTo({ top: 0 })
  }
}

function setupLoadObserver(target: HTMLElement | null) {
  disconnectLoadObserver()
  if (!target || typeof IntersectionObserver === 'undefined') return

  const root = target.closest('.main-content')
  loadObserver = new IntersectionObserver((entries) => {
    if (entries.some((entry) => entry.isIntersecting)) {
      void loadMore()
    }
  }, {
    root,
    rootMargin: '420px 0px',
    threshold: 0.01,
  })
  loadObserver.observe(target)
}

function disconnectLoadObserver() {
  loadObserver?.disconnect()
  loadObserver = null
}

function attachScrollTracker() {
  scrollHost = document.querySelector('.main-content')
  scrollHost?.addEventListener('scroll', requestCurrentDayUpdate, { passive: true })
  window.addEventListener('resize', requestCurrentDayUpdate)
}

function detachScrollTracker() {
  scrollHost?.removeEventListener('scroll', requestCurrentDayUpdate)
  window.removeEventListener('resize', requestCurrentDayUpdate)
  scrollHost = null
  if (scrollFrame) cancelAnimationFrame(scrollFrame)
  scrollFrame = 0
}

function requestCurrentDayUpdate() {
  if (scrollFrame) return
  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = 0
    updateCurrentDay()
  })
}

function updateCurrentDay() {
  const markers = Array.from(document.querySelectorAll<HTMLElement>('[data-timeline-day]'))
  if (!markers.length) {
    currentDayKey.value = ''
    return
  }
  const rootTop = scrollHost?.getBoundingClientRect().top ?? 0
  const targetY = rootTop + 150
  let active = markers[0]
  for (const marker of markers) {
    if (marker.getBoundingClientRect().top <= targetY) {
      active = marker
    }
  }
  currentDayKey.value = active.dataset.timelineDay || ''
}

function formatJSON(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

onMounted(async () => {
  attachScrollTracker()
  loading.value = true
  try {
    const [descriptorItems, sourceItems] = await Promise.all([
      sourcesApi.listDescriptors(),
      sourcesApi.list(),
    ])
    descriptors.value = descriptorItems
    sources.value = sourceItems
    applyDateRangeToFilter()
    await Promise.all([fetchEvents(false), loadCalendar()])
  } catch (e: any) {
    error.value = e.message
  } finally {
    loading.value = false
  }
})

watch(loadSentinel, (target) => {
  setupLoadObserver(target)
}, { flush: 'post' })

watch(timelineGroups, () => {
  void nextTick(updateCurrentDay)
}, { flush: 'post' })

onUnmounted(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
  disconnectLoadObserver()
  detachScrollTracker()
})
</script>
