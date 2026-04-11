import http from './http'
import type { Source, SourceConfigValidationResult, SourceDescriptor } from '@/types/api'

export const sourcesApi = {
  list(): Promise<Source[]> {
    return http.get('/api/sources').then((r) => r.data)
  },
  listDescriptors(): Promise<SourceDescriptor[]> {
    return http.get('/api/source-descriptors').then((r) => r.data)
  },
  getDescriptor(type: string): Promise<SourceDescriptor> {
    return http.get(`/api/source-descriptors/${type}`).then((r) => r.data)
  },
  validateDescriptor(type: string, config_json: string): Promise<SourceConfigValidationResult> {
    return http.post(`/api/source-descriptors/${type}/validate`, { config_json }).then((r) => r.data)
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
