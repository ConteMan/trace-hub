<template>
  <div class="view sources">
    <div class="view-header">
      <h1 class="view-title">{{ t('sources.title') }}</h1>
      <button class="btn-primary" @click="showAddForm = !showAddForm">
        {{ showAddForm ? t('common.cancel') : t('common.addSource') }}
      </button>
    </div>

    <!-- Add source form -->
    <div v-if="showAddForm" class="add-form card">
      <h2>{{ t('sources.addTitle') }}</h2>
      <div v-if="formError" class="form-error">{{ formError }}</div>
      <div class="form-group">
        <label>{{ t('sources.type') }}</label>
        <select v-model="newSource.type" class="filter-select">
          <option v-for="descriptor in descriptors" :key="descriptor.type" :value="descriptor.type">
            {{ descriptor.name }}
          </option>
        </select>
      </div>
      <div class="form-group">
        <label>{{ t('sources.name') }}</label>
        <input v-model="newSource.name" type="text" class="filter-input" :placeholder="t('sources.displayNamePlaceholder')" />
        <div v-if="fieldErrors.name" class="field-error">{{ fieldErrors.name }}</div>
      </div>
      <div class="form-group">
        <label>{{ t('sources.configJson') }}</label>
        <textarea v-model="newSource.config_json" class="config-textarea" rows="5" :placeholder="configPlaceholder"></textarea>
        <div class="config-actions">
          <button type="button" class="btn-secondary" @click="fillDescriptorExample">{{ t('sources.fillExample') }}</button>
          <button type="button" class="btn-secondary" @click="fillDescriptorDefaults">{{ t('sources.fillDefaults') }}</button>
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
          <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.manual_sync }">{{ t('sources.capabilities.manualSync') }}</span>
          <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.requires_external_token }">{{ t('sources.capabilities.externalToken') }}</span>
          <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.requires_local_path }">{{ t('sources.capabilities.localPath') }}</span>
          <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.has_default_config }">{{ t('sources.capabilities.defaultConfig') }}</span>
        </div>

        <div class="descriptor-section">
          <h4>{{ t('sources.sections.fields') }}</h4>
          <ul class="descriptor-field-list">
            <li v-for="field in selectedDescriptor.fields" :key="field.name">
              <div class="descriptor-field-header">
                <strong>{{ field.label }}</strong>
                <span class="descriptor-field-key">{{ field.name }}</span>
                <span v-if="field.required" class="descriptor-mini-badge required">{{ t('sources.badges.required') }}</span>
                <span v-if="field.sensitive" class="descriptor-mini-badge sensitive">{{ t('sources.badges.sensitive') }}</span>
                <span v-if="field.advanced" class="descriptor-mini-badge advanced">{{ t('sources.badges.advanced') }}</span>
              </div>
              <div class="descriptor-field-meta">
                {{ field.description }}
              </div>
            </li>
          </ul>
        </div>

        <div v-if="selectedDescriptor.runtime.prerequisites?.length" class="descriptor-section">
          <h4>{{ t('sources.sections.prerequisites') }}</h4>
          <ul class="descriptor-hint-list">
            <li v-for="item in selectedDescriptor.runtime.prerequisites" :key="item">{{ item }}</li>
          </ul>
        </div>

        <div v-if="selectedDescriptor.runtime.common_failures?.length" class="descriptor-section">
          <h4>{{ t('sources.sections.failures') }}</h4>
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
      <button class="btn-primary" @click="addSource">{{ t('common.create') }}</button>
    </div>

    <!-- Source list -->
    <div v-if="loading" class="loading">{{ t('common.loading') }}</div>
    <div v-else-if="sources.length === 0" class="empty-hint">{{ t('sources.empty') }}</div>
    <div v-else class="source-list">
      <div v-for="src in sources" :key="src.id" class="source-card card">
        <div class="source-header">
          <span class="source-type-badge">{{ descriptorName(src.type) }}</span>
          <span class="source-name">{{ src.name }}</span>
          <label class="toggle">
            <input type="checkbox" :checked="src.enabled" @change="toggleEnabled(src)" />
            <span class="toggle-label">{{ src.enabled ? t('common.enabled') : t('common.disabled') }}</span>
          </label>
        </div>
        <div class="source-meta">
          <span>{{ t('sources.latestSync', { value: src.last_sync_at ? formatDate(src.last_sync_at) : t('common.never') }) }}</span>
          <span :class="['status-badge', `status-${src.last_status || 'none'}`]">
            {{ t(`statuses.${src.last_status || 'none'}`) }}
          </span>
        </div>
        <div v-if="src.last_error" class="source-error">{{ src.last_error }}</div>
        <button
          class="btn-sync"
          :disabled="syncing[src.id]"
          @click="triggerSync(src.id)"
        >
          {{ syncing[src.id] ? t('sources.syncing') : t('sources.syncNow') }}
        </button>
        <button class="btn-danger" @click="deleteSource(src.id)">{{ t('sources.delete') }}</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { sourcesApi } from '@/api/sources'
import type { FieldError, Source, SourceDescriptor } from '@/types/api'
import { formatDateTime } from '@/utils/datetime'

const sources = ref<Source[]>([])
const descriptors = ref<SourceDescriptor[]>([])
const loading = ref(false)
const showAddForm = ref(false)
const syncing = ref<Record<number, boolean>>({})
const formError = ref('')
const fieldErrors = ref<Record<string, string>>({})
const { t } = useI18n()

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
  if (!confirm(t('common.confirmDeleteSource'))) return
  await sourcesApi.delete(id)
  await load()
}

function formatDate(iso: string): string {
  return formatDateTime(iso, {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
  })
}

function descriptorName(type: string): string {
  return t(`sourceTypes.${type}`)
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
  formError.value = data?.message ?? t('common.saveFailed')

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
  try {
    await Promise.all([load(), loadDescriptors()])
  } catch (error) {
    console.error('Failed to initialize sources view', error)
    formError.value = t('sources.initLoadFailed')
  }
})
</script>
