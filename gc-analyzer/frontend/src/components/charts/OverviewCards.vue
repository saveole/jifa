<script setup lang="ts">
import { computed } from 'vue'
import {
  TrendCharts as ElIconTrendCharts,
  Timer as ElIconTimer,
  Clock as ElIconClock,
  CircleCheck as ElIconCircleCheck,
  Warning as ElIconWarning,
} from '@element-plus/icons-vue'
import type { GCModel, GCDiagnosis } from '@/types'
import { formatTimePeriod, formatPercentage } from './utils'

interface Props {
  model?: GCModel | null
  diagnosis?: GCDiagnosis | null
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
})

const throughput = computed(() => {
  if (!props.model?.throughput) return 0
  return props.model.throughput
})

const gcCount = computed(() => {
  if (!props.model?.pauseStats) return 0
  return props.model.pauseStats.totalCount
})

const avgPause = computed(() => {
  if (!props.model?.pauseStats?.avgMs) return 0
  return props.model.pauseStats.avgMs
})

const healthScore = computed(() => {
  if (props.diagnosis?.healthScore === undefined) return 100
  return props.diagnosis.healthScore
})

const healthStatus = computed(() => {
  const score = healthScore.value
  if (score >= 90) return 'excellent'
  if (score >= 70) return 'good'
  if (score >= 50) return 'warning'
  return 'critical'
})

const healthColor = computed(() => {
  switch (healthStatus.value) {
    case 'excellent': return '#67c23a'
    case 'good': return '#409eff'
    case 'warning': return '#e6a23c'
    case 'critical': return '#f56c6c'
    default: return '#909399'
  }
})
</script>

<template>
  <div class="overview-cards" v-loading="loading">
    <div class="stat-card">
      <div class="stat-icon throughput">
        <el-icon :size="24"><el-icon-trend-charts /></el-icon>
      </div>
      <div class="stat-content">
        <span class="stat-value">{{ formatPercentage(throughput) }}</span>
        <span class="stat-label">Throughput</span>
      </div>
      <el-tooltip content="Application throughput (non-GC time ratio)" placement="top">
        <el-icon class="hint-icon"><el-icon-warning /></el-icon>
      </el-tooltip>
    </div>

    <div class="stat-card">
      <div class="stat-icon count">
        <el-icon :size="24"><el-icon-clock /></el-icon>
      </div>
      <div class="stat-content">
        <span class="stat-value">{{ gcCount.toLocaleString() }}</span>
        <span class="stat-label">GC Count</span>
      </div>
    </div>

    <div class="stat-card">
      <div class="stat-icon pause">
        <el-icon :size="24"><el-icon-timer /></el-icon>
      </div>
      <div class="stat-content">
        <span class="stat-value">{{ formatTimePeriod(avgPause) }}</span>
        <span class="stat-label">Avg Pause</span>
      </div>
    </div>

    <div class="stat-card">
      <div class="stat-icon" :style="{ backgroundColor: `${healthColor}20`, color: healthColor }">
        <el-icon :size="24"><el-icon-circle-check /></el-icon>
      </div>
      <div class="stat-content">
        <span class="stat-value" :style="{ color: healthColor }">{{ healthScore }}</span>
        <span class="stat-label">Health Score</span>
      </div>
      <el-tooltip
        :content="`Overall health: ${healthStatus}`"
        placement="top"
      >
        <el-icon class="hint-icon"><el-icon-warning /></el-icon>
      </el-tooltip>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.overview-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--spacing-md, 16px);
  margin-bottom: var(--spacing-lg, 24px);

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
  gap: var(--spacing-md, 12px);
  padding: var(--spacing-lg, 20px);
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-lg, 8px);
  border: 1px solid var(--border-color, #e5e7eb);
  position: relative;
}

.stat-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  background: var(--bg-tertiary, #f5f5f5);
  border-radius: var(--radius-md, 6px);
  color: var(--text-secondary, #666);
  flex-shrink: 0;

  &.throughput {
    background: rgba(103, 194, 58, 0.1);
    color: #67c23a;
  }

  &.count {
    background: rgba(64, 158, 255, 0.1);
    color: #409eff;
  }

  &.pause {
    background: rgba(230, 162, 60, 0.1);
    color: #e6a23c;
  }
}

.stat-content {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.stat-value {
  font-size: var(--text-2xl, 24px);
  font-weight: 700;
  line-height: 1.2;
  color: var(--text-primary, #333);
}

.stat-label {
  font-size: var(--text-sm, 14px);
  color: var(--text-secondary, #666);
}

.hint-icon {
  position: absolute;
  top: 8px;
  right: 8px;
  color: var(--text-muted, #999);
  cursor: help;
  font-size: 14px;
}
</style>
