// Chart utility functions

// Color palette for charts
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

// Fixed colors for specific GC types
export const GC_TYPE_COLORS: Record<string, string> = {
  'Young GC': '#5470c6',
  'Mixed GC': '#fac858',
  'Full GC': '#ee6666',
  'Garbage Collection': '#ee6666',
  'Concurrent Mark Cycle': '#91cc75',
  'Concurrent Undo Cycle': '#ea7ccc',
  'CMS': '#91cc75',
}

// Get color by index
export function getIthColor(index: number): string {
  return COLORS[index % COLORS.length]
}

// Get color for GC type
export function getGCTypeColor(type: string): string {
  return GC_TYPE_COLORS[type] || getIthColor(Object.keys(GC_TYPE_COLORS).length)
}

// Format time period (ms to human readable)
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

// Format timestamp to date string
export function formatTimestamp(timestamp: number): string {
  return new Date(timestamp).toLocaleString()
}

// Format time range
export function formatTimeRange(start: number, end: number): string {
  const duration = end - start
  if (duration < 1000) return `${duration}ms`
  if (duration < 60000) return `${(duration / 1000).toFixed(1)}s`
  if (duration < 3600000) return `${(duration / 60000).toFixed(1)}m`
  return `${(duration / 3600000).toFixed(1)}h`
}

// ECharts tooltip formatter for time
export function formatTooltipTime(ms: number): string {
  if (ms < 1000) return `${ms.toFixed(2)}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(2)}s`
  return `${(ms / 60000).toFixed(2)}m`
}

// ECharts tooltip formatter for memory
export function formatTooltipMemory(bytes: number): string {
  return formatBytes(bytes)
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
