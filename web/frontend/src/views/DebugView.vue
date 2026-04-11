<template>
  <div class="view debug">
    <h1 class="view-title">调试</h1>

    <h2 class="section-title">同步记录</h2>
    <div v-if="runsLoading" class="loading">加载中…</div>
    <table v-else class="data-table">
      <thead>
        <tr>
          <th>ID</th>
          <th>来源</th>
          <th>状态</th>
          <th>开始时间</th>
          <th>结束时间</th>
          <th>拉取</th>
          <th>写入</th>
          <th>错误</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="run in runs" :key="run.id">
          <td>{{ run.id }}</td>
          <td>{{ run.source_id }}</td>
          <td><span :class="['status-badge', `status-${run.status}`]">{{ run.status }}</span></td>
          <td>{{ formatDate(run.started_at) }}</td>
          <td>{{ run.finished_at ? formatDate(run.finished_at) : '—' }}</td>
          <td>{{ run.items_fetched }}</td>
          <td>{{ run.items_written }}</td>
          <td class="error-cell" :title="run.error_message">{{ run.error_message || '' }}</td>
        </tr>
      </tbody>
    </table>
    <div class="pagination">
      <button :disabled="runsPage <= 1" @click="loadRuns(runsPage - 1)">上一页</button>
      <span>第 {{ runsPage }} 页（共 {{ runsTotal }} 条）</span>
      <button :disabled="runs.length < 20" @click="loadRuns(runsPage + 1)">下一页</button>
    </div>

    <!-- Raw record viewer -->
    <h2 class="section-title" style="margin-top:2rem">原始记录查看</h2>
    <div class="raw-lookup">
      <input v-model="rawId" type="number" class="filter-input" placeholder="输入 Raw Record ID" />
      <button class="btn-primary" @click="lookupRaw">查询</button>
    </div>
    <pre v-if="rawRecord" class="raw-json">{{ JSON.stringify(JSON.parse(rawRecord.payload_json), null, 2) }}</pre>
    <p v-if="rawError" class="error">{{ rawError }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { debugApi } from '@/api/dashboard'
import type { SyncRun, RawRecord } from '@/types/api'

const runs = ref<SyncRun[]>([])
const runsLoading = ref(false)
const runsPage = ref(1)
const runsTotal = ref(0)

const rawId = ref<number | ''>('')
const rawRecord = ref<RawRecord | null>(null)
const rawError = ref<string | null>(null)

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
  return new Date(iso).toLocaleString('zh-CN', {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit',
  })
}

onMounted(() => loadRuns())
</script>
