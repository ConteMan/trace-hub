import http from './http'
import type { Event, PageResult, EventFilter, EventDetail, EventCalendarDay } from '@/types/api'

export const eventsApi = {
  list(filter: EventFilter = {}): Promise<PageResult<Event>> {
    return http.get('/api/events', { params: filter }).then((r) => r.data)
  },
  calendar(filter: EventFilter = {}): Promise<EventCalendarDay[]> {
    return http.get('/api/events/calendar', { params: filter }).then((r) => r.data)
  },
  get(id: number): Promise<Event> {
    return http.get(`/api/events/${id}`).then((r) => r.data)
  },
  detail(id: number): Promise<EventDetail> {
    return http.get(`/api/events/${id}/detail`).then((r) => r.data)
  },
}
