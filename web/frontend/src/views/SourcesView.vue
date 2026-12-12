<template>
  <div class="view sources">
    <div class="view-header">
      <h1 class="view-title">{{ t('sources.title') }}</h1>
      <button class="btn-primary" @click="beginCreate">
        {{ showForm ? t('common.cancel') : t('common.addSource') }}
      </button>
    </div>

    <section v-if="!loading && sources.length === 0 && !showForm" class="empty-panel">
      <h2>{{ t('sources.startHereTitle') }}</h2>
      <p>{{ t('sources.startHereBody') }}</p>
      <button class="btn-primary" @click="beginCreate">{{ t('common.addSource') }}</button>
    </section>

    <section v-if="showForm" class="source-editor">
      <div class="editor-header">
        <h2>{{ editingSourceId ? t('sources.editTitle') : t('sources.addTitle') }}</h2>
        <div class="segmented">
          <button :class="{ active: !rawJsonMode }" type="button" @click="leaveRawJsonMode">
            {{ t('sources.structuredForm') }}
          </button>
          <button :class="{ active: rawJsonMode }" type="button" @click="enterRawJsonMode">
            {{ t('sources.rawJsonMode') }}
          </button>
        </div>
      </div>

      <div v-if="formError" class="form-error">{{ formError }}</div>

      <div class="form-grid">
        <label class="form-group">
          <span>{{ t('sources.type') }}</span>
          <BaseSelect
            v-model="form.type"
            :options="sourceTypeOptions"
            :disabled="Boolean(editingSourceId)"
            :aria-label="t('sources.type')"
            @change="resetConfigForType"
          />
        </label>
        <label class="form-group">
          <span>{{ t('sources.name') }}</span>
          <input v-model="form.name" type="text" class="filter-input" :placeholder="t('sources.displayNamePlaceholder')" />
          <span v-if="fieldErrors.name" class="field-error">{{ fieldErrors.name }}</span>
        </label>
        <label class="form-group">
          <span>{{ t('sources.syncInterval') }}</span>
          <div class="inline-input">
            <input v-model.number="form.sync_interval_minutes" min="1" type="number" class="filter-input" />
            <span>{{ t('sources.syncIntervalSuffix') }}</span>
          </div>
          <span v-if="fieldErrors.sync_interval_minutes" class="field-error">{{ fieldErrors.sync_interval_minutes }}</span>
        </label>
      </div>

      <template v-if="selectedDescriptor && !rawJsonMode">
        <div class="descriptor-panel compact">
          <div>
            <div class="descriptor-title-row">
              <h3>{{ selectedDescriptor.name }}</h3>
              <span class="descriptor-platforms">{{ selectedDescriptor.supported_platforms.join(' / ') }}</span>
            </div>
            <p class="descriptor-description">{{ selectedDescriptor.description }}</p>
          </div>
          <div class="descriptor-capabilities">
            <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.manual_sync }">{{ t('sources.capabilities.manualSync') }}</span>
            <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.requires_external_token }">{{ t('sources.capabilities.externalToken') }}</span>
            <span class="descriptor-badge" :class="{ active: selectedDescriptor.capabilities.requires_local_path }">{{ t('sources.capabilities.localPath') }}</span>
          </div>
        </div>

        <div class="dynamic-form">
          <div v-for="field in visibleFields" :key="field.name" class="form-group">
            <label>
              <span>{{ field.label }}</span>
              <span v-if="!field.required" class="muted"> {{ t('common.optional') }}</span>
            </label>
            <BaseSelect
              v-if="field.control === 'select'"
              :model-value="String(form.config[field.name] ?? '')"
              :options="field.options ?? []"
              :aria-label="field.label"
              @update:model-value="(value) => { form.config[field.name] = value }"
            />
            <input
              v-else-if="field.control === 'number'"
              v-model.number="form.config[field.name]"
              type="number"
              class="filter-input"
              :min="field.min_value"
              :max="field.max_value"
            />
            <label v-else-if="field.control === 'checkbox'" class="checkbox-row">
              <input v-model="form.config[field.name]" type="checkbox" />
              <span>{{ field.description }}</span>
            </label>
            <div v-else-if="field.control === 'path_list'" class="path-list-editor">
              <div v-for="(_, index) in stringListValue(field.name)" :key="`${field.name}-${index}`" class="path-list-row">
                <input v-model="stringListValue(field.name)[index]" class="filter-input" :placeholder="field.placeholder" />
                <button type="button" class="btn-secondary" @click="removeListItem(field.name, index)">
                  {{ t('sources.removePath') }}
                </button>
              </div>
              <button type="button" class="btn-secondary" @click="addListItem(field.name)">
                {{ t('sources.addPath') }}
              </button>
            </div>
            <input
              v-else
              v-model="form.config[field.name]"
              :type="field.control === 'secret' ? 'password' : 'text'"
              class="filter-input"
              :placeholder="field.placeholder"
            />
            <span class="field-description">{{ field.description }}</span>
            <span v-if="fieldErrors[field.name]" class="field-error">{{ fieldErrors[field.name] }}</span>
          </div>
        </div>

        <button type="button" class="btn-secondary" @click="showAdvanced = !showAdvanced">
          {{ showAdvanced ? t('sources.hideAdvanced') : t('sources.showAdvanced') }}
        </button>

        <div v-if="selectedDescriptor.runtime.prerequisites?.length" class="descriptor-section">
          <h4>{{ t('sources.sections.prerequisites') }}</h4>
          <ul class="descriptor-hint-list">
            <li v-for="item in selectedDescriptor.runtime.prerequisites" :key="item">{{ item }}</li>
          </ul>
        </div>
      </template>

      <div v-if="rawJsonMode" class="form-group">
        <label>{{ t('sources.configJson') }}</label>
        <textarea v-model="rawJson" class="config-textarea" rows="10"></textarea>
        <span v-if="fieldErrors.config_json" class="field-error">{{ fieldErrors.config_json }}</span>
      </div>

      <div class="editor-actions">
        <button class="btn-primary" @click="saveSource">{{ editingSourceId ? t('common.save') : t('common.create') }}</button>
        <button type="button" class="btn-secondary" @click="fillDescriptorDefaults">{{ t('sources.fillDefaults') }}</button>
        <button type="button" class="btn-secondary" @click="fillDescriptorExample">{{ t('sources.fillExample') }}</button>
        <button type="button" class="btn-secondary" @click="closeForm">{{ t('common.cancel') }}</button>
      </div>
    </section>

    <div v-if="loading" class="loading">{{ t('common.loading') }}</div>
    <div v-else class="source-list">
      <article v-for="src in sources" :key="src.id" class="source-card card">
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
          <span>{{ t('sources.syncInterval') }}: {{ src.sync_interval_minutes }} {{ t('sources.syncIntervalSuffix') }}</span>
          <span :class="['status-badge', `status-${src.last_status || 'none'}`]">
            {{ t(`statuses.${src.last_status || 'none'}`) }}
          </span>
        </div>
        <RouterLink v-if="src.last_error" class="source-error" :to="`/diagnostics?source_id=${src.id}&status=failed`">
          {{ src.last_error }}
        </RouterLink>
        <div class="source-actions">
          <button class="btn-sync" :disabled="syncing[src.id]" @click="triggerSync(src.id)">
            {{ syncing[src.id] ? t('sources.syncing') : t('sources.syncNow') }}
          </button>
          <button class="btn-secondary" @click="beginEdit(src)">{{ t('sources.edit') }}</button>
          <button class="btn-danger" @click="deleteSource(src.id)">{{ t('sources.delete') }}</button>
        </div>
      </article>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { sourcesApi } from '@/api/sources'
