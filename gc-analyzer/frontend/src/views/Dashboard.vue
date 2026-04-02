<script setup lang="ts">
import { onMounted, computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  Folder as ElIconFolder,
  Timer as ElIconTimer,
  TrendCharts as ElIconTrendCharts,
  DataAnalysis as ElIconDataAnalysis,
} from '@element-plus/icons-vue'
import { useFilesStore } from '@/stores/files'
import { useStatisticsStore } from '@/stores/statistics'
import { useEventsStore } from '@/stores/events'
import { formatBytes } from '@/api/client'
import { useFileRealTime, generateMockEvents } from '@/composables/useChartUtils'
import OverviewCards from '@/components/charts/OverviewCards.vue'
import GCTimelineChart from '@/components/charts/GCTimelineChart.vue'
import PauseDistributionChart from '@/components/charts/PauseDistributionChart.vue'
import MemoryTrendChart from '@/components/charts/MemoryTrendChart.vue'
import type { GCEvent, File } from '@/types'

const router = useRouter()
const filesStore = useFilesStore()
const statisticsStore = useStatisticsStore()
const eventsStore = useEventsStore()

const files = computed(() => filesStore.files)

// Selected file for analysis
const selectedFileId = ref<string | null>(null)
const useMockData = ref(true) // Toggle for testing with mock data

// Mock events for testing
const mockEvents = ref<GCEvent[]>([])

// Real-time monitoring
const fileRealTime = computed(() => useFileRealTime(selectedFileId.value))

// Get current statistics and diagnosis
const currentModel = computed(() =>
  selectedFileId.value ? statisticsStore.getModel(selectedFileId.value) : null
)

const currentDiagnosis = computed(() =>
  selectedFileId.value ? statisticsStore.getDiagnosis(selectedFileId.value) : null
)

// Events for charts
const chartEvents = computed(() => {
  if (useMockData.value) {
    return mockEvents.value
  }
  if (selectedFileId.value) {
    return eventsStore.events
  }
  return []
})

onMounted(async () => {
  await filesStore.fetchFiles()

  // Generate mock data for testing
  if (useMockData.value) {
    mockEvents.value = generateMockEvents(200)
  }
})

// Watch for file selection changes
watch(selectedFileId, async (newFileId) => {
  if (newFileId && !useMockData.value) {
    // Fetch statistics and diagnosis for selected file
    await statisticsStore.fetchStatistics(newFileId)
    await statisticsStore.fetchDiagnosis(newFileId)
    await eventsStore.setFileFilter(newFileId)
    await eventsStore.fetchEvents()

    // Start real-time monitoring
    await fileRealTime.value.startMonitoring()
  }
})

const navigateToFiles = () => {
  router.push('/files')
}

const selectFile = (file: File) => {
  selectedFileId.value = file.id
}

const toggleMockData = () => {
  useMockData.value = !useMockData.value
  if (useMockData.value) {
    mockEvents.value = generateMockEvents(200)
    fileRealTime.value.stopMonitoring()
  }
}
</script>

<template>
  <div class="dashboard">
    <div class="dashboard-header">
      <div class="header-content">
        <h1>Dashboard</h1>
        <p class="subtitle">Monitor and analyze your GC logs</p>
      </div>
      <div class="header-actions">
        <el-switch
          v-model="useMockData"
          active-text="Mock Data"
          inactive-text="Live Data"
          @change="toggleMockData"
        />
        <el-button type="primary" @click="navigateToFiles">
          <el-icon><el-icon-plus /></el-icon>
          Add File
        </el-button>
      </div>
    </div>

    <!-- Overview Cards -->
    <OverviewCards
      :model="currentModel"
      :diagnosis="currentDiagnosis"
      :loading="statisticsStore.loading"
    />

    <!-- Charts Grid -->
    <div class="charts-grid">
      <!-- GC Timeline Chart -->
      <section class="chart-section">
        <div class="section-header">
          <h2>
            <el-icon><el-icon-data-analysis /></el-icon>
            GC Timeline
          </h2>
          <el-tag v-if="fileRealTime.status.value === 'connected'" type="success" size="small">
            Live
          </el-tag>
        </div>
        <GCTimelineChart
          :events="chartEvents"
          :loading="statisticsStore.loading"
        />
      </section>

      <!-- Pause Distribution Chart -->
      <section class="chart-section">
        <div class="section-header">
          <h2>
            <el-icon><el-icon-timer /></el-icon>
            Pause Distribution
          </h2>
        </div>
        <PauseDistributionChart
          :events="chartEvents"
          :loading="statisticsStore.loading"
        />
      </section>

      <!-- Memory Trend Chart -->
      <section class="chart-section full-width">
        <div class="section-header">
          <h2>
            <el-icon><el-icon-trend-charts /></el-icon>
            Memory Trend
          </h2>
        </div>
        <MemoryTrendChart
          :events="chartEvents"
          :loading="statisticsStore.loading"
        />
      </section>
    </div>

    <!-- File List Section -->
    <div class="content-grid">
      <section class="section files-section">
        <div class="section-header">
          <h2>Recent Files</h2>
          <el-button text @click="navigateToFiles">View All</el-button>
        </div>

        <div v-if="filesStore.loading" class="loading-state">
          Loading files...
        </div>

        <div v-else-if="files.length === 0" class="empty-state">
          <el-icon :size="48"><el-icon-folder /></el-icon>
          <h3>No files yet</h3>
          <p>Upload or add a GC log file to start monitoring</p>
          <el-button type="primary" @click="navigateToFiles">
            Add Your First File
          </el-button>
        </div>

        <div v-else class="files-list">
          <div
            v-for="file in files.slice(0, 5)"
            :key="file.id"
            class="file-card"
            :class="{ selected: selectedFileId === file.id }"
            @click="selectFile(file)"
          >
            <div class="file-header">
              <span class="file-name">{{ file.name }}</span>
              <el-tag :type="file.status === 'active' ? 'success' : 'info'" size="small">
                {{ file.status }}
              </el-tag>
            </div>
            <div class="file-meta">
              <span>{{ formatBytes(file.size) }}</span>
              <span>·</span>
              <span>{{ file.metadata?.collectorType || 'Unknown' }}</span>
            </div>
          </div>
        </div>
      </section>

      <section class="section info-section">
        <h2>Quick Guide</h2>
        <div class="guide-content">
          <div class="guide-item">
            <h4>1. Add a File</h4>
            <p>Upload a GC log file or specify a path to monitor</p>
          </div>
          <div class="guide-item">
            <h4>2. Monitor in Real-time</h4>
            <p>Watch GC events as they happen with live updates</p>
          </div>
          <div class="guide-item">
            <h4>3. Analyze & Diagnose</h4>
            <p>View statistics, trends, and get performance suggestions</p>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.dashboard {
  max-width: 1400px;
  margin: 0 auto;
}

