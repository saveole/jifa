<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Refresh as ElIconRefresh,
  VideoPause as ElIconVideoPause,
  VideoPlay as ElIconVideoPlay,
  Delete as ElIconDelete,
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useFilesStore } from '@/stores/files'
import { useStatisticsStore } from '@/stores/statistics'
import { useWebSocket } from '@/composables/useWebSocket'
import { formatBytes, formatDuration, formatTimestamp } from '@/api/client'

const route = useRoute()
const router = useRouter()
const filesStore = useFilesStore()
const statsStore = useStatisticsStore()

const fileId = computed(() => route.params.id as string)
const file = computed(() => filesStore.selectedFile)
const loading = computed(() => filesStore.loading)
const stats = computed(() => statsStore.currentModel)
const diagnosis = computed(() => statsStore.currentDiagnosis)
const healthScore = computed(() => statsStore.healthScore)

// WebSocket connection
const {
  status: wsStatus,
  connect,
  disconnect,
  subscribe,
  unsubscribe,
} = useWebSocket({
  onEvent: (event) => {
    // Handle new event
    console.log('New GC event:', event)
  },
  onStats: (newStats) => {
    statsStore.updateModel(fileId.value, newStats)
  },
  onDiagnosis: (newDiagnosis) => {
    statsStore.updateDiagnosis(fileId.value, newDiagnosis)
  },
})

const activeTab = ref('overview')

onMounted(async () => {
  await loadFile()
})

onUnmounted(() => {
  if (fileId.value) {
    unsubscribe(fileId.value)
  }
  disconnect()
})

watch(fileId, async (newId, oldId) => {
  if (oldId) {
    unsubscribe(oldId)
  }
  if (newId) {
    await loadFile()
  }
})

const loadFile = async () => {
  if (!fileId.value) return

  try {
    await filesStore.fetchFile(fileId.value)
    filesStore.selectFile(fileId.value)
    statsStore.setCurrentFile(fileId.value)

    // Load statistics and diagnosis
    await Promise.all([
      statsStore.fetchStatistics(fileId.value),
      statsStore.fetchDiagnosis(fileId.value),
    ])

    // Connect WebSocket and subscribe
    if (file.value?.status === 'active') {
      await connect()
      subscribe(fileId.value)
    }
  } catch (error) {
    ElMessage.error('Failed to load file')
  }
}

const pauseFile = async () => {
  if (!file.value) return

  try {
    await filesStore.pauseFile(file.value.id)
    ElMessage.success('Monitoring paused')
    unsubscribe(file.value.id)
  } catch (error) {
    // Error handled in store
  }
}

const resumeFile = async () => {
  if (!file.value) return

  try {
    await filesStore.resumeFile(file.value.id)
    ElMessage.success('Monitoring resumed')
    subscribe(file.value.id)
  } catch (error) {
    // Error handled in store
  }
}

const refreshDiagnosis = async () => {
  if (!fileId.value) return

  try {
    await statsStore.refreshDiagnosis(fileId.value)
    ElMessage.success('Diagnosis refreshed')
  } catch (error) {
    // Error handled in store
  }
}

const deleteFile = async () => {
  if (!file.value) return

  try {
    await ElMessageBox.confirm(
      `Are you sure you want to delete "${file.value.name}"?`,
      'Delete File',
      { type: 'warning' }
    )

    await filesStore.deleteFile(file.value.id)
    ElMessage.success('File deleted')
    router.push('/files')
  } catch (error) {
    // Cancelled or error
  }
}

const getHealthColor = (score: number) => {
  if (score >= 80) return 'var(--success)'
  if (score >= 60) return 'var(--warning)'
  return 'var(--error)'
}

const wsStatusText = computed(() => {
  switch (wsStatus.value) {
    case 'connected': return 'Connected'
    case 'connecting': return 'Connecting...'
    case 'reconnecting': return 'Reconnecting...'
    default: return 'Disconnected'
  }
})
</script>

