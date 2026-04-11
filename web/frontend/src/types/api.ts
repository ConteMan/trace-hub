export interface Source {
  id: number
  type: string
  name: string
  enabled: boolean
  config_json?: string
  last_sync_at?: string
  last_status?: string
  last_error?: string
  created_at: string
  updated_at: string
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
  started_at: string
  finished_at?: string
  items_fetched: number
  items_written: number
  error_message?: string
  created_at: string
}

export interface RawRecord {
  id: number
  source_id: number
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
}

export interface RecentGroup {
  event_type: string
  items: Event[]
}
