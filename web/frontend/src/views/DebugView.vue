<template>
  <div class="view debug">
    <h1 class="view-title">{{ t('debug.title') }}</h1>

    <h2 class="section-title">{{ t('debug.syncRuns') }}</h2>
    <div v-if="runsLoading" class="loading">{{ t('common.loading') }}</div>
    <table v-else class="data-table">
      <thead>
        <tr>
          <th>ID</th>
          <th>{{ t('common.source') }}</th>
          <th>{{ t('common.status') }}</th>
          <th>{{ t('common.startsAt') }}</th>
          <th>{{ t('common.finishesAt') }}</th>
          <th>{{ t('common.fetched') }}</th>
          <th>{{ t('common.written') }}</th>
          <th>{{ t('common.error') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="run in runs" :key="run.id">
          <td>{{ run.id }}</td>
          <td>{{ run.source_id }}</td>
          <td><span :class="['status-badge', `status-${run.status}`]">{{ t(`statuses.${run.status}`) }}</span></td>
          <td>{{ formatDate(run.started_at) }}</td>
          <td>{{ run.finished_at ? formatDate(run.finished_at) : t('common.emptyDash') }}</td>
          <td>{{ run.items_fetched }}</td>
          <td>{{ run.items_written }}</td>
          <td class="error-cell" :title="run.error_message">{{ run.error_message || '' }}</td>
        </tr>
      </tbody>
    </table>
    <div class="pagination">
      <button :disabled="runsPage <= 1" @click="loadRuns(runsPage - 1)">{{ t('common.previousPage') }}</button>
      <span>{{ t('common.pageSummarySimple', { page: runsPage, total: runsTotal }) }}</span>
      <button :disabled="runs.length < 20" @click="loadRuns(runsPage + 1)">{{ t('common.nextPage') }}</button>
    </div>

    <!-- Raw record viewer -->
    <h2 class="section-title" style="margin-top:2rem">{{ t('debug.rawRecordLookup') }}</h2>
    <div class="raw-lookup">
      <input v-model="rawId" type="number" class="filter-input" :placeholder="t('debug.rawRecordPlaceholder')" />
      <button class="btn-primary" @click="lookupRaw">{{ t('common.query') }}</button>
    </div>
    <pre v-if="rawRecord" class="raw-json">{{ JSON.stringify(JSON.parse(rawRecord.payload_json), null, 2) }}</pre>
    <p v-if="rawError" class="error">{{ rawError }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { debugApi } from '@/api/dashboard'
import type { SyncRun, RawRecord } from '@/types/api'
import { formatDateTime } from '@/utils/datetime'

const runs = ref<SyncRun[]>([])
const runsLoading = ref(false)
const runsPage = ref(1)
const runsTotal = ref(0)

const rawId = ref<number | ''>('')
const rawRecord = ref<RawRecord | null>(null)
const rawError = ref<string | null>(null)
const { t } = useI18n()

async function loadRuns(page = 1) {
  runsLoading.value = true
  runsPage.value = page
  try {
    const res = await debugApi.syncRuns(page)
    runs.value = res.items
    runsTotal.value = res.total
  } finally {
    runsLoading.value = false
  }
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

function formatDate(iso: string): string {
  return formatDateTime(iso, {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit',
  })
}

onMounted(() => loadRuns())
</script>
