<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useEventsStore } from '@/stores/events'
import { formatDuration, formatTimestamp, formatBytes } from '@/api/client'
import type { GCEvent } from '@/types'

const route = useRoute()
const router = useRouter()
const eventsStore = useEventsStore()

const fileId = computed(() => route.params.id as string)

const events = computed(() => eventsStore.events)
const loading = computed(() => eventsStore.loading)
const totalCount = computed(() => eventsStore.totalCount)
const currentPage = computed(() => eventsStore.currentPage)
const pageSize = computed(() => eventsStore.pageSize)

const eventTypeFilter = ref('')
const timeRangeStart = ref<number | undefined>()
const timeRangeEnd = ref<number | undefined>()

onMounted(async () => {
  if (fileId.value) {
    await eventsStore.setFileFilter(fileId.value)
  }
})

watch(fileId, async (newId) => {
  if (newId) {
    await eventsStore.setFileFilter(newId)
  }
})

const handlePageChange = (page: number) => {
  eventsStore.setPage(page)
}

const handleSizeChange = (size: number) => {
  eventsStore.setPageSize(size)
}

const handleFilterChange = () => {
  eventsStore.setEventTypeFilter(eventTypeFilter.value || null)
  if (timeRangeStart.value || timeRangeEnd.value) {
    eventsStore.setTimeRange(timeRangeStart.value, timeRangeEnd.value)
  }
}

const viewEvent = (event: GCEvent) => {
  console.log('View event:', event.id)
}

const formatEventType = (type: string) => {
  return type.replace(/([A-Z])/g, ' $1').trim()
}

const getEventColor = (type: string) => {
  if (type.includes('Young')) return 'var(--success)'
  if (type.includes('Mixed')) return 'var(--warning)'
  if (type.includes('Full')) return 'var(--error)'
  return 'var(--info)'
}
</script>

<template>
  <div class="events-page">
    <div class="page-header">
      <div class="header-info">
        <h1>GC Events</h1>
        <p class="subtitle">{{ totalCount }} total events</p>
      </div>
      <el-button @click="router.push(`/files/${fileId}`)">
        Back to File
      </el-button>
    </div>

    <div class="filters">
      <el-input
        v-model="eventTypeFilter"
        placeholder="Filter by event type"
        clearable
        style="width: 200px"
        @change="handleFilterChange"
      />
    </div>

    <div v-if="loading && events.length === 0" class="loading-state">
      Loading events...
    </div>

    <div v-else-if="events.length === 0" class="empty-state">
      <p>No events found</p>
    </div>

    <template v-else>
      <div class="events-table">
        <el-table :data="events" style="width: 100%">
          <el-table-column label="GC ID" prop="gcid" width="100" />

          <el-table-column label="Time" width="180">
            <template #default="{ row }">
              {{ formatTimestamp(row.startTime) }}
            </template>
          </el-table-column>

          <el-table-column label="Type" min-width="200">
            <template #default="{ row }">
              <span
                class="event-type"
                :style="{ color: getEventColor(row.eventType) }"
              >
                {{ formatEventType(row.eventType) }}
              </span>
            </template>
          </el-table-column>

          <el-table-column label="Cause" min-width="150">
            <template #default="{ row }">
              {{ row.cause }}
            </template>
          </el-table-column>

          <el-table-column label="Pause" width="100" align="right">
            <template #default="{ row }">
              {{ formatDuration(row.pause) }}
            </template>
          </el-table-column>

          <el-table-column label="Heap Before" width="120" align="right">
            <template #default="{ row }">
              {{ row.memory?.heap?.usedBefore ? formatBytes(row.memory.heap.usedBefore) : '-' }}
            </template>
          </el-table-column>

          <el-table-column label="Heap After" width="120" align="right">
            <template #default="{ row }">
              {{ row.memory?.heap?.usedAfter ? formatBytes(row.memory.heap.usedAfter) : '-' }}
            </template>
          </el-table-column>

          <el-table-column label="Actions" width="100" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="viewEvent(row)">
                View
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div class="pagination">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :total="totalCount"
          :page-sizes="[50, 100, 200, 500]"
          layout="total, sizes, prev, pager, next"
          @current-change="handlePageChange"
          @size-change="handleSizeChange"
        />
      </div>
    </template>
  </div>
</template>

<style lang="scss" scoped>
.events-page {
  max-width: 1400px;
  margin: 0 auto;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: var(--spacing-lg);

  h1 {
    font-size: var(--text-2xl);
    font-weight: 700;
    margin: 0 0 var(--spacing-xs);
  }

  .subtitle {
    color: var(--text-secondary);
    margin: 0;
  }
}

.filters {
  margin-bottom: var(--spacing-lg);
  display: flex;
  gap: var(--spacing-md);
}

.loading-state,
.empty-state {
  padding: var(--spacing-2xl);
  text-align: center;
  color: var(--text-muted);
  background: var(--bg-secondary);
  border-radius: var(--radius-lg);
  border: 1px solid var(--border-color);
}

.events-table {
  background: var(--bg-secondary);
  border-radius: var(--radius-lg);
  border: 1px solid var(--border-color);
  overflow: hidden;
}

.event-type {
  font-weight: 500;
}

.pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: var(--spacing-lg);
}
</style>
