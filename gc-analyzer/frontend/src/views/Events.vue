<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useEventsStore } from '@/stores/events'
import { useStatisticsStore } from '@/stores/statistics'
import type { GCEvent } from '@/types'
import GCEventsTable from '@/components/events/GCEventsTable.vue'
import EventDetailModal from '@/components/events/EventDetailModal.vue'
import DiagnosticResults from '@/components/events/DiagnosticResults.vue'
import GCTimelineChart from '@/components/charts/GCTimelineChart.vue'

const route = useRoute()
const router = useRouter()
const eventsStore = useEventsStore()
const statisticsStore = useStatisticsStore()

const fileId = computed(() => route.params.id as string)

// View state
const activeView = ref<'table' | 'diagnosis'>('table')
const selectedEvent = ref<GCEvent | null>(null)
const showEventModal = ref(false)
const highlightEventIds = ref<Set<string>>(new Set())
const timelineTimeRange = ref<{ start: number; end: number } | null>(null)

// Computed
const events = computed(() => eventsStore.events)
const loading = computed(() => eventsStore.loading)
const totalCount = computed(() => eventsStore.totalCount)
const diagnosis = computed(() => {
  if (!fileId.value) return null
  return statisticsStore.getDiagnosis(fileId.value) ?? null
})

// Table ref for programmatic control
const eventsTableRef = ref<InstanceType<typeof GCEventsTable> | null>(null)

// Timeline ref for programmatic control
const timelineRef = ref<InstanceType<typeof GCTimelineChart> | null>(null)

onMounted(async () => {
  if (fileId.value) {
    await loadData()
  }
})

watch(fileId, async (newId) => {
  if (newId) {
    await loadData()
  }
})

const loadData = async () => {
  if (!fileId.value) return

  await eventsStore.setFileFilter(fileId.value)
  await statisticsStore.fetchDiagnosis(fileId.value)
}

// Handle event click - show detail modal
const handleEventClick = (event: GCEvent) => {
  selectedEvent.value = event
  showEventModal.value = true
}

// Close event modal
const closeEventModal = () => {
  showEventModal.value = false
}

// Jump to timeline for event
const jumpToTimeline = (event: GCEvent) => {
  // Set time range around the event (±30 seconds)
  const padding = 30000
  timelineTimeRange.value = {
    start: event.startTime - padding,
    end: event.startTime + padding
  }

  // Highlight the specific event
  highlightEventIds.value = new Set([event.id])

  // Switch to table view to see highlighted event
  activeView.value = 'table'

  // Tell table to navigate to the event
  if (eventsTableRef.value && 'highlightEvent' in eventsTableRef.value) {
    eventsTableRef.value.highlightEvent(event.gcid)
  }
}

// Jump to events from diagnosis
const jumpToEvents = (gcids: number[]) => {
  // Set highlighted events
  const ids = gcids.map(gcid => {
    const event = events.value.find(e => e.gcid === gcid)
    return event?.id
  }).filter(Boolean) as string[]

  highlightEventIds.value = new Set(ids)

  // Switch to table view
  activeView.value = 'table'

  // Navigate to first event
  if (gcids.length > 0 && eventsTableRef.value && 'highlightEvent' in eventsTableRef.value) {
    eventsTableRef.value.highlightEvent(gcids[0])
  }
}

// Jump to timeline from diagnosis
const jumpToTimelineRange = (timeRange: { start: number; end: number }) => {
  timelineTimeRange.value = timeRange

  // Find events in this time range and highlight them
  const eventsInRange = events.value.filter(e =>
    e.startTime >= timeRange.start && e.startTime <= timeRange.end
  )
  highlightEventIds.value = new Set(eventsInRange.map(e => e.id))

  // Switch to table view
  activeView.value = 'table'
}

// Clear highlights
const clearHighlights = () => {
  highlightEventIds.value = new Set()
  timelineTimeRange.value = null
}

// Page navigation
const handlePageChange = (page: number) => {
  eventsStore.setPage(page)
}

const handleSizeChange = (size: number) => {
  eventsStore.setPageSize(size)
}

const handleSortChange = (sort: { prop: string; order: 'asc' | 'desc' }) => {
  eventsStore.fetchEvents({ sortBy: sort.prop, sortOrder: sort.order })
}

const handleFilterChange = (filters: Record<string, string[]>) => {
  if (filters.eventType?.length) {
    eventsStore.setEventTypeFilter(filters.eventType[0])
  } else {
    eventsStore.setEventTypeFilter(null)
  }
}
</script>

