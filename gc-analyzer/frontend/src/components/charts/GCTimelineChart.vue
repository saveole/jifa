<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import * as echarts from 'echarts'
import type { GCEvent } from '@/types'
import { COLORS, getGCTypeColor, formatTimePeriod } from './utils'

interface Props {
  events: GCEvent[]
  loading?: boolean
  height?: string
  highlightEventIds?: Set<string>
  timeRange?: { start: number; end: number } | null
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
  height: '400px',
  highlightEventIds: () => new Set(),
  timeRange: null,
})

const chartRef = ref<HTMLDivElement>()
let chartInstance: echarts.ECharts | null = null

const emit = defineEmits<{
  (e: 'event-click', event: GCEvent): void
  (e: 'time-range-change', range: { start: number; end: number }): void
}>()

// Process events for chart data
const chartData = computed(() => {
  const scatterData: Record<string, Array<[number, number, string]>> = {}
  const eventTypes = new Set<string>()

  props.events.forEach((event) => {
    const type = event.eventType
    eventTypes.add(type)

    if (!scatterData[type]) {
      scatterData[type] = []
    }

    // [startTime, duration, gcid]
    scatterData[type].push([event.startTime, event.pause || event.duration, event.gcid.toString()])
  })

  return {
    scatterData,
    eventTypes: Array.from(eventTypes),
  }
})

function initChart() {
  if (!chartRef.value) return

  chartInstance = echarts.init(chartRef.value)
  updateChart()

  // Listen for clicks
  chartInstance.on('click', (params) => {
    if (params.componentType === 'series' && params.data) {
      const data = params.data as [number, number, string]
      const gcid = data[2]
      const event = props.events.find((e) => e.gcid.toString() === gcid)
      if (event) {
        emit('event-click', event)
      }
    }
  })

  // Listen for data zoom changes
  chartInstance.on('datazoom', (params: unknown) => {
    const p = params as { start?: number; end?: number; batch?: Array<{ start: number; end: number }> }
    if (p.start !== undefined && p.end !== undefined) {
      const timeRange = getTimeRangeFromZoom(p.start, p.end)
      emit('time-range-change', timeRange)
    } else if (p.batch) {
      const batch = p.batch[0]
      const timeRange = getTimeRangeFromZoom(batch.start, batch.end)
      emit('time-range-change', timeRange)
    }
  })
}

function getTimeRangeFromZoom(startPercent: number, endPercent: number): { start: number; end: number } {
  if (props.events.length === 0) return { start: 0, end: 0 }

  const times = props.events.map((e) => e.startTime).sort((a, b) => a - b)
  const minTime = times[0]
  const maxTime = times[times.length - 1]
  const range = maxTime - minTime

  return {
    start: minTime + (range * startPercent) / 100,
    end: minTime + (range * endPercent) / 100,
  }
}

function updateChart() {
  if (!chartInstance) return

  const { scatterData, eventTypes } = chartData.value

  // Get time range
  let minTime = Infinity
  let maxTime = -Infinity
  Object.values(scatterData).forEach((data) => {
    data.forEach(([time]) => {
      if (time < minTime) minTime = time
      if (time > maxTime) maxTime = time
    })
  })

  if (minTime === Infinity) {
    minTime = 0
    maxTime = 1
  }

  // Apply custom time range if provided
  if (props.timeRange) {
    minTime = props.timeRange.start
    maxTime = props.timeRange.end
  }

  const series: echarts.SeriesOption[] = eventTypes.map((type) => ({
    name: type,
    type: 'scatter',
    symbolSize: (val: number[]) => Math.max(5, Math.min(20, val[1] / 5)),
    data: scatterData[type] || [],
    color: getGCTypeColor(type),
    itemStyle: {
      opacity: 0.8,
    },
    emphasis: {
      focus: 'series',
      itemStyle: {
        opacity: 1,
        shadowBlur: 10,
        shadowColor: 'rgba(0, 0, 0, 0.3)',
      },
    },
  }))

  // Add highlighted events as a separate series
  if (props.highlightEventIds && props.highlightEventIds.size > 0) {
    const highlightedData: Array<[number, number, string]> = []
    props.events.forEach((event) => {
      if (props.highlightEventIds.has(event.id) || props.highlightEventIds.has(event.gcid.toString())) {
        highlightedData.push([event.startTime, event.pause || event.duration, event.gcid.toString()])
      }
    })

    if (highlightedData.length > 0) {
      series.push({
        name: 'Highlighted',
        type: 'scatter',
        symbolSize: (val: number[]) => Math.max(10, Math.min(30, val[1] / 3)),
        data: highlightedData,
        color: '#0d9488',
        itemStyle: {
          opacity: 1,
          borderColor: '#0d9488',
          borderWidth: 2,
        },
        emphasis: {
          itemStyle: {
            shadowBlur: 15,
            shadowColor: 'rgba(13, 148, 136, 0.5)',
          },
        },
        z: 10,
      })
    }
  }

  const option: echarts.EChartsOption = {
    color: COLORS,
    tooltip: {
      trigger: 'item',
      formatter: (params: unknown) => {
        const p = params as { data: [number, number, string]; seriesName: string }
        const [time, duration, gcid] = p.data
        return `
          <div style="padding: 8px;">
            <div style="font-weight: bold; margin-bottom: 4px;">${p.seriesName} #${gcid}</div>
            <div>Start: ${new Date(time).toLocaleString()}</div>
            <div>Duration: ${formatTimePeriod(duration)}</div>
          </div>
        `
      },
    },
    legend: {
      orient: 'horizontal',
      left: 'center',
      top: 10,
      data: eventTypes,
    },
    grid: {
      top: 60,
      left: 60,
      right: 40,
      bottom: 80,
    },
    xAxis: {
      type: 'time',
      min: minTime,
      max: maxTime,
      axisLabel: {
        formatter: (value: number) => {
          const date = new Date(value)
          return `${date.getHours()}:${date.getMinutes().toString().padStart(2, '0')}`
        },
      },
    },
    yAxis: {
      type: 'value',
      name: 'Duration (ms)',
      axisLabel: {
        formatter: (value: number) => formatTimePeriod(value),
      },
    },
    dataZoom: [
      {
        type: 'slider',
        xAxisIndex: 0,
        filterMode: 'none',
        height: 20,
        bottom: 10,
      },
      {
        type: 'inside',
        xAxisIndex: 0,
        filterMode: 'none',
      },
    ],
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

// Watch for highlight changes
watch(
  () => props.highlightEventIds,
  () => {
    updateChart()
  },
  { deep: true }
)

// Watch for time range changes
watch(
  () => props.timeRange,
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
