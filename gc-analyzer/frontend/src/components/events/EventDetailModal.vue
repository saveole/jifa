<script setup lang="ts">
import { watch, ref } from 'vue'
import type { GCEvent } from '@/types'
import { formatDuration, formatTimestamp, formatBytes } from '@/api/client'
import { getGCTypeColor } from '@/components/charts/utils'

interface Props {
  event: GCEvent | null
  visible: boolean
}

const props = defineProps<Props>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'jump-to-timeline', event: GCEvent): void
}>()

// Active tab state
const activeTab = ref<'overview' | 'memory' | 'phases' | 'raw'>('overview')

// Reset tab when modal opens
watch(() => props.visible, (visible) => {
  if (visible) {
    activeTab.value = 'overview'
  }
})

// Format event type for display
const formatEventType = (type: string) => {
  return type.replace(/([A-Z])/g, ' $1').replace(/^./, s => s.toUpperCase()).trim()
}

// Get cause display text
const getCauseDisplay = (cause: string | null) => {
  if (!cause) return 'N/A'
  return cause
}

// Get severity class based on pause time
const getPauseSeverity = (pause: number) => {
  if (pause > 500) return 'critical'
  if (pause > 100) return 'warning'
  return 'normal'
}

// Get severity class based on promotion
const getPromotionSeverity = (promotion: number, heapAfter: number) => {
  if (heapAfter === 0) return 'normal'
  const ratio = promotion / heapAfter
  if (ratio > 0.3) return 'critical'
  if (ratio > 0.15) return 'warning'
  return 'normal'
}

// Memory change calculation
const getMemoryChange = (before: number | undefined, after: number | undefined) => {
  if (before === undefined || after === undefined) return null
  const change = after - before
  const sign = change >= 0 ? '+' : ''
  return { change, sign, percent: before > 0 ? (change / before) * 100 : 0 }
}

// Copy raw log to clipboard
const copyRawLog = async () => {
  if (props.event?.rawLine) {
    await navigator.clipboard.writeText(props.event.rawLine)
  }
}