import BaseSelect from '@/components/ui/BaseSelect.vue'
import type { FieldError, Source, SourceDescriptor, SourceDescriptorField } from '@/types/api'
import { formatDateTime } from '@/utils/datetime'

type ConfigValue = string | number | boolean | string[]

const sources = ref<Source[]>([])
const descriptors = ref<SourceDescriptor[]>([])
const loading = ref(false)
const showForm = ref(false)
const showAdvanced = ref(false)
const rawJsonMode = ref(false)
const rawJson = ref('{}')
const syncing = ref<Record<number, boolean>>({})
const formError = ref('')
const fieldErrors = ref<Record<string, string>>({})
const editingSourceId = ref<number | null>(null)
const { t } = useI18n()

const form = ref({
  type: 'github_stars',
  name: '',
  enabled: true,
  sync_interval_minutes: 60,
  config: {} as Record<string, ConfigValue>,
})

const selectedDescriptor = computed(() => descriptors.value.find((item) => item.type === form.value.type) ?? null)
const sourceTypeOptions = computed(() => descriptors.value.map((descriptor) => ({
  value: descriptor.type,
  label: descriptor.name,
})))
const visibleFields = computed(() => {
  const fields = selectedDescriptor.value?.fields ?? []
  return showAdvanced.value ? fields : fields.filter((field) => !field.advanced)
})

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
  if (descriptors.value.length > 0 && !descriptors.value.some((item) => item.type === form.value.type)) {
    form.value.type = descriptors.value[0].type
    resetConfigForType()
  }
}

function beginCreate() {
  if (showForm.value && editingSourceId.value === null) {
    closeForm()
    return
  }
  resetErrors()
  editingSourceId.value = null
  showForm.value = true
  rawJsonMode.value = false
  form.value.name = ''
  form.value.enabled = true
  resetConfigForType()
}

