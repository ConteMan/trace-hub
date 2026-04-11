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
      <div v-if="formError" class="form-error">{{ formError }}</div>
      <div class="form-group">
        <label>类型</label>
        <select v-model="newSource.type" class="filter-select">
          <option v-for="descriptor in descriptors" :key="descriptor.type" :value="descriptor.type">
            {{ descriptor.name }}
          </option>
        </select>
      </div>
      <div class="form-group">
        <label>名称</label>
        <input v-model="newSource.name" type="text" class="filter-input" placeholder="显示名称" />
        <div v-if="fieldErrors.name" class="field-error">{{ fieldErrors.name }}</div>
      </div>
      <div class="form-group">
        <label>配置 (JSON)</label>
        <textarea v-model="newSource.config_json" class="config-textarea" rows="5" :placeholder="configPlaceholder"></textarea>
        <div class="config-actions">
          <button type="button" class="btn-secondary" @click="fillDescriptorExample">填充示例配置</button>
          <button type="button" class="btn-secondary" @click="fillDescriptorDefaults">填充默认配置</button>
        </div>
        <div v-if="fieldErrors.config_json" class="field-error">{{ fieldErrors.config_json }}</div>
      </div>
      <div v-if="selectedDescriptor" class="descriptor-panel">
        <div class="descriptor-title-row">
          <h3>{{ selectedDescriptor.name }}</h3>
          <span class="descriptor-platforms">{{ selectedDescriptor.supported_platforms.join(' / ') }}</span>
        </div>
        <p class="descriptor-description">{{ selectedDescriptor.description }}</p>

        <div class="descriptor-capabilities">
          <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.manual_sync }">支持手动同步</span>
          <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.requires_external_token }">依赖外部 Token</span>
          <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.requires_local_path }">依赖本地路径</span>
          <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.has_default_config }">提供默认配置</span>
        </div>

        <div class="descriptor-section">
          <h4>配置字段</h4>
          <ul class="descriptor-field-list">
            <li v-for="field in selectedDescriptor.fields" :key="field.name">
              <div class="descriptor-field-header">
                <strong>{{ field.label }}</strong>
                <span class="descriptor-field-key">{{ field.name }}</span>
                <span v-if="field.required" class="descriptor-mini-badge required">必填</span>
                <span v-if="field.sensitive" class="descriptor-mini-badge sensitive">敏感</span>
                <span v-if="field.advanced" class="descriptor-mini-badge advanced">高级</span>
              </div>
              <div class="descriptor-field-meta">
                {{ field.description }}
              </div>
            </li>
          </ul>
        </div>

        <div v-if="selectedDescriptor.runtime.prerequisites?.length" class="descriptor-section">
          <h4>前置条件</h4>
          <ul class="descriptor-hint-list">
            <li v-for="item in selectedDescriptor.runtime.prerequisites" :key="item">{{ item }}</li>
          </ul>
        </div>

        <div v-if="selectedDescriptor.runtime.common_failures?.length" class="descriptor-section">
          <h4>常见失败</h4>
          <ul class="descriptor-hint-list">
            <li v-for="item in selectedDescriptor.runtime.common_failures" :key="item">{{ item }}</li>
          </ul>
        </div>
      </div>
      <ul v-if="fieldErrorEntries.length" class="field-error-list">
        <li v-for="[field, message] in fieldErrorEntries" :key="field">
          <strong>{{ field }}</strong>：{{ message }}
        </li>
      </ul>
      <button class="btn-primary" @click="addSource">创建</button>
    </div>

    <!-- Source list -->
    <div v-if="loading" class="loading">加载中…</div>
    <div v-else-if="sources.length === 0" class="empty-hint">暂无数据源，点击「添加数据源」开始配置</div>
    <div v-else class="source-list">
      <div v-for="src in sources" :key="src.id" class="source-card card">
        <div class="source-header">
          <span class="source-type-badge">{{ descriptorName(src.type) }}</span>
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
import type { FieldError, Source, SourceDescriptor } from '@/types/api'

const sources = ref<Source[]>([])
const descriptors = ref<SourceDescriptor[]>([])
const loading = ref(false)
const showAddForm = ref(false)
const syncing = ref<Record<number, boolean>>({})
const formError = ref('')
const fieldErrors = ref<Record<string, string>>({})

const newSource = ref({ type: 'github_stars', name: '', config_json: '{}' })
const selectedDescriptor = computed(() => descriptors.value.find((item) => item.type === newSource.value.type) ?? null)
const configPlaceholder = computed(() => stringifyConfig(selectedDescriptor.value?.example_config ?? selectedDescriptor.value?.default_config ?? {}))
const fieldErrorEntries = computed(() => Object.entries(fieldErrors.value))

async function load() {
  loading.value = true
  try {
    sources.value = await sourcesApi.list()
  } finally {
    loading.value = false
  }
}

async function loadDescriptors() {
  descriptors.value = await sourcesApi.listDescriptors()
  if (descriptors.value.length > 0 && !descriptors.value.some((item) => item.type === newSource.value.type)) {
    newSource.value.type = descriptors.value[0].type
  }
}

async function addSource() {
  resetErrors()
  try {
    await sourcesApi.create(newSource.value)
    showAddForm.value = false
    newSource.value = { type: descriptors.value[0]?.type ?? 'github_stars', name: '', config_json: '{}' }
    await load()
  } catch (error: any) {
    applyFormError(error)
  }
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

function descriptorName(type: string): string {
  return descriptors.value.find((item) => item.type === type)?.name ?? type
}

function fillDescriptorExample() {
  if (selectedDescriptor.value?.example_config) {
    newSource.value.config_json = stringifyConfig(selectedDescriptor.value.example_config)
  }
}

function fillDescriptorDefaults() {
  if (selectedDescriptor.value?.default_config) {
    newSource.value.config_json = stringifyConfig(selectedDescriptor.value.default_config)
  }
}

function stringifyConfig(config: Record<string, unknown>): string {
  return JSON.stringify(config, null, 2)
}

function resetErrors() {
  formError.value = ''
  fieldErrors.value = {}
}

function applyFormError(error: any) {
  const data = error?.response?.data
  formError.value = data?.error ?? '保存数据源失败'

  const nextErrors: Record<string, string> = {}
  const items = Array.isArray(data?.field_errors) ? data.field_errors as FieldError[] : []
  for (const item of items) {
    if (!nextErrors[item.field]) {
      nextErrors[item.field] = item.message
    }
  }
  fieldErrors.value = nextErrors
}

onMounted(async () => {
  await Promise.all([load(), loadDescriptors()])
})
</script>