// Jump to timeline
const jumpToTimeline = () => {
  if (props.event) {
    emit('jump-to-timeline', props.event)
    emit('close')
  }
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="visible && event" class="modal-overlay" @click.self="emit('close')">
        <div class="modal-container">
          <!-- Header -->
          <header class="modal-header">
            <div class="header-left">
              <span class="event-gcid">GC #{{ event.gcid }}</span>
              <span
                class="event-type-badge"
                :style="{ '--type-color': getGCTypeColor(event.eventType) }"
              >
                {{ formatEventType(event.eventType) }}
              </span>
              <span v-if="event.pause > 100" class="pause-warning">
                {{ event.pause > 500 ? 'Critical' : 'Long' }} Pause
              </span>
            </div>
            <div class="header-right">
              <button class="icon-btn" @click="jumpToTimeline" title="View in timeline">
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>
                </svg>
              </button>
              <button class="icon-btn close-btn" @click="emit('close')">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <line x1="18" y1="6" x2="6" y2="18"/>
                  <line x1="6" y1="6" x2="18" y2="18"/>
                </svg>
              </button>
            </div>
          </header>

          <!-- Quick Stats Bar -->
          <div class="quick-stats">
            <div class="stat-item">
              <span class="stat-label">Time</span>
              <span class="stat-value">{{ formatTimestamp(event.startTime) }}</span>
            </div>
            <div class="stat-item" :class="getPauseSeverity(event.pause)">
              <span class="stat-label">Pause</span>
              <span class="stat-value mono">{{ formatDuration(event.pause) }}</span>
            </div>
            <div class="stat-item">
              <span class="stat-label">Interval</span>
              <span class="stat-value mono">{{ formatDuration(event.interval) }}</span>
            </div>
            <div class="stat-item" :class="getPromotionSeverity(event.promotion, event.memory?.heap?.usedAfter || 0)">
              <span class="stat-label">Promotion</span>
              <span class="stat-value mono">{{ formatBytes(event.promotion) }}</span>
            </div>
          </div>

          <!-- Tab Navigation -->
          <nav class="tab-nav">
            <button
              :class="{ active: activeTab === 'overview' }"
              @click="activeTab = 'overview'"
            >
              Overview
            </button>
            <button
              :class="{ active: activeTab === 'memory' }"
              @click="activeTab = 'memory'"
            >
              Memory
            </button>
            <button
              :class="{ active: activeTab === 'phases' }"
              @click="activeTab = 'phases'"
            >
              Phases
            </button>
            <button
              :class="{ active: activeTab === 'raw' }"
              @click="activeTab = 'raw'"
            >
              Raw Log
            </button>
          </nav>

          <!-- Content Area -->
          <div class="modal-content">
            <!-- Overview Tab -->
            <div v-if="activeTab === 'overview'" class="tab-panel">
              <div class="info-grid">
                <section class="info-section">
                  <h3>Event Details</h3>
                  <dl class="info-list">
                    <div class="info-row">
                      <dt>GC ID</dt>
                      <dd class="mono">{{ event.gcid }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Type</dt>
                      <dd>{{ formatEventType(event.eventType) }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Cause</dt>
                      <dd class="cause">{{ getCauseDisplay(event.cause) }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Start Time</dt>
                      <dd>{{ formatTimestamp(event.startTime) }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Duration</dt>
                      <dd class="mono">{{ formatDuration(event.duration) }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Pause Time</dt>
                      <dd class="mono" :class="getPauseSeverity(event.pause)">
                        {{ formatDuration(event.pause) }}
                      </dd>
                    </div>
                  </dl>
                </section>

                <section class="info-section">
                  <h3>Allocation & Reclamation</h3>
                  <dl class="info-list">
                    <div class="info-row">
                      <dt>Allocation</dt>
                      <dd class="mono">{{ formatBytes(event.allocation) }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Promotion</dt>
                      <dd class="mono">{{ formatBytes(event.promotion) }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Reclamation</dt>
                      <dd class="mono">{{ formatBytes(event.reclamation) }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Interval</dt>
                      <dd class="mono">{{ formatDuration(event.interval) }}</dd>
                    </div>
                  </dl>
                </section>

                <section v-if="event.cpuTime" class="info-section">
                  <h3>CPU Time</h3>
                  <dl class="info-list">
                    <div class="info-row">
                      <dt>User</dt>
                      <dd class="mono">{{ event.cpuTime.user.toFixed(2) }}ms</dd>
                    </div>
                    <div class="info-row">
                      <dt>System</dt>
                      <dd class="mono">{{ event.cpuTime.sys.toFixed(2) }}ms</dd>
                    </div>
                    <div class="info-row">
                      <dt>Real</dt>
                      <dd class="mono">{{ event.cpuTime.real.toFixed(2) }}ms</dd>
                    </div>
                  </dl>
                </section>

                <section v-if="event.referenceGC" class="info-section">
                  <h3>Reference GC</h3>
                  <dl class="info-list">
                    <div class="info-row">
                      <dt>Soft</dt>
                      <dd class="mono">{{ event.referenceGC.softRefs }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Weak</dt>
                      <dd class="mono">{{ event.referenceGC.weakRefs }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Final</dt>
                      <dd class="mono">{{ event.referenceGC.finalRefs }}</dd>
                    </div>
                    <div class="info-row">
                      <dt>Phantom</dt>
                      <dd class="mono">{{ event.referenceGC.phantomRefs }}</dd>
                    </div>
                  </dl>
                </section>

                <section v-if="event.flags && (event.flags.initialMark || event.flags.prepareMixed || event.flags.toSpaceExhausted)" class="info-section">
                  <h3>Flags</h3>
                  <div class="flags-list">
                    <span v-if="event.flags.initialMark" class="flag-badge">Initial Mark</span>
                    <span v-if="event.flags.prepareMixed" class="flag-badge">Prepare Mixed</span>
                    <span v-if="event.flags.toSpaceExhausted" class="flag-badge critical">To-Space Exhausted</span>
                  </div>
                </section>
              </div>
            </div>

            <!-- Memory Tab -->
            <div v-if="activeTab === 'memory'" class="tab-panel">
              <div class="memory-grid">
                <div v-if="event.memory?.heap" class="memory-card">
                  <header>
                    <h4>Heap</h4>
                    <span v-if="getMemoryChange(event.memory.heap.usedBefore, event.memory.heap.usedAfter)" class="change-badge">
                      {{ getMemoryChange(event.memory.heap.usedBefore, event.memory.heap.usedAfter)?.sign
                      }}{{ formatBytes(Math.abs(getMemoryChange(event.memory.heap.usedBefore, event.memory.heap.usedAfter)?.change || 0)) }}
                    </span>
                  </header>
                  <div class="memory-bars">
                    <div class="bar-row">
                      <span class="bar-label">Before</span>
                      <div class="bar-container">
                        <div
                          class="bar-fill"
                          :style="{
                            width: event.memory.heap.capacity > 0
                              ? `${(event.memory.heap.usedBefore / event.memory.heap.capacity) * 100}%`
                              : '0%'
                          }"
                        ></div>
                      </div>
                      <span class="bar-value mono">{{ formatBytes(event.memory.heap.usedBefore) }}</span>
                    </div>
                    <div class="bar-row">
                      <span class="bar-label">After</span>
                      <div class="bar-container">
                        <div
                          class="bar-fill after"
                          :style="{
                            width: event.memory.heap.capacity > 0
                              ? `${(event.memory.heap.usedAfter / event.memory.heap.capacity) * 100}%`
                              : '0%'
                          }"
                        ></div>
                      </div>
                      <span class="bar-value mono">{{ formatBytes(event.memory.heap.usedAfter) }}</span>
                    </div>
                  </div>
                  <div class="capacity">Capacity: {{ formatBytes(event.memory.heap.capacity) }}</div>
                </div>

                <div v-if="event.memory?.young" class="memory-card">
                  <header>
                    <h4>Young Generation</h4>
                    <span v-if="getMemoryChange(event.memory.young.usedBefore, event.memory.young.usedAfter)" class="change-badge">
                      {{ getMemoryChange(event.memory.young.usedBefore, event.memory.young.usedAfter)?.sign
                      }}{{ formatBytes(Math.abs(getMemoryChange(event.memory.young.usedBefore, event.memory.young.usedAfter)?.change || 0)) }}
                    </span>
                  </header>
                  <div class="memory-bars">
                    <div class="bar-row">
                      <span class="bar-label">Before</span>
                      <div class="bar-container young">
                        <div
                          class="bar-fill"
                          :style="{
                            width: event.memory.young.capacity > 0
                              ? `${(event.memory.young.usedBefore / event.memory.young.capacity) * 100}%`
                              : '0%'
                          }"
                        ></div>
                      </div>
                      <span class="bar-value mono">{{ formatBytes(event.memory.young.usedBefore) }}</span>
                    </div>
                    <div class="bar-row">
                      <span class="bar-label">After</span>
                      <div class="bar-container young">
                        <div
                          class="bar-fill after"
                          :style="{
                            width: event.memory.young.capacity > 0
                              ? `${(event.memory.young.usedAfter / event.memory.young.capacity) * 100}%`
                              : '0%'
                          }"
                        ></div>
                      </div>
                      <span class="bar-value mono">{{ formatBytes(event.memory.young.usedAfter) }}</span>
                    </div>
                  </div>
                  <div class="capacity">Capacity: {{ formatBytes(event.memory.young.capacity) }}</div>
                </div>

                <div v-if="event.memory?.old" class="memory-card">
                  <header>
                    <h4>Old Generation</h4>
                    <span v-if="getMemoryChange(event.memory.old.usedBefore, event.memory.old.usedAfter)" class="change-badge">
                      {{ getMemoryChange(event.memory.old.usedBefore, event.memory.old.usedAfter)?.sign
                      }}{{ formatBytes(Math.abs(getMemoryChange(event.memory.old.usedBefore, event.memory.old.usedAfter)?.change || 0)) }}
                    </span>
                  </header>
                  <div class="memory-bars">
                    <div class="bar-row">
                      <span class="bar-label">Before</span>
                      <div class="bar-container old">
                        <div
                          class="bar-fill"
                          :style="{
                            width: event.memory.old.capacity > 0
                              ? `${(event.memory.old.usedBefore / event.memory.old.capacity) * 100}%`
                              : '0%'
                          }"
                        ></div>
                      </div>
                      <span class="bar-value mono">{{ formatBytes(event.memory.old.usedBefore) }}</span>
                    </div>
                    <div class="bar-row">
                      <span class="bar-label">After</span>
                      <div class="bar-container old">
                        <div
                          class="bar-fill after"
                          :style="{
                            width: event.memory.old.capacity > 0
                              ? `${(event.memory.old.usedAfter / event.memory.old.capacity) * 100}%`
                              : '0%'
                          }"
                        ></div>
                      </div>
                      <span class="bar-value mono">{{ formatBytes(event.memory.old.usedAfter) }}</span>
                    </div>
                  </div>
                  <div class="capacity">Capacity: {{ formatBytes(event.memory.old.capacity) }}</div>
                </div>

                <div v-if="event.memory?.metaspace" class="memory-card">
                  <header>
                    <h4>Metaspace</h4>
                  </header>
                  <div class="memory-bars">
                    <div class="bar-row">
                      <span class="bar-label">Before</span>
                      <div class="bar-container meta">
                        <div
                          class="bar-fill"
                          :style="{
                            width: event.memory.metaspace.capacity > 0
                              ? `${(event.memory.metaspace.usedBefore / event.memory.metaspace.capacity) * 100}%`
                              : '0%'
                          }"
                        ></div>
                      </div>
                      <span class="bar-value mono">{{ formatBytes(event.memory.metaspace.usedBefore) }}</span>
                    </div>
                    <div class="bar-row">
                      <span class="bar-label">After</span>
                      <div class="bar-container meta">
                        <div
                          class="bar-fill after"
                          :style="{
                            width: event.memory.metaspace.capacity > 0
                              ? `${(event.memory.metaspace.usedAfter / event.memory.metaspace.capacity) * 100}%`
                              : '0%'
                          }"
                        ></div>
                      </div>
                      <span class="bar-value mono">{{ formatBytes(event.memory.metaspace.usedAfter) }}</span>
                    </div>
                  </div>
                  <div class="capacity">Capacity: {{ formatBytes(event.memory.metaspace.capacity) }}</div>
                </div>

                <div v-if="!event.memory" class="no-data">
                  No memory data available for this event
                </div>
              </div>
            </div>

            <!-- Phases Tab -->
            <div v-if="activeTab === 'phases'" class="tab-panel">
              <div v-if="event.phases && event.phases.length > 0" class="phases-list">
                <div
                  v-for="(phase, index) in event.phases"
                  :key="index"
                  class="phase-item"
                >
                  <div class="phase-info">
                    <span class="phase-name">{{ phase.eventType }}</span>
                    <span class="phase-duration mono">{{ formatDuration(phase.duration) }}</span>
                  </div>
                  <div class="phase-bar-container">
                    <div
                      class="phase-bar"
                      :style="{
                        width: `${Math.min((phase.duration / event.duration) * 100, 100)}%`
                      }"
                    ></div>
                  </div>
                </div>
              </div>
              <div v-else class="no-data">
                No phase information available for this event
              </div>
            </div>

            <!-- Raw Log Tab -->
            <div v-if="activeTab === 'raw'" class="tab-panel">
              <div class="raw-log-container">
                <div class="raw-log-header">
                  <span>Raw GC Log Line</span>
                  <button class="copy-btn" @click="copyRawLog">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <rect x="9" y="9" width="13" height="13" rx="2" ry="2"/>
                      <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>
                    </svg>
                    Copy
                  </button>
                </div>
                <pre v-if="event.rawLine" class="raw-log-content">{{ event.rawLine }}</pre>
                <div v-else class="no-data">
                  Raw log line not available
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style lang="scss" scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.6);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  padding: var(--spacing-lg, 24px);
}