<template>
  <div class="file-detail">
    <div v-if="loading && !file" class="loading-state">
      Loading...
    </div>

    <template v-else-if="file">
      <div class="page-header">
        <div class="header-info">
          <h1>{{ file.name }}</h1>
          <div class="file-meta">
            <span>{{ formatBytes(file.size) }}</span>
            <span>·</span>
            <span>{{ file.metadata?.collectorType || 'Unknown' }}</span>
            <span>·</span>
            <el-tag :type="file.status === 'active' ? 'success' : 'info'" size="small">
              {{ file.status }}
            </el-tag>
            <span v-if="file.status === 'active'" class="ws-status">
              · {{ wsStatusText }}
            </span>
          </div>
        </div>
        <div class="header-actions">
          <el-button
            v-if="file.status === 'active'"
            @click="pauseFile"
          >
            <el-icon><el-icon-video-pause /></el-icon>
            Pause
          </el-button>
          <el-button
            v-if="file.status === 'paused'"
            type="primary"
            @click="resumeFile"
          >
            <el-icon><el-icon-video-play /></el-icon>
            Resume
          </el-button>
          <el-button @click="refreshDiagnosis">
            <el-icon><el-icon-refresh /></el-icon>
            Refresh
          </el-button>
          <el-button type="danger" @click="deleteFile">
            <el-icon><el-icon-delete /></el-icon>
          </el-button>
        </div>
      </div>

      <div class="content-tabs">
        <el-tabs v-model="activeTab">
          <el-tab-pane label="Overview" name="overview">
            <div class="overview-content">
              <div class="health-card">
                <div class="health-score">
                  <div
                    class="score-circle"
                    :style="{ borderColor: getHealthColor(healthScore) }"
                  >
                    <span class="score-value">{{ healthScore }}</span>
                  </div>
                  <span class="score-label">Health Score</span>
                </div>
              </div>

              <div class="stats-grid" v-if="stats">
                <div class="stat-card">
                  <span class="stat-value">{{ stats.throughput.toFixed(1) }}%</span>
                  <span class="stat-label">Throughput</span>
                </div>
                <div class="stat-card" v-if="stats.pauseStats">
                  <span class="stat-value">{{ formatDuration(stats.pauseStats.avgMs) }}</span>
                  <span class="stat-label">Avg Pause</span>
                </div>
                <div class="stat-card" v-if="stats.pauseStats">
                  <span class="stat-value">{{ formatDuration(stats.pauseStats.maxMs) }}</span>
                  <span class="stat-label">Max Pause</span>
                </div>
                <div class="stat-card" v-if="stats.pauseStats">
                  <span class="stat-value">{{ stats.pauseStats.totalCount }}</span>
                  <span class="stat-label">GC Count</span>
                </div>
              </div>

              <div class="diagnosis-section" v-if="diagnosis">
                <h3>Diagnosis</h3>
                <div v-if="diagnosis.issues.length === 0" class="no-issues">
                  No issues detected
                </div>
                <div v-else class="issues-list">
                  <div
                    v-for="issue in diagnosis.issues"
                    :key="issue.type"
                    class="issue-card"
                    :class="issue.severity"
                  >
                    <div class="issue-header">
                      <span class="issue-type">{{ issue.type }}</span>
                      <el-tag :type="issue.severity === 'critical' ? 'danger' : 'warning'" size="small">
                        {{ issue.severity }}
                      </el-tag>
                    </div>
                    <p class="issue-description">{{ issue.description }}</p>
                    <div v-if="issue.suggestions.length > 0" class="suggestions">
                      <h4>Suggestions</h4>
                      <ul>
                        <li v-for="(s, i) in issue.suggestions" :key="i">
                          {{ s.description }}
                        </li>
                      </ul>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <el-tab-pane label="Events" name="events">
            <div class="events-link">
              <el-button @click="router.push(`/files/${fileId}/events`)">
                View All Events
              </el-button>
            </div>
          </el-tab-pane>

          <el-tab-pane label="Details" name="details">
            <div class="details-content">
              <el-descriptions :column="2" border>
                <el-descriptions-item label="File ID">{{ file.id }}</el-descriptions-item>
                <el-descriptions-item label="Path">{{ file.path }}</el-descriptions-item>
                <el-descriptions-item label="Size">{{ formatBytes(file.size) }}</el-descriptions-item>
                <el-descriptions-item label="Status">{{ file.status }}</el-descriptions-item>
                <el-descriptions-item label="Collector">{{ file.metadata?.collectorType || '-' }}</el-descriptions-item>
                <el-descriptions-item label="JDK Version">{{ file.metadata?.jdkVersion || '-' }}</el-descriptions-item>
                <el-descriptions-item label="Created">{{ formatTimestamp(new Date(file.createdAt).getTime()) }}</el-descriptions-item>
                <el-descriptions-item label="Updated">{{ formatTimestamp(new Date(file.updatedAt).getTime()) }}</el-descriptions-item>
              </el-descriptions>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </template>

    <div v-else class="not-found">
      File not found
    </div>
  </div>
