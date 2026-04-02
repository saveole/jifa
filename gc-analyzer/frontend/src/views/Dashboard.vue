<script setup lang="ts">
import { onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  Folder as ElIconFolder,
  Timer as ElIconTimer,
  TrendCharts as ElIconTrendCharts,
  Warning as ElIconWarning,
} from '@element-plus/icons-vue'
import { useFilesStore } from '@/stores/files'
import { formatBytes } from '@/api/client'

const router = useRouter()
const filesStore = useFilesStore()

const files = computed(() => filesStore.files)
const totalFiles = computed(() => filesStore.totalFiles)
const activeFiles = computed(() => filesStore.activeFiles)

const stats = computed(() => {
  const parsing = files.value.filter(f => f.status === 'parsing').length
  const completed = files.value.filter(f => f.status === 'completed').length
  const failed = files.value.filter(f => f.status === 'failed').length

  return { parsing, completed, failed }
})

onMounted(async () => {
  await filesStore.fetchFiles()
})

const navigateToFiles = () => {
  router.push('/files')
}

const navigateToFile = (id: string) => {
  router.push(`/files/${id}`)
}
</script>

<template>
  <div class="dashboard">
    <div class="dashboard-header">
      <div class="header-content">
        <h1>Dashboard</h1>
        <p class="subtitle">Monitor and analyze your GC logs</p>
      </div>
      <el-button type="primary" @click="navigateToFiles">
        <el-icon><el-icon-plus /></el-icon>
        Add File
      </el-button>
    </div>

    <div class="stats-grid">
      <div class="stat-card">
        <div class="stat-icon">
          <el-icon :size="24"><el-icon-folder /></el-icon>
        </div>
        <div class="stat-content">
          <span class="stat-value">{{ totalFiles }}</span>
          <span class="stat-label">Total Files</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-icon active">
          <el-icon :size="24"><el-icon-timer /></el-icon>
        </div>
        <div class="stat-content">
          <span class="stat-value">{{ activeFiles.length }}</span>
          <span class="stat-label">Active Monitors</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-icon analyzing">
          <el-icon :size="24"><el-icon-trend-charts /></el-icon>
        </div>
        <div class="stat-content">
          <span class="stat-value">{{ stats.parsing }}</span>
          <span class="stat-label">Parsing</span>
        </div>
      </div>

      <div class="stat-card">
        <div class="stat-icon warning">
          <el-icon :size="24"><el-icon-warning /></el-icon>
        </div>
        <div class="stat-content">
          <span class="stat-value">{{ stats.failed }}</span>
          <span class="stat-label">Failed</span>
        </div>
      </div>
    </div>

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
            @click="navigateToFile(file.id)"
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
  margin-bottom: var(--spacing-xl);

  h1 {
    font-size: var(--text-3xl);
    font-weight: 700;
    margin: 0 0 var(--spacing-xs);
    letter-spacing: -0.02em;
  }

  .subtitle {
    color: var(--text-secondary);
    margin: 0;
  }
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--spacing-md);
  margin-bottom: var(--spacing-xl);

  @media (max-width: 900px) {
    grid-template-columns: repeat(2, 1fr);
  }

  @media (max-width: 500px) {
    grid-template-columns: 1fr;
  }
}

.stat-card {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  padding: var(--spacing-lg);
  background: var(--bg-secondary);
  border-radius: var(--radius-lg);
  border: 1px solid var(--border-color);
}

.stat-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  background: var(--bg-tertiary);
  border-radius: var(--radius-md);
  color: var(--text-secondary);

  &.active {
    background: rgba(5, 150, 105, 0.1);
    color: var(--success);
  }

  &.analyzing {
    background: rgba(2, 132, 199, 0.1);
    color: var(--info);
  }

  &.warning {
    background: rgba(220, 38, 38, 0.1);
    color: var(--error);
  }
}

.stat-content {
  display: flex;
  flex-direction: column;
}

.stat-value {
  font-size: var(--text-2xl);
  font-weight: 700;
  line-height: 1.2;
}

.stat-label {
  font-size: var(--text-sm);
  color: var(--text-secondary);
}

.content-grid {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: var(--spacing-lg);

  @media (max-width: 900px) {
    grid-template-columns: 1fr;
  }
}

.section {
  background: var(--bg-secondary);
  border-radius: var(--radius-lg);
  border: 1px solid var(--border-color);
  padding: var(--spacing-lg);
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--spacing-md);

  h2 {
    font-size: var(--text-lg);
    font-weight: 600;
    margin: 0;
  }
}

.loading-state {
  padding: var(--spacing-xl);
  text-align: center;
  color: var(--text-muted);
}

.empty-state {
  padding: var(--spacing-2xl);
  text-align: center;

  .el-icon {
    color: var(--text-muted);
    margin-bottom: var(--spacing-md);
  }

  h3 {
    margin: 0 0 var(--spacing-sm);
    font-weight: 600;
  }

  p {
    color: var(--text-secondary);
    margin: 0 0 var(--spacing-lg);
  }
}

.files-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm);
}

.file-card {
  padding: var(--spacing-md);
  background: var(--bg-tertiary);
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: all 0.2s ease;

  &:hover {
    background: var(--bg-primary);
    transform: translateX(4px);
  }
}

.file-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--spacing-xs);
}

.file-name {
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.file-meta {
  display: flex;
  gap: var(--spacing-sm);
  font-size: var(--text-sm);
  color: var(--text-muted);
}

.info-section {
  h2 {
    font-size: var(--text-lg);
    font-weight: 600;
    margin: 0 0 var(--spacing-lg);
  }
}

.guide-content {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-lg);
}

.guide-item {
  h4 {
    font-size: var(--text-base);
    font-weight: 600;
    margin: 0 0 var(--spacing-xs);
  }

  p {
    font-size: var(--text-sm);
    color: var(--text-secondary);
    margin: 0;
  }
}
</style>
