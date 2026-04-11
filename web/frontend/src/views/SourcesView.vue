<template>
  <div class="view sources">
    <div class="view-header">
      <h1 class="view-title">数据源</h1>
      <button class="btn-primary" @click="showAddForm = !showAddForm">
        {{ showAddForm ? '取消' : '添加数据源' }}
      </button>
    </div>

    <!-- Add source form -->
    <div v-if="showAddForm" class="add-form card">
      <h2>新增数据源</h2>
      <div class="form-group">
        <label>类型</label>
        <select v-model="newSource.type" class="filter-select">
          <option value="github_stars">GitHub Stars</option>
          <option value="browser_history">浏览器历史</option>
          <option value="downloads">下载目录</option>
          <option value="git_activity">Git Activity</option>
        </select>
      </div>
      <div class="form-group">
        <label>名称</label>
        <input v-model="newSource.name" type="text" class="filter-input" placeholder="显示名称" />
      </div>
      <div class="form-group">
        <label>配置 (JSON)</label>
        <textarea v-model="newSource.config_json" class="config-textarea" rows="5" :placeholder="configPlaceholder"></textarea>
      </div>
      <button class="btn-primary" @click="addSource">创建</button>
    </div>

    <!-- Source list -->
    <div v-if="loading" class="loading">加载中…</div>
    <div v-else-if="sources.length === 0" class="empty-hint">暂无数据源，点击「添加数据源」开始配置</div>
    <div v-else class="source-list">
      <div v-for="src in sources" :key="src.id" class="source-card card">
        <div class="source-header">
          <span class="source-type-badge">{{ src.type }}</span>
          <span class="source-name">{{ src.name }}</span>
          <label class="toggle">
            <input type="checkbox" :checked="src.enabled" @change="toggleEnabled(src)" />
            <span class="toggle-label">{{ src.enabled ? '启用' : '禁用' }}</span>
          </label>
        </div>
        <div class="source-meta">
          <span>最近同步：{{ src.last_sync_at ? formatDate(src.last_sync_at) : '从未' }}</span>
          <span :class="['status-badge', `status-${src.last_status || 'none'}`]">
            {{ src.last_status || '—' }}
          </span>
        </div>
        <div v-if="src.last_error" class="source-error">{{ src.last_error }}</div>
        <button
          class="btn-sync"
          :disabled="syncing[src.id]"
          @click="triggerSync(src.id)"
        >
          {{ syncing[src.id] ? '同步中…' : '立即同步' }}
        </button>
        <button class="btn-danger" @click="deleteSource(src.id)">删除</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { sourcesApi } from '@/api/sources'
import type { Source } from '@/types/api'

const sources = ref<Source[]>([])
const loading = ref(false)
const showAddForm = ref(false)
const syncing = ref<Record<number, boolean>>({})

const newSource = ref({ type: 'github_stars', name: '', config_json: '{}' })

const configPlaceholders: Record<string, string> = {
  github_stars: '{"token":"env:GITHUB_TOKEN","username":"your_name","per_page":100}',
  browser_history: '{"browser":"chrome","profile":"Default","limit":200}',
  downloads: '{"path":"~/Downloads","days":7,"limit":100}',
  git_activity: '{"roots":["~/code"],"max_repos":50,"max_commits_per_repo":20}',
}
const configPlaceholder = computed(() => configPlaceholders[newSource.value.type] ?? '{}')

async function load() {
  loading.value = true
  try {
    sources.value = await sourcesApi.list()
  } finally {
    loading.value = false
  }
}

async function addSource() {
  await sourcesApi.create(newSource.value)
  showAddForm.value = false
  newSource.value = { type: 'github_stars', name: '', config_json: '{}' }
  await load()
}

async function toggleEnabled(src: Source) {
  await sourcesApi.update(src.id, { enabled: !src.enabled })
  await load()
}

async function triggerSync(id: number) {
  syncing.value[id] = true
  try {
    await sourcesApi.triggerSync(id)
    setTimeout(() => load(), 3000) // refresh after 3s
  } finally {
    setTimeout(() => { syncing.value[id] = false }, 3000)
  }
}

async function deleteSource(id: number) {
  if (!confirm('确认删除此数据源？')) return
  await sourcesApi.delete(id)
  await load()
}

function formatDate(iso: string): string {
  return new Date(iso).toLocaleString('zh-CN', {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
  })
}

onMounted(load)
</script>
