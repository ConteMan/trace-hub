import http from './http'
import type { Settings, SettingsResponse } from '@/types/api'

export const settingsApi = {
  get(): Promise<SettingsResponse> {
    return http.get('/api/settings').then((r) => r.data)
  },
  update(payload: Partial<Settings>): Promise<SettingsResponse> {
    return http.patch('/api/settings', payload).then((r) => r.data)
  },
}
