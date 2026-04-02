<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import type { GCEvent } from '@/types'
import { formatDuration, formatTimestamp, formatBytes } from '@/api/client'
import { getGCTypeColor } from '@/components/charts/utils'

interface Props {
  events: GCEvent[]
  loading?: boolean
  highlightEventIds?: Set<string>
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  highlightEventIds: () => new Set(),
})

const emit = defineEmits<{
  (e: 'event-click', event: GCEvent): void
  (e: 'page-change', page: number): void
  (e: 'size-change', size: number): void
  (e: 'sort-change', sort: { prop: string; order: 'asc' | 'desc' }): void
  (e: 'filter-change', filters: Record<string, string[]>): void
}>()

// Pagination
const currentPage = ref(1)
const pageSize = ref(50)
const pageSizeOptions = [25, 50, 100, 200, 500]

// Sorting
const sortProp = ref('startTime')
const sortOrder = ref<'asc' | 'desc'>('desc')

// Column visibility
const visibleColumns = ref({
  gcid: true,
  startTime: true,
  eventType: true,
  cause: true,
  pause: true,
  heapBefore: true,
  heapAfter: true,
  promotion: true,
  interval: true,
})

// Event type filter
const eventTypeFilter = ref<string[]>([])
const searchQuery = ref('')

// Get unique event types from data
const availableEventTypes = computed(() => {
  const types = new Set<string>()
  props.events.forEach(e => types.add(e.eventType))
  return Array.from(types).sort()
})

// Filter and sort events
const processedEvents = computed(() => {
  let result = [...props.events]

  // Apply search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(e =>
      e.eventType.toLowerCase().includes(query) ||
      e.cause?.toLowerCase().includes(query) ||
      e.gcid.toString().includes(query)
    )
  }

  // Apply event type filter
  if (eventTypeFilter.value.length > 0) {
    result = result.filter(e => eventTypeFilter.value.includes(e.eventType))
  }

  // Apply sorting
  result.sort((a, b) => {
    let aVal: number | string = 0
    let bVal: number | string = 0

    switch (sortProp.value) {
      case 'startTime':
        aVal = a.startTime
        bVal = b.startTime
        break
      case 'pause':
        aVal = a.pause || 0
        bVal = b.pause || 0
        break
      case 'gcid':
        aVal = a.gcid
        bVal = b.gcid
        break
      case 'heapAfter':
        aVal = a.memory?.heap?.usedAfter || 0
        bVal = b.memory?.heap?.usedAfter || 0
        break
      case 'promotion':
        aVal = a.promotion || 0
        bVal = b.promotion || 0
        break
      case 'interval':
        aVal = a.interval || 0
        bVal = b.interval || 0
        break
      default:
        aVal = a.startTime
        bVal = b.startTime
    }

    if (sortOrder.value === 'asc') {
      return aVal < bVal ? -1 : aVal > bVal ? 1 : 0
    }
    return aVal > bVal ? -1 : aVal < bVal ? 1 : 0
  })

  return result
})

// Paginated events
const paginatedEvents = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return processedEvents.value.slice(start, end)
})

const totalPages = computed(() =>
  Math.ceil(processedEvents.value.length / pageSize.value)
)

const totalCount = computed(() => processedEvents.value.length)

// Handle sort change
const handleSortChange = ({ prop, order }: { prop: string; order: string | null }) => {
  if (prop && order) {
    sortProp.value = prop
    sortOrder.value = order === 'ascending' ? 'asc' : 'desc'
    emit('sort-change', { prop, order: sortOrder.value })
  }
}

// Handle page change
const handlePageChange = (page: number) => {
  currentPage.value = page
  emit('page-change', page)
}

// Handle size change
const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
  emit('size-change', size)
}

// Handle row click
const handleRowClick = (event: GCEvent) => {
  emit('event-click', event)
}

// Check if row is highlighted
const isHighlighted = (event: GCEvent) => {
  return props.highlightEventIds.has(event.id) ||
         props.highlightEventIds.has(event.gcid.toString())
}

// Format helpers
const formatEventType = (type: string) => {
  // Convert camelCase to Title Case
  return type.replace(/([A-Z])/g, ' $1').replace(/^./, s => s.toUpperCase()).trim()
}

const getCauseDisplay = (cause: string) => {
  if (!cause) return '-'
  // Truncate long causes
  return cause.length > 30 ? cause.substring(0, 30) + '...' : cause
}

// Reset pagination when filters change
watch([eventTypeFilter, searchQuery], () => {
  currentPage.value = 1
})