</template>

<style lang="scss" scoped>
.file-detail {
  max-width: 1200px;
  margin: 0 auto;
}

.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: var(--spacing-xl);
}

.header-info {
  h1 {
    font-size: var(--text-2xl);
    font-weight: 700;
    margin: 0 0 var(--spacing-xs);
    letter-spacing: -0.02em;
  }
}

.file-meta {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  color: var(--text-secondary);
  font-size: var(--text-sm);
}

.ws-status {
  color: var(--success);
}

.header-actions {
  display: flex;
  gap: var(--spacing-sm);
}

.loading-state,
.not-found {
  padding: var(--spacing-2xl);
  text-align: center;
  color: var(--text-muted);
}

.content-tabs {
  background: var(--bg-secondary);
  border-radius: var(--radius-lg);
  border: 1px solid var(--border-color);
  padding: var(--spacing-md);
}

.overview-content {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-xl);
}

.health-card {
  display: flex;
  justify-content: center;
}

.health-score {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--spacing-sm);
}

.score-circle {
  width: 120px;
  height: 120px;
  border-radius: 50%;
  border: 8px solid var(--success);
  display: flex;
  align-items: center;
  justify-content: center;
}

.score-value {
  font-size: 36px;
  font-weight: 700;
}

.score-label {
  font-size: var(--text-sm);
  color: var(--text-secondary);
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--spacing-md);

  @media (max-width: 800px) {
    grid-template-columns: repeat(2, 1fr);
  }
}

.stat-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: var(--spacing-lg);
  background: var(--bg-tertiary);
  border-radius: var(--radius-md);
}

.stat-value {
  font-size: var(--text-2xl);
  font-weight: 700;
  margin-bottom: var(--spacing-xs);
}

.stat-label {
  font-size: var(--text-sm);
  color: var(--text-secondary);
}

.diagnosis-section {
  h3 {
    font-size: var(--text-lg);
    font-weight: 600;
    margin: 0 0 var(--spacing-md);
  }
}

.no-issues {
  padding: var(--spacing-lg);
  text-align: center;
  color: var(--success);
  background: rgba(5, 150, 105, 0.1);
  border-radius: var(--radius-md);
}

.issues-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
}

.issue-card {
  padding: var(--spacing-lg);
  background: var(--bg-tertiary);
  border-radius: var(--radius-md);
  border-left: 4px solid var(--warning);

  &.critical {
    border-left-color: var(--error);
  }
}

.issue-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--spacing-sm);
}

.issue-type {
  font-weight: 600;
}

.issue-description {
  margin: 0 0 var(--spacing-md);
  color: var(--text-secondary);
}

.suggestions {
  h4 {
    font-size: var(--text-sm);
    font-weight: 600;
    margin: 0 0 var(--spacing-sm);
  }

  ul {
    margin: 0;
    padding-left: var(--spacing-lg);
    font-size: var(--text-sm);
    color: var(--text-secondary);
  }
}

.events-link {
  padding: var(--spacing-xl);
  text-align: center;
}

.details-content {
  padding: var(--spacing-md);
}
</style>
