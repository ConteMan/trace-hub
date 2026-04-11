import http from './http'
import type { Event, PageResult, EventFilter } from '@/types/api'

export const eventsApi = {
  list(filter: EventFilter = {}): Promise<PageResult<Event>> {
    return http.get('/api/events', { params: filter }).then((r) => r.data)
  },
  get(id: number): Promise<Event> {
    return http.get(`/api/events/${id}`).then((r) => r.data)
  },
}