// Expose methods for parent components
defineExpose({
  resetFilters: () => {
    eventTypeFilter.value = []
    searchQuery.value = ''
    currentPage.value = 1
  },
  highlightEvent: (gcid: number) => {
    const index = processedEvents.value.findIndex(e => e.gcid === gcid)
    if (index !== -1) {
      currentPage.value = Math.floor(index / pageSize.value) + 1
    }
  }
})
</script>

<template>
  <div class="gc-events-table">
    <!-- Toolbar -->
    <div class="table-toolbar">
      <div class="toolbar-left">
        <el-input
          v-model="searchQuery"
          placeholder="Search events..."
          clearable
          class="search-input"
        >
          <template #prefix>
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"/>
              <path d="m21 21-4.35-4.35"/>
            </svg>
          </template>
        </el-input>

        <el-select
          v-model="eventTypeFilter"
          multiple
          collapse-tags
          collapse-tags-tooltip
          placeholder="Filter by type"
          class="type-filter"
          clearable
        >
          <el-option
            v-for="type in availableEventTypes"
            :key="type"
            :label="formatEventType(type)"
            :value="type"
          />
        </el-select>
      </div>

      <div class="toolbar-right">
        <span class="count-badge">
          {{ totalCount.toLocaleString() }} events
        </span>

        <el-popover
          trigger="click"
          placement="bottom-end"
          :width="200"
        >
          <template #reference>
            <el-button class="column-config-btn" text>
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="3" y="3" width="7" height="7"/>
                <rect x="14" y="3" width="7" height="7"/>
                <rect x="14" y="14" width="7" height="7"/>
                <rect x="3" y="14" width="7" height="7"/>
              </svg>
              Columns
            </el-button>
          </template>
          <div class="column-config">
            <div class="config-title">Visible Columns</div>
            <el-checkbox v-model="visibleColumns.gcid">GC ID</el-checkbox>
            <el-checkbox v-model="visibleColumns.startTime">Time</el-checkbox>
            <el-checkbox v-model="visibleColumns.eventType">Type</el-checkbox>
            <el-checkbox v-model="visibleColumns.cause">Cause</el-checkbox>
            <el-checkbox v-model="visibleColumns.pause">Pause</el-checkbox>
            <el-checkbox v-model="visibleColumns.heapBefore">Heap Before</el-checkbox>
            <el-checkbox v-model="visibleColumns.heapAfter">Heap After</el-checkbox>
            <el-checkbox v-model="visibleColumns.promotion">Promotion</el-checkbox>
            <el-checkbox v-model="visibleColumns.interval">Interval</el-checkbox>
          </div>
        </el-popover>
      </div>
    </div>

    <!-- Table -->
    <div class="table-wrapper" v-loading="loading">
      <table class="events-data-table">
        <thead>
          <tr>
            <th v-if="visibleColumns.gcid" @click="handleSortChange({ prop: 'gcid', order: sortProp === 'gcid' ? (sortOrder === 'asc' ? 'descending' : 'ascending') : 'descending' })" :class="{ sorted: sortProp === 'gcid' }">
              <span class="th-content">
                GC ID
                <svg v-if="sortProp === 'gcid'" class="sort-icon" :class="{ asc: sortOrder === 'asc' }" width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M7 10l5-5 5 5H7z"/>
                </svg>
              </span>
            </th>
            <th v-if="visibleColumns.startTime" @click="handleSortChange({ prop: 'startTime', order: sortProp === 'startTime' ? (sortOrder === 'asc' ? 'descending' : 'ascending') : 'descending' })" :class="{ sorted: sortProp === 'startTime' }">
              <span class="th-content">
                Time
                <svg v-if="sortProp === 'startTime'" class="sort-icon" :class="{ asc: sortOrder === 'asc' }" width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M7 10l5-5 5 5H7z"/>
                </svg>
              </span>
            </th>
            <th v-if="visibleColumns.eventType">Type</th>
            <th v-if="visibleColumns.cause">Cause</th>
            <th v-if="visibleColumns.pause" @click="handleSortChange({ prop: 'pause', order: sortProp === 'pause' ? (sortOrder === 'asc' ? 'descending' : 'ascending') : 'descending' })" :class="{ sorted: sortProp === 'pause', 'align-right': true }">
              <span class="th-content">
                Pause
                <svg v-if="sortProp === 'pause'" class="sort-icon" :class="{ asc: sortOrder === 'asc' }" width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M7 10l5-5 5 5H7z"/>
                </svg>
              </span>
            </th>
            <th v-if="visibleColumns.heapBefore" class="align-right">Heap Before</th>
            <th v-if="visibleColumns.heapAfter" @click="handleSortChange({ prop: 'heapAfter', order: sortProp === 'heapAfter' ? (sortOrder === 'asc' ? 'descending' : 'ascending') : 'descending' })" :class="{ sorted: sortProp === 'heapAfter', 'align-right': true }">
              <span class="th-content">
                Heap After
                <svg v-if="sortProp === 'heapAfter'" class="sort-icon" :class="{ asc: sortOrder === 'asc' }" width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M7 10l5-5 5 5H7z"/>
                </svg>
              </span>
            </th>
            <th v-if="visibleColumns.promotion" @click="handleSortChange({ prop: 'promotion', order: sortProp === 'promotion' ? (sortOrder === 'asc' ? 'descending' : 'ascending') : 'descending' })" :class="{ sorted: sortProp === 'promotion', 'align-right': true }">
              <span class="th-content">
                Promotion
                <svg v-if="sortProp === 'promotion'" class="sort-icon" :class="{ asc: sortOrder === 'asc' }" width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M7 10l5-5 5 5H7z"/>
                </svg>
              </span>
            </th>
            <th v-if="visibleColumns.interval" @click="handleSortChange({ prop: 'interval', order: sortProp === 'interval' ? (sortOrder === 'asc' ? 'descending' : 'ascending') : 'descending' })" :class="{ sorted: sortProp === 'interval', 'align-right': true }">
              <span class="th-content">
                Interval
                <svg v-if="sortProp === 'interval'" class="sort-icon" :class="{ asc: sortOrder === 'asc' }" width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M7 10l5-5 5 5H7z"/>
                </svg>
              </span>
            </th>
            <th class="actions-col"></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="event in paginatedEvents"
            :key="event.id"
            :class="{ highlighted: isHighlighted(event) }"
            @click="handleRowClick(event)"
          >
            <td v-if="visibleColumns.gcid" class="mono">{{ event.gcid }}</td>
            <td v-if="visibleColumns.startTime" class="time-cell">
              {{ formatTimestamp(event.startTime) }}
            </td>
            <td v-if="visibleColumns.eventType">
              <span
                class="event-type-badge"
                :style="{ '--type-color': getGCTypeColor(event.eventType) }"
              >
                {{ formatEventType(event.eventType) }}
              </span>
            </td>
            <td v-if="visibleColumns.cause" class="cause-cell" :title="event.cause">
              {{ getCauseDisplay(event.cause) }}
            </td>
            <td v-if="visibleColumns.pause" class="align-right mono">
              <span :class="{ 'long-pause': event.pause > 100 }">
                {{ formatDuration(event.pause) }}
              </span>
            </td>
            <td v-if="visibleColumns.heapBefore" class="align-right mono">
              {{ event.memory?.heap?.usedBefore ? formatBytes(event.memory.heap.usedBefore) : '-' }}
            </td>
            <td v-if="visibleColumns.heapAfter" class="align-right mono">
              {{ event.memory?.heap?.usedAfter ? formatBytes(event.memory.heap.usedAfter) : '-' }}
            </td>
            <td v-if="visibleColumns.promotion" class="align-right mono">
              {{ event.promotion ? formatBytes(event.promotion) : '-' }}
            </td>
            <td v-if="visibleColumns.interval" class="align-right mono">
              {{ event.interval ? formatDuration(event.interval) : '-' }}
            </td>
            <td class="actions-col">
              <button class="action-btn" @click.stop="handleRowClick(event)">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/>
                  <circle cx="12" cy="12" r="3"/>
                </svg>
              </button>
            </td>
          </tr>
          <tr v-if="paginatedEvents.length === 0 && !loading">
            <td :colspan="Object.values(visibleColumns).filter(Boolean).length + 1" class="empty-row">
              <div class="empty-state">
                <svg width="48" height="48" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                  <path d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"/>
                </svg>
                <p>No events found</p>
                <span v-if="searchQuery || eventTypeFilter.length > 0">
                  Try adjusting your filters
                </span>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <div class="table-pagination" v-if="totalCount > 0">
      <div class="pagination-size">
        <span>Show</span>
        <select v-model="pageSize" @change="handleSizeChange(pageSize)">
          <option v-for="size in pageSizeOptions" :key="size" :value="size">{{ size }}</option>
        </select>
        <span>per page</span>
      </div>

      <div class="pagination-nav">
        <button
          class="page-btn"
          :disabled="currentPage === 1"
          @click="handlePageChange(currentPage - 1)"
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M15 18l-6-6 6-6"/>
          </svg>
        </button>

        <div class="page-numbers">
          <button
            v-for="page in [...Array(Math.min(5, totalPages)).keys()].map(i => i + 1)"
            :key="page"
            class="page-num"
            :class="{ active: page === currentPage }"
            @click="handlePageChange(page)"
          >
            {{ page }}
          </button>
          <span v-if="totalPages > 5" class="ellipsis">...</span>
          <button
            v-if="totalPages > 5"
            class="page-num"
            :class="{ active: totalPages === currentPage }"
            @click="handlePageChange(totalPages)"
          >
            {{ totalPages }}
          </button>
        </div>

        <button
          class="page-btn"
          :disabled="currentPage === totalPages"
          @click="handlePageChange(currentPage + 1)"
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M9 18l6-6-6-6"/>
          </svg>
        </button>
      </div>

      <div class="pagination-info">
        Showing {{ (currentPage - 1) * pageSize + 1 }}-{{ Math.min(currentPage * pageSize, totalCount) }} of {{ totalCount.toLocaleString() }}
      </div>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.gc-events-table {
  --table-border: var(--border-color, #e5e3df);
  --table-header-bg: var(--bg-tertiary, #f0eeea);
  --table-row-hover: var(--bg-tertiary, #f0eeea);
  --highlight-bg: rgba(13, 148, 136, 0.1);
  --highlight-border: var(--accent-primary, #0d9488);

  display: flex;
  flex-direction: column;
  height: 100%;
}

// Toolbar
.table-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--spacing-md, 16px);
  padding: var(--spacing-md, 16px);
  border-bottom: 1px solid var(--table-border);
  background: var(--bg-secondary, #fff);
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: var(--spacing-md, 16px);
}

.search-input {
  width: 240px;

  :deep(input) {
    border-radius: var(--radius-md, 8px);
    background: var(--bg-tertiary, #f0eeea);
    border: none;

    &:focus {
      background: var(--bg-secondary, #fff);
      box-shadow: 0 0 0 2px var(--accent-primary, #0d9488);
    }
  }
}

.type-filter {
  width: 200px;

  :deep(.el-input__wrapper) {
    border-radius: var(--radius-md, 8px);
    background: var(--bg-tertiary, #f0eeea);
    box-shadow: none;

    &:hover, &.is-focus {
      box-shadow: 0 0 0 2px var(--accent-primary, #0d9488);
    }
  }
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: var(--spacing-md, 16px);
}

.count-badge {
  font-size: var(--text-sm, 14px);
  color: var(--text-secondary, #5c5c5c);
  font-weight: 500;
}

.column-config-btn {
  display: flex;
  align-items: center;
  gap: var(--spacing-xs, 4px);
  font-size: var(--text-sm, 14px);
  color: var(--text-secondary, #5c5c5c);

  &:hover {
    color: var(--accent-primary, #0d9488);
  }
}

.column-config {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm, 8px);

  .config-title {
    font-size: var(--text-xs, 12px);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--text-muted, #8a8a8a);
    padding-bottom: var(--spacing-sm, 8px);
    border-bottom: 1px solid var(--border-color, #e5e3df);
    margin-bottom: var(--spacing-xs, 4px);
  }

  :deep(.el-checkbox) {
    margin-right: 0;

    .el-checkbox__label {
      font-size: var(--text-sm, 14px);
      color: var(--text-primary, #1a1a1a);
    }
  }
}

// Table
.table-wrapper {
  flex: 1;
  overflow: auto;
  background: var(--bg-secondary, #fff);
}

.events-data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--text-sm, 14px);

  th, td {
    padding: var(--spacing-sm, 8px) var(--spacing-md, 16px);
    text-align: left;
    border-bottom: 1px solid var(--table-border);
    white-space: nowrap;

    &.align-right {
      text-align: right;
    }
  }

  th {
    background: var(--table-header-bg);
    font-weight: 600;
    color: var(--text-secondary, #5c5c5c);
    text-transform: uppercase;
    font-size: var(--text-xs, 12px);
    letter-spacing: 0.03em;
    position: sticky;
    top: 0;
    z-index: 10;
    cursor: pointer;
    user-select: none;
    transition: background 0.15s ease;

    &:hover {
      background: var(--bg-tertiary, #f0eeea);
    }

    &.sorted {
      color: var(--accent-primary, #0d9488);
    }
  }

  .th-content {
    display: inline-flex;
    align-items: center;
    gap: var(--spacing-xs, 4px);
  }

  .sort-icon {
    transition: transform 0.15s ease;

    &.asc {
      transform: rotate(180deg);
    }
  }

  tbody tr {
    cursor: pointer;
    transition: background 0.15s ease;

    &:hover {
      background: var(--table-row-hover);
    }

    &.highlighted {
      background: var(--highlight-bg);
      border-left: 3px solid var(--highlight-border);
      animation: highlight-pulse 2s ease-in-out;

      @keyframes highlight-pulse {
        0%, 100% { background: var(--highlight-bg); }
        50% { background: rgba(13, 148, 136, 0.2); }
      }
    }
  }

  td {
    color: var(--text-primary, #1a1a1a);
  }
}

.mono {
  font-family: var(--font-mono, 'IBM Plex Mono', monospace);
  font-size: var(--text-xs, 12px);
}

.time-cell {
  color: var(--text-secondary, #5c5c5c);
}

.event-type-badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: var(--radius-sm, 4px);
  background: color-mix(in srgb, var(--type-color) 15%, transparent);
  color: var(--type-color);
  font-weight: 500;
  font-size: var(--text-xs, 12px);
}

.cause-cell {
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--text-secondary, #5c5c5c);
}

.long-pause {
  color: var(--error, #dc2626);
  font-weight: 600;
}

.actions-col {
  width: 48px;
  padding: var(--spacing-xs, 4px);
}

.action-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: none;
  background: transparent;
  border-radius: var(--radius-sm, 4px);
  color: var(--text-muted, #8a8a8a);
  cursor: pointer;
  transition: all 0.15s ease;

  &:hover {
    background: var(--bg-tertiary, #f0eeea);
    color: var(--accent-primary, #0d9488);
  }
}

.empty-row {
  padding: var(--spacing-2xl, 48px);
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--spacing-sm, 8px);
  color: var(--text-muted, #8a8a8a);

  svg {
    opacity: 0.5;
  }

  p {
    margin: 0;
    font-weight: 500;
  }

  span {
    font-size: var(--text-sm, 14px);
  }
}

// Pagination
.table-pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--spacing-md, 16px);
  border-top: 1px solid var(--table-border);
  background: var(--bg-secondary, #fff);
}

.pagination-size {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm, 8px);
  font-size: var(--text-sm, 14px);
  color: var(--text-secondary, #5c5c5c);

  select {
    padding: var(--spacing-xs, 4px) var(--spacing-sm, 8px);
    border: 1px solid var(--border-color, #e5e3df);
    border-radius: var(--radius-sm, 4px);
    background: var(--bg-secondary, #fff);
    font-size: var(--text-sm, 14px);
    cursor: pointer;

    &:focus {
      outline: none;
      border-color: var(--accent-primary, #0d9488);
    }
  }
}

.pagination-nav {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm, 8px);
}

.page-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border: 1px solid var(--border-color, #e5e3df);
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-sm, 4px);
  color: var(--text-primary, #1a1a1a);
  cursor: pointer;
  transition: all 0.15s ease;

  &:hover:not(:disabled) {
    border-color: var(--accent-primary, #0d9488);
    color: var(--accent-primary, #0d9488);
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
}

.page-numbers {
  display: flex;
  align-items: center;
  gap: var(--spacing-xs, 4px);
}

.page-num {
  display: flex;
  align-items: center;
  justify-content: center;
  min-width: 32px;
  height: 32px;
  padding: 0 var(--spacing-sm, 8px);
  border: 1px solid transparent;
  background: transparent;
  border-radius: var(--radius-sm, 4px);
  font-size: var(--text-sm, 14px);
  color: var(--text-secondary, #5c5c5c);
  cursor: pointer;
  transition: all 0.15s ease;

  &:hover {
    background: var(--bg-tertiary, #f0eeea);
  }

  &.active {
    background: var(--accent-primary, #0d9488);
    color: white;
    font-weight: 600;
  }
}

.ellipsis {
  color: var(--text-muted, #8a8a8a);
  padding: 0 var(--spacing-xs, 4px);
}

.pagination-info {
  font-size: var(--text-sm, 14px);
  color: var(--text-secondary, #5c5c5c);
}

// Responsive
@media (max-width: 900px) {
  .table-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .toolbar-left, .toolbar-right {
    width: 100%;
  }

  .search-input {
    width: 100%;
  }

  .type-filter {
    flex: 1;
  }

  .table-pagination {
    flex-direction: column;
    gap: var(--spacing-md, 16px);
  }
}
</style>
