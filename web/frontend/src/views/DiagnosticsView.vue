<template>
  <div class="view diagnostics">
    <h1 class="view-title">{{ t('diagnostics.title') }}</h1>

    <section class="filter-bar diagnostics-filter">
      <BaseSelect
        :model-value="String(filters.source_id)"
        :options="sourceFilterOptions"
        :aria-label="t('diagnostics.allSources')"
        @update:model-value="setSourceFilter"
      />
      <BaseSelect
        v-model="filters.status"
        :options="statusFilterOptions"
        :aria-label="t('diagnostics.allStatuses')"
        @change="loadRuns(1)"
      />
      <button class="btn-secondary" @click="resetFilters">{{ t('common.reset') }}</button>
    </section>

    <h2 class="section-title">{{ t('diagnostics.syncRuns') }}</h2>
    <div v-if="runsLoading" class="loading">{{ t('common.loading') }}</div>
    <table v-else class="data-table">
      <thead>
        <tr>
          <th>ID</th>
          <th>{{ t('common.source') }}</th>
          <th>{{ t('common.status') }}</th>
          <th>{{ t('diagnostics.trigger') }}</th>
          <th>{{ t('diagnostics.phase') }}</th>
          <th>{{ t('diagnostics.requestId') }}</th>
          <th>{{ t('common.startsAt') }}</th>
          <th>{{ t('common.fetched') }}</th>
          <th>{{ t('common.written') }}</th>
          <th>{{ t('common.error') }}</th>
          <th>{{ t('diagnostics.rawRecords') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="run in runs" :key="run.id">
          <td>{{ run.id }}</td>
          <td>{{ sourceName(run.source_id) }}</td>
          <td><span :class="['status-badge', `status-${run.status}`]">{{ t(`statuses.${run.status}`) }}</span></td>
          <td>{{ run.trigger || t('common.emptyDash') }}</td>
          <td>{{ run.error_phase || t('common.emptyDash') }}</td>
          <td class="mono-cell" :title="run.request_id">{{ run.request_id || t('common.emptyDash') }}</td>
          <td>{{ formatDate(run.started_at) }}</td>
          <td>{{ run.items_fetched }}</td>
          <td>{{ run.items_written }}</td>
          <td class="error-cell" :title="run.error_message">{{ run.error_code || run.error_message || '' }}</td>
          <td>
            <button class="btn-link" @click="openRawRecords(run.id)">{{ t('diagnostics.openRawRecords') }}</button>
          </td>
        </tr>
      </tbody>
    </table>
    <div class="pagination">
      <button :disabled="runsPage <= 1" @click="loadRuns(runsPage - 1)">{{ t('common.previousPage') }}</button>
      <span>{{ t('common.pageSummarySimple', { page: runsPage, total: runsTotal }) }}</span>
      <button :disabled="runs.length < 20" @click="loadRuns(runsPage + 1)">{{ t('common.nextPage') }}</button>
    </div>

    <section v-if="selectedRunId" class="detail-panel">
      <div class="detail-header">
        <h2>{{ t('diagnostics.rawRecords') }} #{{ selectedRunId }}</h2>
        <button class="btn-secondary" @click="selectedRunId = null">{{ t('common.close') }}</button>
      </div>
      <p v-if="rawRecords.length === 0" class="empty-hint">{{ t('diagnostics.noRawRecords') }}</p>
      <article v-for="record in rawRecords" :key="record.id" class="raw-record-item">
        <div class="raw-record-meta">#{{ record.id }} · {{ record.external_id }} · {{ formatDate(record.fetched_at) }}</div>
        <pre class="raw-json">{{ formatJSON(record.payload_json) }}</pre>
      </article>
    </section>

    <h2 class="section-title">{{ t('diagnostics.rawRecordLookup') }}</h2>
    <div class="raw-lookup">
      <input v-model="rawId" type="number" class="filter-input" :placeholder="t('diagnostics.rawRecordPlaceholder')" />
      <button class="btn-primary" @click="lookupRaw">{{ t('common.query') }}</button>
    </div>
    <pre v-if="rawRecord" class="raw-json">{{ formatJSON(rawRecord.payload_json) }}</pre>
    <p v-if="rawError" class="error">{{ rawError }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { debugApi } from '@/api/dashboard'
import { sourcesApi } from '@/api/sources'
import BaseSelect from '@/components/ui/BaseSelect.vue'
import type { RawRecord, Source, SyncRun } from '@/types/api'
import { formatDateTime } from '@/utils/datetime'

const route = useRoute()
const sources = ref<Source[]>([])
const runs = ref<SyncRun[]>([])
const runsLoading = ref(false)
const runsPage = ref(1)
const runsTotal = ref(0)
const selectedRunId = ref<number | null>(null)
const rawRecords = ref<RawRecord[]>([])
const rawId = ref<number | ''>('')
const rawRecord = ref<RawRecord | null>(null)
const rawError = ref<string | null>(null)
const filters = ref({ source_id: Number(route.query.source_id ?? 0), status: String(route.query.status ?? '') })
const { t } = useI18n()
const sourceFilterOptions = computed(() => [
  { value: '0', label: t('diagnostics.allSources') },
  ...sources.value.map((src) => ({ value: String(src.id), label: src.name })),
])
const statusFilterOptions = computed(() => [
  { value: '', label: t('diagnostics.allStatuses') },
  { value: 'success', label: t('statuses.success') },
  { value: 'failed', label: t('statuses.failed') },
  { value: 'running', label: t('statuses.running') },
])

async function loadRuns(page = 1) {
  runsLoading.value = true
  runsPage.value = page
  try {
    const res = await debugApi.syncRuns(page, 20, {
      source_id: filters.value.source_id || undefined,
      status: filters.value.status || undefined,
    })
    runs.value = res.items
    runsTotal.value = res.total
  } finally {
    runsLoading.value = false
  }
}

async function openRawRecords(id: number) {
  selectedRunId.value = id
  const res = await debugApi.rawRecordsBySyncRun(id)
  rawRecords.value = res.items
}

async function lookupRaw() {
  rawRecord.value = null
  rawError.value = null
  if (!rawId.value) return
  try {
    rawRecord.value = await debugApi.rawRecord(Number(rawId.value))
  } catch (e: any) {
    rawError.value = e.message
  }
}

function resetFilters() {
  filters.value = { source_id: 0, status: '' }
  loadRuns(1)
}

function setSourceFilter(value: string) {
  filters.value.source_id = Number(value)
  loadRuns(1)
}

function sourceName(id: number): string {
  return sources.value.find((item) => item.id === id)?.name ?? String(id)
}

function formatDate(iso: string): string {
  return formatDateTime(iso, {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit',
  })
}

function formatJSON(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

onMounted(async () => {
  sources.value = await sourcesApi.list()
  await loadRuns()
})
</script>
