import { ref } from 'vue'
import type { GCEvent } from '@/types'
import { useWebSocket } from './useWebSocket'
import { useStatisticsStore } from '@/stores/statistics'
import { useEventsStore } from '@/stores/events'

// Chart colors
export const COLORS = [
  '#5470c6', // blue
  '#91cc75', // green
  '#fac858', // yellow
  '#ee6666', // red
  '#73c0de', // light blue
  '#3ba272', // dark green
  '#fc8452', // orange
  '#9a60b4', // purple
  '#ea7ccc', // pink
]

// GC type colors
export const GC_TYPE_COLORS: Record<string, string> = {
  'Young GC': '#5470c6',
  'Mixed GC': '#fac858',
  'Full GC': '#ee6666',
  'Garbage Collection': '#ee6666',
  'Concurrent Mark Cycle': '#91cc75',
  'Concurrent Undo Cycle': '#ea7ccc',
  'CMS': '#91cc75',
  'Pause Young (Normal)': '#5470c6',
  'Pause Young (Concurrent Start)': '#73c0de',
  'Pause Mixed': '#fac858',
}

// Get color by index
export function getIthColor(index: number): string {
  return COLORS[index % COLORS.length]
}

// Get color for GC type
export function getGCTypeColor(type: string): string {
  return GC_TYPE_COLORS[type] || getIthColor(Object.keys(GC_TYPE_COLORS).indexOf(type) % COLORS.length)
}

// Format time period for display
export function formatTimePeriod(ms: number): string {
  if (ms < 1) return `${(ms * 1000).toFixed(0)}us`
  if (ms < 1000) return `${ms.toFixed(2)}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(2)}s`
  return `${(ms / 60000).toFixed(2)}m`
}

// Format percentage
export function formatPercentage(value: number): string {
  return `${value.toFixed(2)}%`
}

// Format bytes to human readable
export function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return `${parseFloat((bytes / Math.pow(k, i)).toFixed(2))} ${sizes[i]}`
}

// Format tooltip time
export function formatTooltipTime(ms: number): string {
  if (ms < 1000) return `${ms.toFixed(2)}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(2)}s`
  return `${(ms / 60000).toFixed(2)}m`
}

// Generate chart theme based on dark mode
export function getChartTheme(isDark: boolean) {
  return {
    backgroundColor: 'transparent',
    textStyle: {
      color: isDark ? '#a3a3a3' : '#333',
    },
    title: {
      textStyle: {
        color: isDark ? '#e5e5e5' : '#333',
      },
    },
    legend: {
      textStyle: {
        color: isDark ? '#a3a3a3' : '#333',
      },
    },
    tooltip: {
      backgroundColor: isDark ? 'rgba(0, 0, 0, 0.8)' : 'rgba(255, 255, 255, 0.9)',
      borderColor: isDark ? '#333' : '#ddd',
      textStyle: {
        color: isDark ? '#e5e5e5' : '#333',
      },
    },
  }
}

// Data zoom configuration
export function getDataZoomConfig() {
  return [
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
  ]
}

// Generate mock events for testing
export function generateMockEvents(count: number = 100): GCEvent[] {
  const events: GCEvent[] = []
  const now = Date.now()
  const types = ['Pause Young (Normal)', 'Pause Young (Concurrent Start)', 'Pause Mixed', 'Full GC', 'Concurrent Mark Cycle']
  const causes = ['Allocation Failure', 'System.gc()', 'G1 Evacuation Pause', 'Metadata GC Threshold', 'Heap Dump Initiated GC']

  for (let i = 0; i < count; i++) {
    const type = types[Math.floor(Math.random() * types.length)]
    const cause = causes[Math.floor(Math.random() * causes.length)]
    const startTime = now - (count - i) * 60000 // 1 minute apart

    events.push({
      id: `event-${i}`,
      fileId: 'test-file',
      gcid: i,
      eventType: type,
      cause,
      startTime,
      duration: Math.random() * 500,
      pause: Math.random() * 200,
      interval: 60000 + Math.random() * 30000,
      causeInterval: 60000 + Math.random() * 30000,
      memory: {
        young: {
          usedBefore: 100 * 1024 * 1024 * Math.random(),
          usedAfter: 50 * 1024 * 1024 * Math.random(),
          capacity: 200 * 1024 * 1024,
        },
        old: {
          usedBefore: 500 * 1024 * 1024 * Math.random(),
          usedAfter: 450 * 1024 * 1024 * Math.random(),
          capacity: 1000 * 1024 * 1024,
        },
        heap: {
          usedBefore: 600 * 1024 * 1024 * Math.random(),
          usedAfter: 500 * 1024 * 1024 * Math.random(),
          capacity: 1200 * 1024 * 1024,
        },
        metaspace: {
          usedBefore: 50 * 1024 * 1024 * Math.random(),
          usedAfter: 48 * 1024 * 1024 * Math.random(),
          capacity: 100 * 1024 * 1024,
        },
      },
      promotion: Math.random() * 10 * 1024 * 1024,
      allocation: Math.random() * 50 * 1024 * 1024,
      reclamation: Math.random() * 30 * 1024 * 1024,
      phases: [],
      cpuTime: {
        user: Math.random() * 100,
        sys: Math.random() * 50,
        real: Math.random() * 150,
      },
      referenceGC: {
        softRefs: Math.floor(Math.random() * 10),
        weakRefs: Math.floor(Math.random() * 100),
        finalRefs: Math.floor(Math.random() * 5),
        phantomRefs: Math.floor(Math.random() * 2),
      },
      flags: {
        initialMark: Math.random() > 0.9,
        prepareMixed: Math.random() > 0.95,
        toSpaceExhausted: Math.random() > 0.98,
      },
      rawLine: `[gc] ${type} ${cause}`,
      createdAt: new Date().toISOString(),
    })
  }

  return events
}

// Subscribe to real-time updates for a file
export function useFileRealTime(fileId: string | null) {
  const statisticsStore = useStatisticsStore()
  const eventsStore = useEventsStore()
  const events = ref<GCEvent[]>([])

  const { status, subscribe, unsubscribe, connect, disconnect } = useWebSocket({
    onEvent: (event: GCEvent) => {
      events.value.push(event)
      eventsStore.addEvent(event)
    },
    onStats: (stats) => {
      if (fileId) {
        statisticsStore.updateModel(fileId, stats as any)
      }
    },
    onDiagnosis: (diagnosis) => {
      if (fileId) {
        statisticsStore.updateDiagnosis(fileId, diagnosis as any)
      }
    },
  })

  const startMonitoring = async () => {
    if (!fileId) return

    await connect()
    subscribe(fileId, ['events', 'stats', 'diagnosis'])
  }

  const stopMonitoring = () => {
    if (fileId) {
      unsubscribe(fileId)
    }
    disconnect()
  }

  return {
    events,
    status,
    startMonitoring,
    stopMonitoring,
  }
}