<template>
  <div class="events-page">
    <!-- Page Header -->
    <header class="page-header">
      <div class="header-left">
        <button class="back-btn" @click="router.push(`/files/${fileId}`)">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M19 12H5M12 19l-7-7 7-7"/>
          </svg>
        </button>
        <div class="header-info">
          <h1>GC Events</h1>
          <p class="subtitle">
            {{ totalCount.toLocaleString() }} events
            <span v-if="highlightEventIds.size > 0" class="highlight-indicator">
              · {{ highlightEventIds.size }} highlighted
              <button class="clear-btn" @click="clearHighlights">Clear</button>
            </span>
          </p>
        </div>
      </div>

      <div class="header-right">
        <div class="view-toggle">
          <button
            :class="{ active: activeView === 'table' }"
            @click="activeView = 'table'"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="3" y="3" width="18" height="18" rx="2"/>
              <path d="M3 9h18M9 21V9"/>
            </svg>
            Events
          </button>
          <button
            :class="{ active: activeView === 'diagnosis' }"
            @click="activeView = 'diagnosis'"
          >
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/>
            </svg>
            Diagnosis
          </button>
        </div>
      </div>
    </header>

    <!-- Timeline Section -->
    <section class="timeline-section">
      <GCTimelineChart
        ref="timelineRef"
        :events="events"
        :loading="loading"
        :time-range="timelineTimeRange"
        :highlight-event-ids="highlightEventIds"
        @event-click="handleEventClick"
      />
    </section>

    <!-- Main Content -->
    <div class="content-area">
      <!-- Events Table View -->
      <Transition name="fade" mode="out-in">
        <div v-if="activeView === 'table'" key="table" class="table-container">
          <GCEventsTable
            ref="eventsTableRef"
            :events="events"
            :loading="loading"
            :highlight-event-ids="highlightEventIds"
            @event-click="handleEventClick"
            @page-change="handlePageChange"
            @size-change="handleSizeChange"
            @sort-change="handleSortChange"
            @filter-change="handleFilterChange"
          />
        </div>

        <!-- Diagnosis View -->
        <div v-else key="diagnosis" class="diagnosis-container">
          <DiagnosticResults
            :diagnosis="diagnosis"
            :loading="statisticsStore.loading"
            @jump-to-events="jumpToEvents"
            @jump-to-timeline="jumpToTimelineRange"
          />
        </div>
      </Transition>
    </div>

    <!-- Event Detail Modal -->
    <EventDetailModal
      :event="selectedEvent"
      :visible="showEventModal"
      @close="closeEventModal"
      @jump-to-timeline="jumpToTimeline"
    />
  </div>
</template>

<style lang="scss" scoped>
.events-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  max-width: 1600px;
  margin: 0 auto;
  padding: var(--spacing-lg, 24px);
  gap: var(--spacing-lg, 24px);
}

// Page Header
.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--spacing-lg, 24px);
}

.header-left {
  display: flex;
  align-items: flex-start;
  gap: var(--spacing-md, 16px);
}

.back-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border: 1px solid var(--border-color, #e5e3df);
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-md, 8px);
  color: var(--text-secondary, #5c5c5c);
  cursor: pointer;
  transition: all 0.15s ease;

  &:hover {
    border-color: var(--accent-primary, #0d9488);
    color: var(--accent-primary, #0d9488);
  }
}

.header-info {
  h1 {
    font-size: var(--text-2xl, 28px);
    font-weight: 700;
    margin: 0 0 var(--spacing-xs, 4px);
    letter-spacing: -0.02em;
    color: var(--text-primary, #1a1a1a);
  }

  .subtitle {
    margin: 0;
    font-size: var(--text-sm, 14px);
    color: var(--text-secondary, #5c5c5c);
  }
}

.highlight-indicator {
  color: var(--accent-primary, #0d9488);
  font-weight: 500;
}

.clear-btn {
  display: inline;
  padding: 0;
  border: none;
  background: none;
  color: var(--text-muted, #8a8a8a);
  font-size: var(--text-xs, 12px);
  cursor: pointer;
  margin-left: var(--spacing-xs, 4px);

  &:hover {
    color: var(--text-secondary, #5c5c5c);
    text-decoration: underline;
  }
}

.header-right {
  display: flex;
  align-items: center;
  gap: var(--spacing-md, 16px);
}

.view-toggle {
  display: flex;
  background: var(--bg-tertiary, #f5f5f5);
  border-radius: var(--radius-md, 8px);
  padding: 3px;

  button {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs, 6px);
    padding: 8px 16px;
    border: none;
    background: transparent;
    border-radius: var(--radius-sm, 6px);
    font-size: var(--text-sm, 14px);
    font-weight: 500;
    color: var(--text-secondary, #5c5c5c);
    cursor: pointer;
    transition: all 0.15s ease;

    &:hover {
      color: var(--text-primary, #1a1a1a);
    }

    &.active {
      background: var(--bg-secondary, #fff);
      color: var(--accent-primary, #0d9488);
      box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
    }
  }
}

// Timeline Section
.timeline-section {
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-lg, 12px);
  border: 1px solid var(--border-color, #e5e3df);
  padding: var(--spacing-md, 16px);
  min-height: 200px;
}

// Content Area
.content-area {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.table-container,
.diagnosis-container {
  height: 100%;
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-lg, 12px);
  border: 1px solid var(--border-color, #e5e3df);
  overflow: hidden;
}

.diagnosis-container {
  padding: var(--spacing-lg, 24px);
  overflow: auto;
}

// Transitions
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

// Responsive
@media (max-width: 768px) {
  .events-page {
    padding: var(--spacing-md, 16px);
    gap: var(--spacing-md, 16px);
  }

  .page-header {
    flex-direction: column;
    gap: var(--spacing-md, 16px);
  }

  .header-right {
    width: 100%;

    .view-toggle {
      flex: 1;

      button {
        flex: 1;
        justify-content: center;
      }
    }
  }
}
</style>