function beginEdit(src: Source) {
  resetErrors()
  editingSourceId.value = src.id
  showForm.value = true
  rawJsonMode.value = false
  form.value.type = src.type
  form.value.name = src.name
  form.value.enabled = src.enabled
  form.value.sync_interval_minutes = src.sync_interval_minutes || selectedDescriptor.value?.default_sync_interval_minutes || 60
  form.value.config = parseConfig(src.config_json)
  rawJson.value = stringifyConfig(form.value.config)
}

function closeForm() {
  showForm.value = false
  editingSourceId.value = null
  rawJsonMode.value = false
  resetErrors()
}

async function saveSource() {
  resetErrors()
  try {
    const configJson = rawJsonMode.value ? rawJson.value : stringifyConfig(form.value.config)
    const payload = {
      type: form.value.type,
      name: form.value.name,
      enabled: form.value.enabled,
      sync_interval_minutes: Number(form.value.sync_interval_minutes),
      config_json: configJson,
    }
    if (editingSourceId.value) {
      await sourcesApi.update(editingSourceId.value, payload)
    } else {
      await sourcesApi.create(payload)
    }
    closeForm()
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
    setTimeout(() => load(), 3000)
  } finally {
    setTimeout(() => { syncing.value[id] = false }, 3000)
  }
}

async function deleteSource(id: number) {
  if (!confirm(t('common.confirmDeleteSource'))) return
  await sourcesApi.delete(id)
  await load()
}

function resetConfigForType() {
  const descriptor = selectedDescriptor.value
  form.value.sync_interval_minutes = descriptor?.default_sync_interval_minutes ?? 60
  form.value.config = normalizeFormConfig(descriptor?.default_config ?? {})
  rawJson.value = stringifyConfig(form.value.config)
}

function fillDescriptorExample() {
  if (selectedDescriptor.value?.example_config) {
    form.value.config = normalizeFormConfig(selectedDescriptor.value.example_config)
    rawJson.value = stringifyConfig(form.value.config)
  }
}

function fillDescriptorDefaults() {
  if (selectedDescriptor.value?.default_config) {
    form.value.config = normalizeFormConfig(selectedDescriptor.value.default_config)
    rawJson.value = stringifyConfig(form.value.config)
  }
}

function enterRawJsonMode() {
  rawJson.value = stringifyConfig(form.value.config)
  rawJsonMode.value = true
}

function leaveRawJsonMode() {
  try {
    form.value.config = normalizeFormConfig(JSON.parse(rawJson.value))
    rawJsonMode.value = false
  } catch {
    rawJsonMode.value = false
  }
}

function stringListValue(fieldName: string): string[] {
  const current = form.value.config[fieldName]
  if (Array.isArray(current)) return current
  form.value.config[fieldName] = []
  return form.value.config[fieldName] as string[]
}

function addListItem(fieldName: string) {
  stringListValue(fieldName).push('')
}

function removeListItem(fieldName: string, index: number) {
  stringListValue(fieldName).splice(index, 1)
}

function normalizeFormConfig(config: Record<string, unknown>): Record<string, ConfigValue> {
  const next: Record<string, ConfigValue> = {}
  for (const field of selectedDescriptor.value?.fields ?? []) {
    const value = config[field.name] ?? field.default_value ?? defaultValueForField(field)
    next[field.name] = normalizeValue(value, field)
  }
  return next
}

function normalizeValue(value: unknown, field: SourceDescriptorField): ConfigValue {
  if (field.type === 'integer') return Number(value ?? 0)
  if (field.type === 'boolean') return Boolean(value)
  if (field.type === 'string_list') return Array.isArray(value) ? value.map(String) : []
  return String(value ?? '')
}

function defaultValueForField(field: SourceDescriptorField): ConfigValue {
  if (field.type === 'integer') return 0
  if (field.type === 'boolean') return false
  if (field.type === 'string_list') return []
  return ''
}

function parseConfig(raw?: string): Record<string, ConfigValue> {
  try {
    const parsed = raw ? JSON.parse(raw) : {}
    return normalizeFormConfig(parsed)
  } catch {
    return normalizeFormConfig({})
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
    if (!nextErrors[item.field]) nextErrors[item.field] = item.message
  }
  fieldErrors.value = nextErrors
}

function formatDate(iso: string): string {
  return formatDateTime(iso, {
    month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit',
  })
}

function descriptorName(type: string): string {
  return descriptors.value.find((item) => item.type === type)?.name ?? t(`sourceTypes.${type}`)
}

onMounted(async () => {
  try {
    await loadDescriptors()
    resetConfigForType()
    await load()
  } catch (error) {
    console.error('Failed to initialize sources view', error)
    formError.value = t('sources.initLoadFailed')
  }
})
</script>
