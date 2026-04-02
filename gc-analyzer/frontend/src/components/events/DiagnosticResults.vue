<script setup lang="ts">
import { computed, ref } from 'vue'
import type { GCDiagnosis, Issue, AbnormalType } from '@/types'

interface Props {
  diagnosis: GCDiagnosis | null
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
})

const emit = defineEmits<{
  (e: 'jump-to-events', gcids: number[]): void
  (e: 'jump-to-timeline', timeRange: { start: number; end: number }): void
}>()

// Expanded issue state
const expandedIssues = ref<Set<AbnormalType>>(new Set())

// Toggle issue expansion
const toggleIssue = (issue: Issue) => {
  if (expandedIssues.value.has(issue.type)) {
    expandedIssues.value.delete(issue.type)
  } else {
    expandedIssues.value.add(issue.type)
  }
}

// Get severity config
const getSeverityConfig = (severity: string) => {
  switch (severity) {
    case 'critical':
      return {
        label: 'Critical',
        icon: 'M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z',
        class: 'critical'
      }
    case 'warning':
      return {
        label: 'Warning',
        icon: 'M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z',
        class: 'warning'
      }
    default:
      return {
        label: 'Info',
        icon: 'M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z',
        class: 'info'
      }
  }
}

// Get issue type display name
const getIssueTypeDisplay = (type: AbnormalType): string => {
  const displayNames: Record<AbnormalType, string> = {
    'LONG_YOUNG_GC_PAUSE': 'Long Young GC Pause',
    'LONG_G1_REMARK': 'Long G1 Remark',
    'FREQUENT_YOUNG_GC': 'Frequent Young GC',
    'HEAP_MEMORY_FULL_GC': 'Heap Memory Full GC',
    'METASPACE_FULL_GC': 'Metaspace Full GC',
    'OUT_OF_MEMORY': 'Out of Memory',
    'SYSTEM_GC': 'System GC',
    'ALLOCATION_STALL': 'Allocation Stall',
  }
  return displayNames[type] || type
}

// Get suggestion type icon
const getSuggestionIcon = (type: string): string => {
  switch (type.toLowerCase()) {
    case 'heap':
    case 'memory':
      return 'M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2z'
    case 'gc':
    case 'collector':
      return 'M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15'
    case 'jvm':
    case 'flag':
      return 'M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4'
    case 'application':
    case 'code':
      return 'M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4'
    default:
      return 'M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z'
  }
}

// Sort issues by severity
const sortedIssues = computed(() => {
  if (!props.diagnosis?.issues) return []
  const severityOrder = { critical: 0, warning: 1, info: 2 }
  return [...props.diagnosis.issues].sort((a, b) =>
    severityOrder[a.severity] - severityOrder[b.severity]
  )
})

// Issue counts
const issueCounts = computed(() => {
  const issues = props.diagnosis?.issues || []
  return {
    critical: issues.filter(i => i.severity === 'critical').length,
    warning: issues.filter(i => i.severity === 'warning').length,
    info: issues.filter(i => i.severity === 'info').length,
    total: issues.length
  }
})

// Health score color
const healthScoreColor = computed(() => {
  const score = props.diagnosis?.healthScore ?? 100
  if (score >= 80) return 'excellent'
  if (score >= 60) return 'good'
  if (score >= 40) return 'fair'
  if (score >= 20) return 'poor'
  return 'critical'
})

// Jump to events
const jumpToEvents = (issue: Issue) => {
  if (issue.eventGcids && issue.eventGcids.length > 0) {
    emit('jump-to-events', issue.eventGcids)
  }
}

// Jump to timeline
const jumpToTimeline = (issue: Issue) => {
  if (issue.timeRanges && issue.timeRanges.length > 0) {
    // Use first time range
    const range = issue.timeRanges[0]
    emit('jump-to-timeline', { start: range.start, end: range.end })
  }
}
</script>

