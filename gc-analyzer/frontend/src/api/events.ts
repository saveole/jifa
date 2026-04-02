import { api } from './client'
import type { GCEvent, EventsQuery, PaginatedResponse } from '@/types'

export const eventsApi = {
  list: (params: EventsQuery) =>
    api.get<PaginatedResponse<GCEvent>>('/events', { params }),

  get: (id: string) =>
    api.get<GCEvent>(`/events/${id}`),

  getLatest: (fileId: string) =>
    api.get<GCEvent>(`/events/latest`, { params: { file_id: fileId } }),

  count: (fileId: string) =>
    api.get<{ count: number }>('/events/count', { params: { file_id: fileId } }),

  getLongPause: (fileId: string, threshold?: number) =>
    api.get<GCEvent[]>('/events/long-pause', {
      params: { file_id: fileId, threshold }
    }),
}
