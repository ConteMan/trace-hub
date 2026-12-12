<template>
  <div class="view settings">
    <h1 class="view-title">{{ t('settings.title') }}</h1>
    <div v-if="loading" class="loading">{{ t('common.loading') }}</div>
    <div v-if="error" class="error">{{ error }}</div>
    <div v-if="saved" class="success-message">{{ t('settings.saved') }}</div>

    <section v-if="settings" class="settings-grid">
      <div class="settings-section">
        <h2 class="section-title">{{ t('settings.runtimeSection') }}</h2>
        <label class="checkbox-row setting-row">
          <input v-model="settings.scheduler_enabled" type="checkbox" />
          <span>{{ t('settings.schedulerEnabled') }}</span>
          <span class="setting-badge">{{ fieldHint('scheduler_enabled') }}</span>
        </label>
        <label class="form-group">
          <span>{{ t('settings.schedulerPollInterval') }}</span>
          <div class="inline-input">
            <input v-model.number="settings.scheduler_poll_interval_seconds" class="filter-input" type="number" min="5" max="3600" />
            <span>{{ t('settings.seconds') }}</span>
          </div>
          <span class="field-description">{{ fieldHint('scheduler_poll_interval_seconds') }}</span>
        </label>
        <label class="form-group">
          <span>{{ t('settings.logLevel') }}</span>
          <BaseSelect v-model="settings.log_level" :options="logLevelOptions" :aria-label="t('settings.logLevel')" />
          <span class="field-description">{{ fieldHint('log_level') }}</span>
        </label>
      </div>

      <div class="settings-section">
        <h2 class="section-title">{{ t('settings.startupSection') }}</h2>
        <label class="form-group">
          <span>{{ t('settings.serverHost') }}</span>
          <input v-model="settings.server_host" class="filter-input" />
          <span class="field-description">{{ fieldHint('server_host') }}</span>
        </label>
        <label class="form-group">
          <span>{{ t('settings.serverPort') }}</span>
          <input v-model.number="settings.server_port" class="filter-input" type="number" min="1" max="65535" />
          <span class="field-description">{{ fieldHint('server_port') }}</span>
        </label>
        <label class="form-group">
          <span>{{ t('settings.databasePath') }}</span>
          <input v-model="settings.database_path" class="filter-input" />
          <span class="field-description">{{ fieldHint('database_path') }}</span>
        </label>
      </div>
    </section>

    <div class="editor-actions">
      <button class="btn-primary" :disabled="saving || !settings" @click="save">{{ saving ? t('common.loading') : t('common.save') }}</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { settingsApi } from '@/api/settings'
import BaseSelect from '@/components/ui/BaseSelect.vue'
import type { SettingField, Settings } from '@/types/api'

const settings = ref<Settings | null>(null)
const fields = ref<SettingField[]>([])
const loading = ref(false)
const saving = ref(false)
const saved = ref(false)
const error = ref('')
const { t } = useI18n()
const logLevelOptions = [
  { value: 'debug', label: 'debug' },
  { value: 'info', label: 'info' },
  { value: 'warn', label: 'warn' },
  { value: 'error', label: 'error' },
]

async function load() {
  loading.value = true
  try {
    const res = await settingsApi.get()
    settings.value = res.settings
    fields.value = res.fields
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!settings.value) return
  saving.value = true
  saved.value = false
  error.value = ''
  try {
    const res = await settingsApi.update(settings.value)
    settings.value = res.settings
    fields.value = res.fields
    saved.value = true
  } catch (e: any) {
    error.value = e.message || t('settings.saveFailed')
  } finally {
    saving.value = false
  }
}

function fieldHint(key: keyof Settings): string {
  const meta = fields.value.find((field) => field.key === key)
  if (!meta) return ''
  return meta.requires_restart ? t('settings.requiresRestart') : t('settings.appliedNow')
}

onMounted(load)
</script>