<template>
  <div class="diagnostic-results" v-loading="loading">
    <!-- Health Score Header -->
    <div class="health-header">
      <div class="health-score" :class="healthScoreColor">
        <svg class="score-ring" viewBox="0 0 100 100">
          <circle
            class="score-bg"
            cx="50" cy="50" r="45"
            fill="none"
            stroke-width="8"
          />
          <circle
            class="score-fill"
            cx="50" cy="50" r="45"
            fill="none"
            stroke-width="8"
            :stroke-dasharray="`${(diagnosis?.healthScore ?? 100) * 2.83} 283`"
          />
        </svg>
        <div class="score-content">
          <span class="score-value">{{ diagnosis?.healthScore ?? 100 }}</span>
          <span class="score-label">Health Score</span>
        </div>
      </div>

      <div class="issue-summary">
        <div class="summary-title">Issues Found</div>
        <div class="summary-counts">
          <span v-if="issueCounts.critical > 0" class="count critical">
            {{ issueCounts.critical }} Critical
          </span>
          <span v-if="issueCounts.warning > 0" class="count warning">
            {{ issueCounts.warning }} Warning
          </span>
          <span v-if="issueCounts.info > 0" class="count info">
            {{ issueCounts.info }} Info
          </span>
          <span v-if="issueCounts.total === 0" class="count none">
            No issues detected
          </span>
        </div>
      </div>
    </div>

    <!-- Empty State -->
    <div v-if="!loading && (!diagnosis || sortedIssues.length === 0)" class="empty-state">
      <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
        <path d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"/>
      </svg>
      <h3>Looking Good!</h3>
      <p>No GC issues detected in this log file</p>
    </div>

    <!-- Issues List -->
    <div v-else class="issues-list">
      <div
        v-for="issue in sortedIssues"
        :key="issue.type"
        class="issue-card"
        :class="getSeverityConfig(issue.severity).class"
      >
        <!-- Issue Header -->
        <div class="issue-header" @click="toggleIssue(issue)">
          <div class="issue-title-row">
            <div class="severity-indicator" :class="getSeverityConfig(issue.severity).class">
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path :d="getSeverityConfig(issue.severity).icon"/>
              </svg>
            </div>
            <div class="issue-title">
              <h4>{{ getIssueTypeDisplay(issue.type) }}</h4>
              <span class="event-count" v-if="issue.eventGcids?.length">
                {{ issue.eventGcids.length }} event{{ issue.eventGcids.length > 1 ? 's' : '' }}
              </span>
            </div>
          </div>
          <div class="issue-actions">
            <span class="severity-badge" :class="getSeverityConfig(issue.severity).class">
              {{ getSeverityConfig(issue.severity).label }}
            </span>
            <svg
              class="expand-icon"
              :class="{ expanded: expandedIssues.has(issue.type) }"
              width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"
            >
              <path d="M19 9l-7 7-7-7"/>
            </svg>
          </div>
        </div>

        <!-- Issue Description (always visible) -->
        <div class="issue-description">
          {{ issue.description }}
        </div>

        <!-- Expanded Content -->
        <Transition name="expand">
          <div v-if="expandedIssues.has(issue.type)" class="issue-details">
            <!-- Quick Actions -->
            <div class="quick-actions">
              <button
                v-if="issue.eventGcids?.length"
                class="action-btn"
                @click.stop="jumpToEvents(issue)"
              >
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M3 10h18M3 14h18m-9-4v8m-7 0h14a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z"/>
                </svg>
                View Events
              </button>
              <button
                v-if="issue.timeRanges?.length"
                class="action-btn"
                @click.stop="jumpToTimeline(issue)"
              >
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>
                </svg>
                View in Timeline
              </button>
            </div>

            <!-- Affected Events -->
            <div v-if="issue.eventGcids?.length" class="affected-section">
              <h5>Affected Events</h5>
              <div class="gcid-chips">
                <span
                  v-for="gcid in issue.eventGcids.slice(0, 10)"
                  :key="gcid"
                  class="gcid-chip"
                  @click="$emit('jump-to-events', [gcid])"
                >
                  #{{ gcid }}
                </span>
                <span v-if="issue.eventGcids.length > 10" class="more-chip">
                  +{{ issue.eventGcids.length - 10 }} more
                </span>
              </div>
            </div>

            <!-- Suggestions -->
            <div v-if="issue.suggestions?.length" class="suggestions-section">
              <h5>Recommendations</h5>
              <div class="suggestions-list">
                <div
                  v-for="(suggestion, idx) in issue.suggestions"
                  :key="idx"
                  class="suggestion-item"
                >
                  <div class="suggestion-icon">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path :d="getSuggestionIcon(suggestion.type)"/>
                    </svg>
                  </div>
                  <div class="suggestion-content">
                    <span class="suggestion-type">{{ suggestion.type }}</span>
                    <p>{{ suggestion.description }}</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </Transition>
      </div>
    </div>

    <!-- Most Serious Problem Callout -->
    <div v-if="diagnosis?.mostSeriousProblem" class="serious-problem-callout">
      <div class="callout-header">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"/>
        </svg>
        <span>Most Critical Issue</span>
      </div>
      <p>{{ diagnosis.mostSeriousProblem.description }}</p>
      <button class="callout-action" @click="jumpToEvents(diagnosis.mostSeriousProblem)">
        View affected events
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M9 5l7 7-7 7"/>
        </svg>
      </button>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.diagnostic-results {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-lg, 24px);
}

