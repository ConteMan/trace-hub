export interface Source {
  id: number
  type: string
  name: string
  enabled: boolean
  config_json?: string
  sync_interval_minutes: number
  last_sync_at?: string
  last_status?: string
  last_error?: string
  created_at: string
  updated_at: string
}

export interface FieldOption {
  value: string
  label: string
}

export interface SourceDescriptorField {
  name: string
  label: string
  description: string
  type: 'string' | 'integer' | 'boolean' | 'string_list'
  control: 'text' | 'secret' | 'number' | 'select' | 'path' | 'path_list' | 'checkbox'
  required: boolean
  sensitive: boolean
  advanced: boolean
  placeholder?: string
  default_value?: unknown
  example_value?: unknown
  allow_env: boolean
  options?: FieldOption[]
  min_value?: number
  max_value?: number
  min_items?: number
}

export interface SourceDescriptor {
  type: string
  name: string
  description: string
  supported_platforms: string[]
  capabilities: {
    manual_sync: boolean
    requires_external_token: boolean
    requires_local_path: boolean
    has_default_config: boolean
  }
  events: Array<{
    event_type: string
    object_type: string
    label: string
  }>
  default_sync_interval_minutes: number
  fields: SourceDescriptorField[]
  default_config?: Record<string, unknown>
  example_config?: Record<string, unknown>
  runtime: {
    prerequisites?: string[]
    common_failures?: string[]
    troubleshooting?: string[]
  }
}

export interface FieldError {
  field: string
  message: string
}

export interface SourceConfigValidationResult {
  valid: boolean
  normalized_config: Record<string, unknown>
  normalized_json: string
}

export interface Event {
  id: number
  source_id: number
  event_type: string
  actor: string
  object_type: string
  object_id: string
  title: string
  summary: string
  url: string
  occurred_at: string
  fingerprint: string
  raw_ref_id?: number
  metadata_json?: string
  created_at: string
}

export interface SyncRun {
  id: number
  source_id: number
  status: string
  trigger?: string
  request_id?: string
  started_at: string
  finished_at?: string
  items_fetched: number
  items_written: number
  error_code?: string
  error_phase?: string
  error_message?: string
  created_at: string
}

export interface RawRecord {
  id: number
  source_id: number
  sync_run_id?: number
  external_id: string
  payload_json: string
  fetched_at: string
  created_at: string
}

export interface PageResult<T> {
  items: T[]
  page: number
  page_size: number
  total: number
}

export interface DashboardSummary {
  events_today: number
  events_7d: number
  top_sources: Array<{ source_id: number; count: number }>
  top_event_types: Array<{ event_type: string; count: number }>
}

export interface DomainCount {
  domain: string
  count: number
}

export interface EventFilter {
  source_type?: string
  event_type?: string
  q?: string
  page?: number
  page_size?: number
  from?: string
  to?: string
  sort_by?: 'occurred_at' | 'created_at'
  sort_dir?: 'asc' | 'desc'
}

export interface EventCalendarDay {
  date: string
  count: number
}

export interface RecentGroup {
  event_type: string
  items: Event[]
}

export interface EventDetail {
  event: Event
  source?: Source
  raw_record?: RawRecord
}

export interface Settings {
  server_host: string
  server_port: number
  database_path: string
  log_level: string
  scheduler_enabled: boolean
  scheduler_poll_interval_seconds: number
}

export interface SettingField {
  key: keyof Settings
  label: string
  requires_restart: boolean
}

export interface SettingsResponse {
  settings: Settings
  fields: SettingField[]
}
