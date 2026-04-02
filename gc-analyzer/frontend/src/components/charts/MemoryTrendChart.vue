<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import * as echarts from 'echarts'
import type { GCEvent } from '@/types'
import { COLORS, formatBytes } from './utils'
import { useStatisticsStore } from '@/stores/statistics'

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
const statisticsStore = useStatisticsStore()

// Process events for memory trend data
const chartData = computed(() => {
  const heapData: Array<[number, number]> = []
  const oldGenData: Array<[number, number]> = []
  const youngData: Array<[number, number]> = []

  // Sort events by time
  const sortedEvents = [...props.events].sort((a, b) => a.startTime - b.startTime)

  sortedEvents.forEach((event) => {
    const time = event.startTime

    // Heap memory
    if (event.memory?.heap) {
      heapData.push([time, event.memory.heap.usedAfter])
    }

    // Old generation
    if (event.memory?.old) {
      oldGenData.push([time, event.memory.old.usedAfter])
    }

    // Young generation
    if (event.memory?.young) {
      youngData.push([time, event.memory.young.usedAfter])
    }
  })

  return {
    heapData,
    oldGenData,
    youngData,
  }
})

function initChart() {
  if (!chartRef.value) return

  chartInstance = echarts.init(chartRef.value)
  updateChart()
}

function updateChart() {
  if (!chartInstance) return

  const { heapData, oldGenData, youngData } = chartData.value

  // Get memory stats from store if available
  const memoryStats = statisticsStore.currentModel?.memoryStats

  const maxHeap = memoryStats?.maxHeapUsed || 0
  const maxOld = memoryStats?.maxOldUsed || 0
  const maxYoung = memoryStats?.avgYoungUsed || 0

  const maxValue = Math.max(maxHeap, maxOld, maxYoung) * 1.2 || 1

  const option: echarts.EChartsOption = {
    color: COLORS,
    tooltip: {
      trigger: 'axis',
      formatter: (params: unknown) => {
        const p = params as { data: [number, number]; seriesName: string }[]
        if (!p || !Array.isArray(p) || p.length === 0) return ''

        const time = p[0].data[0]
        const timeStr = new Date(time).toLocaleString()

        let html = `<div style="margin-bottom: 4px;"><b>${timeStr}</b></div>`
        p.forEach((item) => {
          const value = formatBytes(item.data[1])
          html += `<div>${item.seriesName}: ${value}</div>`
        })
        return html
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
      bottom: 60,
    },
    xAxis: {
      type: 'time',
      name: 'Time',
      axisLabel: {
        formatter: (value: number) => {
          const date = new Date(value)
          return `${date.getHours()}:${date.getMinutes().toString().padStart(2, '0')}`
        },
      },
    },
    yAxis: {
      type: 'value',
      name: 'Memory',
      max: maxValue,
      axisLabel: {
        formatter: (value: number) => formatBytes(value),
      },
      splitLine: {
        lineStyle: {
          color: '#e5e7eb',
        },
      },
    },
    dataZoom: [
      {
        type: 'slider',
        start: 0,
        end: 100,
        height: 20,
        bottom: 10,
      },
      {
        type: 'inside',
        start: 0,
        end: 100,
      },
    ],
    series: [
      {
        name: 'Heap Used',
        type: 'line',
        smooth: true,
        symbol: 'none',
        sampling: 'lttb',
        data: heapData,
        color: '#5470c6',
        areaStyle: {
          opacity: 0.3,
        },
      },
      {
        name: 'Old Gen Used',
        type: 'line',
        smooth: true,
        symbol: 'none',
        sampling: 'lttb',
        data: oldGenData,
        color: '#ee6666',
        areaStyle: {
          opacity: 0.3,
        },
      },
      {
        name: 'Young Gen Used',
        type: 'line',
        smooth: true,
        symbol: 'none',
        sampling: 'lttb',
        data: youngData,
        color: '#91cc75',
        areaStyle: {
          opacity: 0.3,
        },
      },
    ],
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
      No memory events to display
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
