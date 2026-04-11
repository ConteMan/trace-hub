import http from './http'
import type { Source } from '@/types/api'

export const sourcesApi = {
  list(): Promise<Source[]> {
    return http.get('/api/sources').then((r) => r.data)
  },
  create(payload: Partial<Source>): Promise<Source> {
    return http.post('/api/sources', payload).then((r) => r.data)
  },
  update(id: number, payload: Partial<Source>): Promise<Source> {
    return http.patch(`/api/sources/${id}`, payload).then((r) => r.data)
  },
  delete(id: number): Promise<void> {
    return http.delete(`/api/sources/${id}`).then(() => undefined)
  },
  triggerSync(id: number): Promise<void> {
    return http.post(`/api/sources/${id}/sync`).then(() => undefined)
  },
}
