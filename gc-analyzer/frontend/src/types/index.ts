// File types
export type FileStatus = 'active' | 'paused' | 'stopped' | 'parsing' | 'completed' | 'failed'

export interface FileMetadata {
  collectorType: string
  jdkVersion: string
  jvmOptions: string[]
}

export interface File {
  id: string
  name: string
  path: string
  size: number
  type: string
  status: FileStatus
  watchOffset: number
  lastModified: string
  metadata?: FileMetadata
  createdAt: string
  updatedAt: string
}

// GC Event types
export interface GCMemoryItem {
  usedBefore: number
  usedAfter: number
  capacity: number
}

export interface GCMemory {
  young?: GCMemoryItem
  old?: GCMemoryItem
  heap?: GCMemoryItem
  metaspace?: GCMemoryItem
}

export interface GCPhase {
  eventType: string
  duration: number
  memory?: GCMemory
}

export interface CpuTime {
  user: number
  sys: number
  real: number
}

export interface ReferenceGC {
  softRefs: number
  weakRefs: number
  finalRefs: number
  phantomRefs: number
}

export interface GCEventFlags {
  initialMark: boolean
  prepareMixed: boolean
  toSpaceExhausted: boolean
}

export interface GCEvent {
  id: string
  fileId: string
  gcid: number
  eventType: string
  cause: string
  startTime: number
  duration: number
  pause: number
  interval: number
  causeInterval: number
  memory: GCMemory
  promotion: number
  allocation: number
  reclamation: number
  phases: GCPhase[]
  cpuTime: CpuTime
  referenceGC: ReferenceGC
  flags: GCEventFlags
  rawLine: string
  createdAt: string
}

// Statistics types
export interface PauseStatistics {
  totalCount: number
  totalTimeMs: number
  avgMs: number
  maxMs: number
  minMs: number
  p50: number
  p90: number
  p95: number
  p99: number
  p999: number
}

export interface PhaseStatistics {
  count: number
  totalTimeMs: number
  avgMs: number
}

export interface MemoryStatistics {
  avgHeapUsed: number
  maxHeapUsed: number
  avgOldUsed: number
  maxOldUsed: number
  avgYoungUsed: number
  avgMetaspaceUsed: number
}

export interface ObjectStatistics {
  totalPromotion: number
  avgPromotionRate: number
  totalAllocation: number
  avgAllocationRate: number
  totalReclamation: number
}

export interface TimeRange {
  start: string
  end: string
  durationSeconds: number
}

export interface GCModel {
  id: string
  fileId: string
  collectorType: string
  jdkVersion: string
  pauseStats: PauseStatistics
  phaseStats: Record<string, PhaseStatistics>
  memoryStats: MemoryStatistics
  objectStats: ObjectStatistics
  throughput: number
  timeRange: TimeRange
  updatedAt: string
}

// Diagnosis types
export type AbnormalType =
  | 'LONG_YOUNG_GC_PAUSE'
  | 'LONG_G1_REMARK'
  | 'FREQUENT_YOUNG_GC'
  | 'HEAP_MEMORY_FULL_GC'
  | 'METASPACE_FULL_GC'
  | 'OUT_OF_MEMORY'
  | 'SYSTEM_GC'
  | 'ALLOCATION_STALL'

export type Severity = 'critical' | 'warning' | 'info'

export interface Suggestion {
  type: string
  description: string
}

export interface Issue {
  type: AbnormalType
  severity: Severity
  description: string
  eventGcids: number[]
  timeRanges: { start: number; end: number }[]
  suggestions: Suggestion[]
}

export interface GCDiagnosis {
  id: string
  fileId: string
  issues: Issue[]
  mostSeriousProblem?: Issue
  healthScore: number
  createdAt: string
  updatedAt: string
}

// WebSocket types
export type MessageType =
  | 'subscribe'
  | 'unsubscribe'
  | 'get_progress'
  | 'cancel_parse'
  | 'event'
  | 'stats'
  | 'diagnosis'
  | 'progress'
  | 'error'
  | 'connected'
  | 'ping'
  | 'pong'

export interface WebSocketMessage {
  type: MessageType
  timestamp: string
  payload?: unknown
}

export interface SubscribePayload {
  fileId: string
  topics: string[]
}

export interface ProgressPayload {
  fileId: string
  status: string
  percentage: number
  eventsParsed: number
  elapsedSeconds: number
  estimatedRemaining: number
  error?: string
}

// API types
export interface PaginationQuery {
  page: number
  size: number
}

export interface PaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  size: number
  totalPages: number
}

export interface EventsQuery extends PaginationQuery {
  fileId?: string
  startTime?: number
  endTime?: number
  eventType?: string
  sortBy?: string
  sortOrder?: 'asc' | 'desc'
}