.modal-container {
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-xl, 12px);
  width: 100%;
  max-width: 800px;
  max-height: 90vh;
  display: flex;
  flex-direction: column;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.25);
  overflow: hidden;
}

// Header
.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--spacing-md, 16px) var(--spacing-lg, 24px);
  border-bottom: 1px solid var(--border-color, #e5e3df);
  background: var(--bg-tertiary, #f5f5f5);
}

.header-left {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm, 8px);
}

.event-gcid {
  font-size: var(--text-lg, 18px);
  font-weight: 700;
  color: var(--text-primary, #1a1a1a);
}

.event-type-badge {
  display: inline-flex;
  align-items: center;
  padding: 4px 10px;
  border-radius: var(--radius-sm, 4px);
  background: color-mix(in srgb, var(--type-color) 15%, transparent);
  color: var(--type-color);
  font-size: var(--text-xs, 12px);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.pause-warning {
  padding: 4px 8px;
  border-radius: var(--radius-sm, 4px);
  background: var(--warning, #f59e0b);
  color: white;
  font-size: var(--text-xs, 12px);
  font-weight: 600;
  text-transform: uppercase;

  &.critical {
    background: var(--error, #dc2626);
  }
}

.header-right {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm, 8px);
}

.icon-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border: none;
  background: transparent;
  border-radius: var(--radius-md, 8px);
  color: var(--text-secondary, #5c5c5c);
  cursor: pointer;
  transition: all 0.15s ease;

  &:hover {
    background: var(--bg-secondary, #fff);
    color: var(--accent-primary, #0d9488);
  }

  &.close-btn:hover {
    color: var(--error, #dc2626);
  }
}

// Quick Stats
.quick-stats {
  display: flex;
  gap: 1px;
  background: var(--border-color, #e5e3df);
  padding: 1px;
}

.stat-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: var(--spacing-sm, 12px);
  background: var(--bg-secondary, #fff);

  &.warning {
    background: color-mix(in srgb, var(--warning, #f59e0b) 10%, transparent);
    .stat-value { color: var(--warning, #f59e0b); }
  }

  &.critical {
    background: color-mix(in srgb, var(--error, #dc2626) 10%, transparent);
    .stat-value { color: var(--error, #dc2626); }
  }
}

.stat-label {
  font-size: var(--text-xs, 11px);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-muted, #8a8a8a);
  margin-bottom: 2px;
}

.stat-value {
  font-size: var(--text-base, 15px);
  font-weight: 600;
  color: var(--text-primary, #1a1a1a);
}

// Tab Navigation
.tab-nav {
  display: flex;
  border-bottom: 1px solid var(--border-color, #e5e3df);
  padding: 0 var(--spacing-lg, 24px);
  background: var(--bg-secondary, #fff);

  button {
    padding: var(--spacing-sm, 12px) var(--spacing-md, 16px);
    border: none;
    background: transparent;
    font-size: var(--text-sm, 14px);
    font-weight: 500;
    color: var(--text-secondary, #5c5c5c);
    cursor: pointer;
    position: relative;
    transition: color 0.15s ease;

    &:hover {
      color: var(--text-primary, #1a1a1a);
    }

    &.active {
      color: var(--accent-primary, #0d9488);
      font-weight: 600;

      &::after {
        content: '';
        position: absolute;
        bottom: -1px;
        left: 0;
        right: 0;
        height: 2px;
        background: var(--accent-primary, #0d9488);
      }
    }
  }
}

// Content
.modal-content {
  flex: 1;
  overflow: auto;
  padding: var(--spacing-lg, 24px);
}

.tab-panel {
  animation: fadeIn 0.2s ease;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}

// Info Grid
.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: var(--spacing-lg, 24px);
}

.info-section {
  h3 {
    font-size: var(--text-sm, 14px);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--text-muted, #8a8a8a);
    margin: 0 0 var(--spacing-sm, 12px);
    padding-bottom: var(--spacing-xs, 8px);
    border-bottom: 1px solid var(--border-color, #e5e3df);
  }
}

.info-list {
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--spacing-xs, 8px);
}

.info-row {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  padding: var(--spacing-xs, 4px) 0;

  dt {
    font-size: var(--text-sm, 14px);
    color: var(--text-secondary, #5c5c5c);
  }

  dd {
    font-size: var(--text-sm, 14px);
    color: var(--text-primary, #1a1a1a);
    font-weight: 500;

    &.cause {
      max-width: 200px;
      text-align: right;
      word-break: break-word;
    }

    &.warning { color: var(--warning, #f59e0b); }
    &.critical { color: var(--error, #dc2626); }
  }
}

.flags-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-xs, 8px);
}

.flag-badge {
  padding: 4px 10px;
  border-radius: var(--radius-sm, 4px);
  background: var(--bg-tertiary, #f0eeea);
  font-size: var(--text-xs, 12px);
  font-weight: 500;
  color: var(--text-secondary, #5c5c5c);

  &.critical {
    background: color-mix(in srgb, var(--error, #dc2626) 15%, transparent);
    color: var(--error, #dc2626);
  }
}

// Memory Grid
.memory-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: var(--spacing-md, 16px);
}

.memory-card {
  background: var(--bg-tertiary, #f5f5f5);
  border-radius: var(--radius-md, 8px);
  padding: var(--spacing-md, 16px);

  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: var(--spacing-sm, 12px);

    h4 {
      margin: 0;
      font-size: var(--text-sm, 14px);
      font-weight: 600;
      color: var(--text-primary, #1a1a1a);
    }
  }

  .change-badge {
    font-size: var(--text-xs, 11px);
    font-weight: 600;
    padding: 2px 8px;
    border-radius: var(--radius-sm, 4px);
    background: var(--bg-secondary, #fff);
    color: var(--text-secondary, #5c5c5c);
  }
}

.memory-bars {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-xs, 8px);
  margin-bottom: var(--spacing-sm, 12px);
}

.bar-row {
  display: grid;
  grid-template-columns: 50px 1fr 80px;
  align-items: center;
  gap: var(--spacing-sm, 12px);
}

.bar-label {
  font-size: var(--text-xs, 12px);
  color: var(--text-muted, #8a8a8a);
}

.bar-container {
  height: 8px;
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-sm, 4px);
  overflow: hidden;

  .bar-fill {
    height: 100%;
    background: var(--accent-primary, #0d9488);
    border-radius: var(--radius-sm, 4px);
    transition: width 0.3s ease;

    &.after {
      background: var(--success, #10b981);
    }
  }

  &.young .bar-fill {
    background: #3b82f6;
    &.after { background: #60a5fa; }
  }

  &.old .bar-fill {
    background: #f59e0b;
    &.after { background: #fbbf24; }
  }

  &.meta .bar-fill {
    background: #8b5cf6;
    &.after { background: #a78bfa; }
  }
}

.bar-value {
  font-size: var(--text-xs, 12px);
  text-align: right;
  color: var(--text-secondary, #5c5c5c);
}

.capacity {
  font-size: var(--text-xs, 11px);
  color: var(--text-muted, #8a8a8a);
  text-align: right;
}

// Phases
.phases-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm, 12px);
}

.phase-item {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-xs, 6px);
}

.phase-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.phase-name {
  font-size: var(--text-sm, 14px);
  font-weight: 500;
  color: var(--text-primary, #1a1a1a);
}

.phase-duration {
  font-size: var(--text-sm, 14px);
  color: var(--text-secondary, #5c5c5c);
}

.phase-bar-container {
  height: 6px;
  background: var(--bg-tertiary, #f5f5f5);
  border-radius: var(--radius-sm, 4px);
  overflow: hidden;
}

.phase-bar {
  height: 100%;
  background: linear-gradient(90deg, var(--accent-primary, #0d9488), color-mix(in srgb, var(--accent-primary, #0d9488) 70%, transparent));
  border-radius: var(--radius-sm, 4px);
}

// Raw Log
.raw-log-container {
  background: var(--bg-tertiary, #1a1a1a);
  border-radius: var(--radius-md, 8px);
  overflow: hidden;
}

.raw-log-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--spacing-sm, 12px) var(--spacing-md, 16px);
  background: var(--bg-primary, #0a0a0a);
  color: var(--text-muted, #8a8a8a);
  font-size: var(--text-xs, 12px);
  font-weight: 500;
}

.copy-btn {
  display: flex;
  align-items: center;
  gap: var(--spacing-xs, 4px);
  padding: 4px 8px;
  border: none;
  background: transparent;
  color: var(--text-muted, #8a8a8a);
  font-size: var(--text-xs, 12px);
  cursor: pointer;
  border-radius: var(--radius-sm, 4px);
  transition: all 0.15s ease;

  &:hover {
    background: rgba(255, 255, 255, 0.1);
    color: var(--text-secondary, #ccc);
  }
}

.raw-log-content {
  margin: 0;
  padding: var(--spacing-md, 16px);
  font-family: var(--font-mono, 'IBM Plex Mono', monospace);
  font-size: var(--text-xs, 12px);
  line-height: 1.6;
  color: #e5e5e5;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 300px;
  overflow: auto;
}

// No Data
.no-data {
  padding: var(--spacing-xl, 32px);
  text-align: center;
  color: var(--text-muted, #8a8a8a);
  font-size: var(--text-sm, 14px);
}

// Mono
.mono {
  font-family: var(--font-mono, 'IBM Plex Mono', monospace);
}

// Modal Transitions
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.2s ease;

  .modal-container {
    transition: transform 0.2s ease, opacity 0.2s ease;
  }
}

.modal-enter-from,
.modal-leave-to {
  opacity: 0;

  .modal-container {
    transform: scale(0.95) translateY(10px);
    opacity: 0;
  }
}

// Responsive
@media (max-width: 640px) {
  .modal-overlay {
    padding: 0;
    align-items: flex-end;
  }

  .modal-container {
    max-height: 85vh;
    border-radius: var(--radius-xl, 12px) var(--radius-xl, 12px) 0 0;
  }

  .quick-stats {
    flex-wrap: wrap;

    .stat-item {
      min-width: 50%;
    }
  }

  .info-grid {
    grid-template-columns: 1fr;
  }

  .memory-grid {
    grid-template-columns: 1fr;
  }
}
</style>
