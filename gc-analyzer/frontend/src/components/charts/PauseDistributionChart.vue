<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import * as echarts from 'echarts'
import type { GCEvent } from '@/types'
import { COLORS, getGCTypeColor } from './utils'

interface Props {
  events: GCEvent[]
  loading?: boolean
  height?: string
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  height: '400px',
})

const chartRef = ref<HTMLDivElement>()
let chartInstance: echarts.ECharts | null = null

// Partitions for pause distribution
const PARTITIONS = [0, 10, 20, 50, 100, 200, 500, 1000, 2000, 5000, 10000, 20000, 50000]

// Format Y axis label
function formatYAxis(low: number, high?: number): string {
  if (typeof high === 'undefined') {
    return low >= 1000 ? `>${(low / 1000).toFixed(0)} s` : `>${low} ms`
  } else if (low >= 1000) {
    return `${(low / 1000).toFixed(0)} ~ ${(high / 1000).toFixed(0)}s`
  } else {
    return `${low} ~ ${high} ms`
  }
}

// Process events for distribution data
const distributionData = computed(() => {
  const distribution: Record<string, number[]> = {}
  const eventTypes = new Set<string>()

  // Initialize distribution arrays
  const partitionCount = PARTITIONS.length - 1

  props.events.forEach((event) => {
    const type = event.eventType
    eventTypes.add(type)

    if (!distribution[type]) {
      distribution[type] = new Array(partitionCount).fill(0)
    }

    // Find the partition index for this pause
    const pauseMs = event.pause || 0
    for (let i = 0; i < partitionCount; i++) {
      if (pauseMs >= PARTITIONS[i] && (i === partitionCount - 1 || pauseMs < PARTITIONS[i + 1])) {
        distribution[type][i]++
        break
      }
    }
  })

  return {
    distribution,
    eventTypes: Array.from(eventTypes),
  }
})

function initChart() {
  if (!chartRef.value) return

  chartInstance = echarts.init(chartRef.value)
  updateChart()
}

function updateChart() {
  if (!chartInstance) return

  const { distribution, eventTypes } = distributionData.value

  // Find partitions with data
  const partitionCount = PARTITIONS.length - 1
  const usedPartitionIndices: number[] = []

  for (let i = 0; i < partitionCount; i++) {
    for (const type of eventTypes) {
      if (distribution[type] && distribution[type][i] > 0) {
        usedPartitionIndices.push(i)
        break
      }
    }
  }

  // Y axis labels
  const yAxisData = usedPartitionIndices.map(i => formatYAxis(PARTITIONS[i], PARTITIONS[i + 1]))

  // Build series
  const series = eventTypes.map((type) => {
    const data = usedPartitionIndices.map(i => {
      const value = distribution[type]?.[i] || 0
      return value === 0 ? undefined : value
    })

    return {
      name: type,
      type: 'bar' as const,
      stack: 'total',
      emphasis: {
        focus: 'series' as const,
      },
      data,
      itemStyle: getGCTypeColor(type) ? { color: getGCTypeColor(type) } : undefined,
    }
  })

  const option: echarts.EChartsOption = {
    color: COLORS,
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'shadow',
      },
    },
    legend: {
      orient: 'horizontal',
      left: 'center',
      top: 10,
    },
    grid: {
      top: 60,
      left: 80,
      right: 20,
      bottom: 40,
    },
    xAxis: {
      type: 'value',
      name: 'Pause Count',
    },
    yAxis: {
      type: 'category',
      name: 'Pause Time',
      data: yAxisData,
    },
    series,
  }

  chartInstance.setOption(option, true)
}

function resizeChart() {
  chartInstance?.resize()
}

// Watch for data changes
watch(
  () => props.events,
  () => {
    updateChart()
  },
  { deep: true }
)

onMounted(() => {
  initChart()
  window.addEventListener('resize', resizeChart)
})

onUnmounted(() => {
  window.removeEventListener('resize', resizeChart)
  chartInstance?.dispose()
})
</script>

<template>
  <div class="chart-container">
    <div ref="chartRef" :style="{ height: height }" v-loading="loading" />
    <div v-if="events.length === 0 && !loading" class="empty-state">
      No GC events to display
    </div>
  </div>
</template>

<style lang="scss" scoped>
.chart-container {
  position: relative;
  width: 100%;
}

.empty-state {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  color: var(--text-muted, #999);
  font-size: var(--text-base, 16px);
}
</style>