.dashboard-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: var(--spacing-xl, 24px);

  h1 {
    font-size: var(--text-3xl, 30px);
    font-weight: 700;
    margin: 0 0 var(--spacing-xs, 4px);
    letter-spacing: -0.02em;
  }

  .subtitle {
    color: var(--text-secondary, #666);
    margin: 0;
  }
}

.header-actions {
  display: flex;
  align-items: center;
  gap: var(--spacing-md, 16px);
}

.charts-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: var(--spacing-lg, 24px);
  margin-bottom: var(--spacing-xl, 24px);

  @media (max-width: 900px) {
    grid-template-columns: 1fr;
  }
}

.chart-section {
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-lg, 8px);
  border: 1px solid var(--border-color, #e5e7eb);
  padding: var(--spacing-lg, 20px);

  &.full-width {
    grid-column: 1 / -1;
  }
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--spacing-md, 16px);

  h2 {
    font-size: var(--text-lg, 18px);
    font-weight: 600;
    margin: 0;
    display: flex;
    align-items: center;
    gap: var(--spacing-sm, 8px);
  }
}

.content-grid {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: var(--spacing-lg, 24px);

  @media (max-width: 900px) {
    grid-template-columns: 1fr;
  }
}

.section {
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-lg, 8px);
  border: 1px solid var(--border-color, #e5e7eb);
  padding: var(--spacing-lg, 20px);
}

.loading-state {
  padding: var(--spacing-xl, 32px);
  text-align: center;
  color: var(--text-muted, #999);
}

.empty-state {
  padding: var(--spacing-2xl, 48px);
  text-align: center;

  .el-icon {
    color: var(--text-muted, #999);
    margin-bottom: var(--spacing-md, 16px);
  }

  h3 {
    margin: 0 0 var(--spacing-sm, 8px);
    font-weight: 600;
  }

  p {
    color: var(--text-secondary, #666);
    margin: 0 0 var(--spacing-lg, 24px);
  }
}

.files-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm, 8px);
}

.file-card {
  padding: var(--spacing-md, 12px);
  background: var(--bg-tertiary, #f5f5f5);
  border-radius: var(--radius-md, 6px);
  cursor: pointer;
  transition: all 0.2s ease;

  &:hover {
    background: var(--bg-primary, #fff);
    transform: translateX(4px);
  }

  &.selected {
    background: var(--el-color-primary-light-9, #ecf5ff);
    border: 1px solid var(--el-color-primary, #409eff);
  }
}

.file-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--spacing-xs, 4px);
}

.file-name {
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.file-meta {
  display: flex;
  gap: var(--spacing-sm, 8px);
  font-size: var(--text-sm, 14px);
  color: var(--text-muted, #999);
}

.info-section {
  h2 {
    font-size: var(--text-lg, 18px);
    font-weight: 600;
    margin: 0 0 var(--spacing-lg, 24px);
  }
}

.guide-content {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-lg, 24px);
}

.guide-item {
  h4 {
    font-size: var(--text-base, 16px);
    font-weight: 600;
    margin: 0 0 var(--spacing-xs, 4px);
  }

  p {
    font-size: var(--text-sm, 14px);
    color: var(--text-secondary, #666);
    margin: 0;
  }
}
</style>
