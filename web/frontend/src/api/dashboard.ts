import http from './http'
import type { DashboardSummary, DomainCount, RecentGroup, SyncRun, RawRecord, PageResult } from '@/types/api'

export const dashboardApi = {
  summary(): Promise<DashboardSummary> {
    return http.get('/api/dashboard/summary').then((r) => r.data)
  },
  domains(limit = 20): Promise<DomainCount[]> {
    return http.get('/api/dashboard/domains', { params: { limit } }).then((r) => r.data)
  },
  recent(limit = 5): Promise<RecentGroup[]> {
    return http.get('/api/dashboard/recent', { params: { limit } }).then((r) => r.data)
  },
}

export const debugApi = {
  syncRuns(page = 1, pageSize = 20): Promise<PageResult<SyncRun>> {
    return http.get('/api/sync-runs', { params: { page, page_size: pageSize } }).then((r) => r.data)
  },
  rawRecord(id: number): Promise<RawRecord> {
    return http.get(`/api/raw-records/${id}`).then((r) => r.data)
  },
}