// Health Header
.health-header {
  display: flex;
  align-items: center;
  gap: var(--spacing-xl, 32px);
  padding: var(--spacing-lg, 24px);
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-lg, 12px);
  border: 1px solid var(--border-color, #e5e3df);
}

.health-score {
  position: relative;
  width: 100px;
  height: 100px;
  flex-shrink: 0;

  &.excellent { --score-color: #10b981; }
  &.good { --score-color: #3b82f6; }
  &.fair { --score-color: #f59e0b; }
  &.poor { --score-color: #f97316; }
  &.critical { --score-color: #ef4444; }
}

.score-ring {
  transform: rotate(-90deg);
  width: 100%;
  height: 100%;

  .score-bg {
    stroke: var(--bg-tertiary, #f5f5f5);
  }

  .score-fill {
    stroke: var(--score-color, #10b981);
    stroke-linecap: round;
    transition: stroke-dasharray 0.6s ease;
  }
}

.score-content {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.score-value {
  font-size: var(--text-2xl, 28px);
  font-weight: 700;
  color: var(--text-primary, #1a1a1a);
  line-height: 1;
}

.score-label {
  font-size: var(--text-xs, 11px);
  font-weight: 500;
  color: var(--text-muted, #8a8a8a);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin-top: 2px;
}

.issue-summary {
  flex: 1;
}

.summary-title {
  font-size: var(--text-sm, 14px);
  font-weight: 600;
  color: var(--text-primary, #1a1a1a);
  margin-bottom: var(--spacing-xs, 8px);
}

.summary-counts {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-sm, 8px);
}

.count {
  font-size: var(--text-xs, 12px);
  font-weight: 500;
  padding: 4px 10px;
  border-radius: var(--radius-sm, 4px);

  &.critical {
    background: rgba(239, 68, 68, 0.1);
    color: #ef4444;
  }

  &.warning {
    background: rgba(245, 158, 11, 0.1);
    color: #f59e0b;
  }

  &.info {
    background: rgba(59, 130, 246, 0.1);
    color: #3b82f6;
  }

  &.none {
    background: rgba(16, 185, 129, 0.1);
    color: #10b981;
  }
}

// Empty State
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: var(--spacing-2xl, 48px) var(--spacing-lg, 24px);
  text-align: center;
  color: var(--text-muted, #8a8a8a);
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-lg, 12px);
  border: 1px solid var(--border-color, #e5e3df);

  svg {
    margin-bottom: var(--spacing-md, 16px);
    color: #10b981;
  }

  h3 {
    margin: 0 0 var(--spacing-xs, 8px);
    font-size: var(--text-lg, 18px);
    font-weight: 600;
    color: var(--text-primary, #1a1a1a);
  }

  p {
    margin: 0;
    font-size: var(--text-sm, 14px);
  }
}

// Issues List
.issues-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm, 12px);
}

.issue-card {
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-md, 8px);
  border: 1px solid var(--border-color, #e5e3df);
  overflow: hidden;
  transition: border-color 0.15s ease;

  &.critical {
    border-left: 3px solid #ef4444;
  }

  &.warning {
    border-left: 3px solid #f59e0b;
  }

  &.info {
    border-left: 3px solid #3b82f6;
  }
}

.issue-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--spacing-md, 16px);
  cursor: pointer;
  transition: background 0.15s ease;

  &:hover {
    background: var(--bg-tertiary, #f5f5f5);
  }
}

.issue-title-row {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm, 12px);
}

.severity-indicator {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: var(--radius-sm, 6px);

  &.critical {
    background: rgba(239, 68, 68, 0.1);
    color: #ef4444;
  }

  &.warning {
    background: rgba(245, 158, 11, 0.1);
    color: #f59e0b;
  }

  &.info {
    background: rgba(59, 130, 246, 0.1);
    color: #3b82f6;
  }
}

.issue-title {
  h4 {
    margin: 0;
    font-size: var(--text-sm, 14px);
    font-weight: 600;
    color: var(--text-primary, #1a1a1a);
  }

  .event-count {
    font-size: var(--text-xs, 12px);
    color: var(--text-muted, #8a8a8a);
  }
}

.issue-actions {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm, 12px);
}

.severity-badge {
  font-size: var(--text-xs, 11px);
  font-weight: 600;
  padding: 3px 8px;
  border-radius: var(--radius-sm, 4px);
  text-transform: uppercase;
  letter-spacing: 0.03em;

  &.critical {
    background: #ef4444;
    color: white;
  }

  &.warning {
    background: #f59e0b;
    color: white;
  }

  &.info {
    background: #3b82f6;
    color: white;
  }
}

.expand-icon {
  color: var(--text-muted, #8a8a8a);
  transition: transform 0.2s ease;

  &.expanded {
    transform: rotate(180deg);
  }
}

.issue-description {
  padding: 0 var(--spacing-md, 16px) var(--spacing-md, 16px);
  font-size: var(--text-sm, 14px);
  color: var(--text-secondary, #5c5c5c);
  line-height: 1.5;
}

// Issue Details (Expanded)
.issue-details {
  padding: var(--spacing-md, 16px);
  border-top: 1px solid var(--border-color, #e5e3df);
  background: var(--bg-tertiary, #fafafa);
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md, 16px);
}

.quick-actions {
  display: flex;
  gap: var(--spacing-sm, 8px);
}

.action-btn {
  display: inline-flex;
  align-items: center;
  gap: var(--spacing-xs, 6px);
  padding: 6px 12px;
  border: 1px solid var(--border-color, #e5e3df);
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-sm, 6px);
  font-size: var(--text-xs, 12px);
  font-weight: 500;
  color: var(--text-secondary, #5c5c5c);
  cursor: pointer;
  transition: all 0.15s ease;

  &:hover {
    border-color: var(--accent-primary, #0d9488);
    color: var(--accent-primary, #0d9488);
  }
}

.affected-section,
.suggestions-section {
  h5 {
    margin: 0 0 var(--spacing-sm, 8px);
    font-size: var(--text-xs, 12px);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--text-muted, #8a8a8a);
  }
}

.gcid-chips {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-xs, 6px);
}

.gcid-chip {
  display: inline-flex;
  padding: 3px 8px;
  background: var(--bg-secondary, #fff);
  border: 1px solid var(--border-color, #e5e3df);
  border-radius: var(--radius-sm, 4px);
  font-size: var(--text-xs, 11px);
  font-family: var(--font-mono, 'IBM Plex Mono', monospace);
  color: var(--text-secondary, #5c5c5c);
  cursor: pointer;
  transition: all 0.15s ease;

  &:hover {
    border-color: var(--accent-primary, #0d9488);
    color: var(--accent-primary, #0d9488);
  }
}

.more-chip {
  display: inline-flex;
  padding: 3px 8px;
  background: var(--bg-tertiary, #f0eeea);
  border-radius: var(--radius-sm, 4px);
  font-size: var(--text-xs, 11px);
  color: var(--text-muted, #8a8a8a);
}

.suggestions-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm, 10px);
}

.suggestion-item {
  display: flex;
  gap: var(--spacing-sm, 12px);
  padding: var(--spacing-sm, 12px);
  background: var(--bg-secondary, #fff);
  border-radius: var(--radius-sm, 6px);
  border: 1px solid var(--border-color, #e5e3df);
}

.suggestion-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: var(--radius-sm, 6px);
  background: rgba(13, 148, 136, 0.1);
  color: var(--accent-primary, #0d9488);
  flex-shrink: 0;
}

.suggestion-content {
  flex: 1;
  min-width: 0;

  .suggestion-type {
    display: inline-block;
    font-size: var(--text-xs, 11px);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.03em;
    color: var(--text-muted, #8a8a8a);
    margin-bottom: 2px;
  }

  p {
    margin: 0;
    font-size: var(--text-sm, 14px);
    color: var(--text-primary, #1a1a1a);
    line-height: 1.4;
  }
}

// Most Serious Problem Callout
.serious-problem-callout {
  padding: var(--spacing-md, 16px);
  background: linear-gradient(135deg, rgba(239, 68, 68, 0.05) 0%, rgba(239, 68, 68, 0.1) 100%);
  border: 1px solid rgba(239, 68, 68, 0.2);
  border-radius: var(--radius-md, 8px);

  .callout-header {
    display: flex;
    align-items: center;
    gap: var(--spacing-sm, 8px);
    margin-bottom: var(--spacing-sm, 8px);
    color: #ef4444;
    font-weight: 600;
    font-size: var(--text-sm, 14px);
  }

  p {
    margin: 0 0 var(--spacing-sm, 12px);
    font-size: var(--text-sm, 14px);
    color: var(--text-secondary, #5c5c5c);
    line-height: 1.5;
  }

  .callout-action {
    display: inline-flex;
    align-items: center;
    gap: var(--spacing-xs, 6px);
    padding: 6px 12px;
    background: #ef4444;
    color: white;
    border: none;
    border-radius: var(--radius-sm, 6px);
    font-size: var(--text-xs, 12px);
    font-weight: 500;
    cursor: pointer;
    transition: background 0.15s ease;

    &:hover {
      background: #dc2626;
    }
  }
}

// Expand Transition
.expand-enter-active,
.expand-leave-active {
  transition: all 0.2s ease;
  overflow: hidden;
}

.expand-enter-from,
.expand-leave-to {
  opacity: 0;
  max-height: 0;
  padding-top: 0;
  padding-bottom: 0;
}

.expand-enter-to,
.expand-leave-from {
  max-height: 500px;
}

// Responsive
@media (max-width: 640px) {
  .health-header {
    flex-direction: column;
    text-align: center;
    gap: var(--spacing-md, 16px);
  }

  .health-score {
    width: 80px;
    height: 80px;
  }

  .score-value {
    font-size: var(--text-xl, 24px);
  }

  .issue-header {
    flex-direction: column;
    align-items: flex-start;
    gap: var(--spacing-sm, 8px);
  }

  .issue-actions {
    width: 100%;
    justify-content: space-between;
  }

  .quick-actions {
    flex-direction: column;
  }
}
</style>
