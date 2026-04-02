import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { eventsApi } from '@/api/events'
import type { GCEvent, EventsQuery, PaginatedResponse } from '@/types'

export const useEventsStore = defineStore('events', () => {
  // State
  const events = ref<GCEvent[]>([])
  const selectedEventId = ref<string | null>(null)
  const totalCount = ref(0)
  const currentPage = ref(1)
  const pageSize = ref(100)
  const loading = ref(false)
  const error = ref<string | null>(null)

  // Current file filter
  const currentFileId = ref<string | null>(null)
  const timeRange = ref<{ start?: number; end?: number }>({})
  const eventTypeFilter = ref<string | null>(null)

  // Getters
  const selectedEvent = computed(() =>
    events.value.find(e => e.id === selectedEventId.value)
  )

  const totalPages = computed(() =>
    Math.ceil(totalCount.value / pageSize.value)
  )

  const hasNextPage = computed(() =>
    currentPage.value < totalPages.value
  )

  const hasPrevPage = computed(() =>
    currentPage.value > 1
  )

  const youngGCEvents = computed(() =>
    events.value.filter(e => e.eventType.includes('Young'))
  )

  const mixedGCEvents = computed(() =>
    events.value.filter(e => e.eventType.includes('Mixed'))
  )

  const fullGCEvents = computed(() =>
    events.value.filter(e =>
      e.eventType.includes('Full') || e.cause.includes('System')
    )
  )

  const longPauseEvents = computed(() =>
    events.value.filter(e => e.pause > 100) // > 100ms
  )

  // Actions
  const fetchEvents = async (query?: Partial<EventsQuery>) => {
    loading.value = true
    error.value = null

    const params: EventsQuery = {
      page: query?.page ?? currentPage.value,
      size: query?.size ?? pageSize.value,
      fileId: query?.fileId ?? currentFileId.value ?? undefined,
      startTime: query?.startTime ?? timeRange.value.start,
      endTime: query?.endTime ?? timeRange.value.end,
      eventType: query?.eventType ?? eventTypeFilter.value ?? undefined,
      sortBy: query?.sortBy ?? 'startTime',
      sortOrder: query?.sortOrder ?? 'desc',
    }

    try {
      const response: PaginatedResponse<GCEvent> = await eventsApi.list(params)
      events.value = response.data
      totalCount.value = response.total
      currentPage.value = response.page
      pageSize.value = response.size
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch events'
      throw e
    } finally {
      loading.value = false
    }
  }

  const fetchEvent = async (id: string) => {
    loading.value = true
    error.value = null

    try {
      const event = await eventsApi.get(id)
      const index = events.value.findIndex(e => e.id === id)
      if (index >= 0) {
        events.value[index] = event
      }
      return event
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch event'
      throw e
    } finally {
      loading.value = false
    }
  }

  const fetchLatestEvent = async (fileId: string) => {
    try {
      return await eventsApi.getLatest(fileId)
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch latest event'
      throw e
    }
  }

  const fetchLongPauseEvents = async (fileId: string, threshold?: number) => {
    try {
      return await eventsApi.getLongPause(fileId, threshold)
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch long pause events'
      throw e
    }
  }

  const addEvent = (event: GCEvent) => {
    // Add new event from WebSocket
    const exists = events.value.some(e => e.id === event.id)
    if (!exists) {
      // Add to beginning if sorting by time desc
      if (events.value.length === 0 || event.startTime > events.value[0]?.startTime) {
        events.value.unshift(event)
        totalCount.value++
      }
    }
  }

  const setPage = (page: number) => {
    currentPage.value = page
    return fetchEvents({ page })
  }

  const setPageSize = (size: number) => {
    pageSize.value = size
    currentPage.value = 1
    return fetchEvents({ size, page: 1 })
  }

  const setFileFilter = (fileId: string | null) => {
    currentFileId.value = fileId
    currentPage.value = 1
    return fetchEvents({ fileId: fileId ?? undefined, page: 1 })
  }

  const setTimeRange = (start?: number, end?: number) => {
    timeRange.value = { start, end }
    currentPage.value = 1
    return fetchEvents({ startTime: start, endTime: end, page: 1 })
  }

  const setEventTypeFilter = (type: string | null) => {
    eventTypeFilter.value = type
    currentPage.value = 1
    return fetchEvents({ eventType: type ?? undefined, page: 1 })
  }

  const selectEvent = (id: string | null) => {
    selectedEventId.value = id
  }

  const nextPage = () => {
    if (hasNextPage.value) {
      return setPage(currentPage.value + 1)
    }
  }

  const prevPage = () => {
    if (hasPrevPage.value) {
      return setPage(currentPage.value - 1)
    }
  }

  const reset = () => {
    events.value = []
    selectedEventId.value = null
    totalCount.value = 0
    currentPage.value = 1
    currentFileId.value = null
    timeRange.value = {}
    eventTypeFilter.value = null
    loading.value = false
    error.value = null
  }

  return {
    // State
    events,
    selectedEventId,
    totalCount,
    currentPage,
    pageSize,
    loading,
    error,
    currentFileId,
    timeRange,
    eventTypeFilter,

    // Getters
    selectedEvent,
    totalPages,
    hasNextPage,
    hasPrevPage,
    youngGCEvents,
    mixedGCEvents,
    fullGCEvents,
    longPauseEvents,

    // Actions
    fetchEvents,
    fetchEvent,
    fetchLatestEvent,
    fetchLongPauseEvents,
    addEvent,
    setPage,
    setPageSize,
    setFileFilter,
    setTimeRange,
    setEventTypeFilter,
    selectEvent,
    nextPage,
    prevPage,
    reset,
  }
})
