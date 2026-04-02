# GC Log Analyzer - Go Rewrite Design Document

**Date:** 2025-04-02
**Author:** Claude Code
**Status:** Draft

## Overview

A Go-based GC log analyzer for monitoring and analyzing G1 GC logs from Java applications. This is a **lightweight monitoring tool** that coexists with the existing Jifa Java implementation, focusing on real-time monitoring scenarios while Jifa handles comprehensive offline analysis.

**Key Features:**
- Real-time incremental log monitoring (tail -f style)
- Historical file upload and analysis
- Statistical analysis and visualization
- Problem diagnosis with suggestions aligned with Jifa

## Test Data

Production GC logs available in `docs/data/`:

| File | Size | Lines | GC Events | Event Types |
|------|------|-------|-----------|-------------|
| `p1_gc.log` | 5.5MB | 55,132 | 3,726 | Young (Normal), Young (Concurrent Start), Remark, Cleanup |
| `p1_gc.log.3` | 20MB | 211,001 | 14,403 | Young (Normal), Young (Mixed), Young (Prepare Mixed), Remark, Cleanup |

**Environment:**
- JDK: 17.0.7+7
- GC: G1 GC
- Heap: 2868M max, 2M regions
- Workers: 2 parallel, 1 concurrent

**Coverage:**
- Regular Young GC (G1 Evacuation Pause)
- Mixed GC (G1 Evacuation Pause)
- Concurrent Start Young GC (Metadata GC Threshold)
- G1 Remark/Cleanup phases
- Concurrent marking operations
- String Deduplication events

## Requirements Summary

| Aspect | Requirement |
|--------|-------------|
| GC Type | G1 GC only |
| JDK Version | **JDK 17+** (unified logging format, no JDK 8 support) |
| Scale | 1-5 applications |
| Access | Web interface |
| Processing | Real-time incremental monitoring (tail -f style) + **historical file analysis** |
| Features | Basic statistics, timeline charts, memory analysis, **full problem diagnosis** |
| Storage | MongoDB (existing instance, **14-day auto cleanup**) |
| Deployment | Docker with volume-mounted GC logs |
| **Project Type** | **Lightweight monitoring tool** (coexists with Jifa Java implementation) |

## Design Decisions (Confirmed 2026-04-02)

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Project scope | **Independent repository** | Lightweight monitoring tool, coexists with Jifa Java implementation |
| JDK support | **JDK 17+ only** | JDK 8 still uses old logging format, not in scope |
| Diagnosis types | **Align with Jifa AbnormalType** | LONG_YOUNG_GC_PAUSE, FREQUENT_YOUNG_GC, HEAP_MEMORY_FULL_GC, METASPACE_FULL_GC, OUT_OF_MEMORY, LONG_G1_REMARK, SYSTEM_GC |
| Data retention | **14 days auto cleanup** | Background task runs daily at 2 AM |
| Frontend location | **gc-analyzer/frontend/** | Independent Vue 3 app, copy components from Jifa |
| Database | **MongoDB** | Existing instance available, good fit for time-series event data |

## Architecture

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        gc-analyzer                              │
│                    (Single Go Binary)                           │
│                                                                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐ │
│  │  HTTP       │  │  Log        │  │  Analysis Engine        │ │
│  │  Server     │  │  Watcher    │  │                         │ │
│  │  (Gin)      │  │  (fsnotify) │  │  ┌─────────────────┐   │ │
│  └──────┬──────┘  └──────┬──────┘  │  │ G1 GC Parser    │   │ │
│         │                │         │  └─────────────────┘   │ │
│         │                │         │  ┌─────────────────┐   │ │
│         │                │         │  │ Stats Calculator│   │ │
│         │                │         │  └─────────────────┘   │ │
│         │                │         │  ┌─────────────────┐   │ │
│         │                │         │  │ Diagnoser       │   │ │
│         │                │         │  └─────────────────┘   │ │
│         │                │         └────────────┬────────────┘ │
│         │                │                      │              │
│         │                └──────────────────────┤              │
│         │                                       │              │
│  ┌──────▼───────────────────────────────────────▼──────────┐  │
│  │                    MongoDB Driver                        │  │
│  └─────────────────────────────┬────────────────────────────┘  │
│                                │                               │
│  ┌─────────────────────────────▼────────────────────────────┐  │
│  │              Embedded Static Files (Vue3)                 │  │
│  └──────────────────────────────────────────────────────────┘  │
│                                                                 │
└─────────────────────────────┬───────────────────────────────────┘
                              │
                      ┌───────▼────────┐
                      │    MongoDB     │
                      │   (Existing)   │
                      └────────────────┘
```

### Core Components

| Component | Technology | Responsibility |
|-----------|------------|----------------|
| HTTP Server | Gin | REST API + static file serving |
| Log Watcher | fsnotify + tail | Monitor file changes, incremental read |
| Parser | Hand-written parser | Parse G1 GC unified logging format |
| Stats Calculator | - | Calculate statistics (throughput, pause distribution) |
| Diagnoser | - | Anomaly detection + suggestions |
| Storage | mongo-driver | Persist GC events and analysis results |

## Data Model (MongoDB)

### Collections

```
MongoDB
├── files              # File management (corresponds to Jifa FileEntity)
├── gc_events          # GC events (corresponds to Jifa GCEvent)
├── gc_models          # GC model (corresponds to Jifa GCModel, aggregated results)
└── gc_diagnoses       # Diagnosis results
```

### 1. files

```javascript
{
    "_id": ObjectId("..."),
    "name": "order-service-gc.log",
    "path": "/logs/order-service/gc.log",
    "size": 23456789,
    "type": "GC_LOG",
    "status": "active",           // active | paused | stopped
    "watch_offset": 12345678,     // Current parsing position
    "last_modified": ISODate("..."),
    "metadata": {
        "collector_type": "G1",
        "jdk_version": "17.0.8",
        "jvm_options": ["-Xmx4g", "-XX:+UseG1GC"]
    },
    "created_at": ISODate("..."),
    "updated_at": ISODate("...")
}
```

### 2. gc_events

```javascript
{
    "_id": ObjectId("..."),
    "file_id": ObjectId("..."),
    "gcid": 1,
    "event_type": "G1EvacuationPause",
    "cause": "G1EvacuationPause",

    "start_time": 12345.678,
    "duration": 45.2,
    "pause": 45.2,
    "interval": 1500.0,
    "cause_interval": 3000.0,

    "memory": {
        "young": {"used_before": 268435456, "used_after": 0, "capacity": 3145728},
        "old": {"used_before": 1073741824, "used_after": 1107296256, "capacity": 4294967296},
        "heap": {"used_before": 1342177280, "used_after": 1107296256, "capacity": 7340032},
        "metaspace": {"used_before": 67108864, "used_after": 67108864, "capacity": 1091584}
    },

    "promotion": 30720,
    "allocation": 262144000,
    "reclamation": 129830912,

    "phases": [
        {"event_type": "GC Pause", "duration": 45.2, "memory": {...}}
    ],

    "cpu_time": {"user": 35.2, "sys": 10.0, "real": 45.2},
    "reference_gc": {"soft_refs": 0, "weak_refs": 150, "final_refs": 0, "phantom_refs": 0},

    "flags": {
        "initial_mark": false,
        "prepare_mixed": false,
        "to_space_exhausted": false
    },

    "raw_line": "[2024-01-15T10:30:45.123+0800][gc] ...",
    "created_at": ISODate("...")
}

// Indexes
db.gc_events.createIndex({ "file_id": 1, "gcid": 1 }, { unique: true })
db.gc_events.createIndex({ "file_id": 1, "start_time": 1 })
db.gc_events.createIndex({ "file_id": 1, "event_type": 1 })
```

### 3. gc_models

```javascript
{
    "_id": ObjectId("..."),
    "file_id": ObjectId("..."),
    "collector_type": "G1",
    "jdk_version": "17.0.8",

    "statistics": {
        "pause": {
            "total_count": 1500,
            "total_time_ms": 67500,
            "avg_ms": 45.0,
            "max_ms": 230.5,
            "min_ms": 12.3,
            "p50": 38.2,
            "p90": 85.6,
            "p95": 120.3,
            "p99": 185.7
        },
        "phase": {
            "young_gc": {"count": 1400, "total_time_ms": 56000, "avg_ms": 40.0},
            "mixed_gc": {"count": 100, "total_time_ms": 11500, "avg_ms": 115.0}
        },
        "memory": {
            "avg_heap_used": 4194304,
            "max_heap_used": 6291456,
            "avg_old_used": 2097152
        }
    },

    "throughput": 98.5,
    "time_range": {
        "start": ISODate("..."),
        "end": ISODate("..."),
        "duration_seconds": 3600
    },
    "updated_at": ISODate("...")
}
```

### 4. gc_diagnoses

```javascript
{
    "_id": ObjectId("..."),
    "file_id": ObjectId("..."),

    "issues": [
        {
            // Aligned with Jifa AbnormalType
            "type": "LONG_YOUNG_GC_PAUSE",  // or: FREQUENT_YOUNG_GC, HEAP_MEMORY_FULL_GC, etc.
            "severity": "warning",          // critical | warning | info
            "description": "Detected multiple GC pauses exceeding 100ms",
            "event_gcids": [123, 456, 789],
            "time_ranges": [                // Time ranges for the issue
                {"start": 12345.0, "end": 12645.0}
            ],
            "suggestions": [                // List of suggestions (aligned with Jifa)
                {
                    "type": "INCREASE_HEAP",
                    "description": "Consider increasing heap size or tuning G1 region size"
                }
            ]
        }
    ],

    "most_serious_problem": {           // Most serious issue summary (aligned with Jifa)
        "type": "LONG_YOUNG_GC_PAUSE",
        "time_ranges": [{"start": 12345.0, "end": 12645.0}],
        "suggestions": [...]
    },

    "health_score": 75,                 // 0-100, based on diagnosis results
    "created_at": ISODate("..."),
    "updated_at": ISODate("...")
}
```

#### Supported Diagnosis Types (Aligned with Jifa AbnormalType)

| Type | Description | Detection Criteria |
|------|-------------|-------------------|
| `LONG_YOUNG_GC_PAUSE` | Young GC pause too long | pause > threshold (default 100ms) |
| `LONG_G1_REMARK` | G1 Remark phase too long | remark pause > threshold |
| `FREQUENT_YOUNG_GC` | Young GC too frequent | interval < threshold (default 500ms) |
| `HEAP_MEMORY_FULL_GC` | Full GC caused by heap pressure | Full GC with heap trigger |
| `METASPACE_FULL_GC` | Full GC caused by metaspace | Full GC with metaspace trigger |
| `OUT_OF_MEMORY` | OOM event detected | OOM in log |
| `SYSTEM_GC` | System.gc() called | Explicit System.gc trigger |

## Incremental Log Monitoring

### Processing Flow

```
┌──────────┐    ┌──────────────┐    ┌──────────┐
│ fsnotify │───▶│ parseQueue   │───▶│ Parser   │
│ (events) │    │ (chan string)│    │ Worker   │
│          │    │ cap: 10000   │    │ (1)      │
└──────────┘    └──────────────┘    └──────────┘
     │                  │
     │                  │ Queue full
     ▼                  ▼
  Multiple WRITEs   Backpressure:
  per second        block or drop old
```

### Initial Load (Existing Logs)

```
User input path → Detect file size
                        │
    ┌───────────────────┼───────────────────┐
    │                   │                   │
    ▼                   ▼                   ▼
 < 10MB             10-100MB            > 100MB
    │                   │                   │
 Parse directly    Chunk read         Background goroutine
 all at once       (1MB chunks)       Parallel chunk parsing
                        │                   │
                        └─────────┬─────────┘
                                  │
                         Show progress to frontend
```

### Real-time Monitoring

```go
type LogWatcher struct {
    filePath    string
    offset      int64
    fileModTime time.Time

    parseQueue  chan string    // Bounded queue, backpressure control
    workerWg    sync.WaitGroup
}

func (w *LogWatcher) watchWithDebounce() {
    var debounceTimer *time.Timer
    debounceDelay := 100 * time.Millisecond

    for event := range watcher.Events {
        if debounceTimer != nil {
            debounceTimer.Stop()
        }
        debounceTimer = time.AfterFunc(debounceDelay, func() {
            w.parseFromOffset(w.offset)
        })
    }
}
```

### Log Rotation Handling

```go
func (w *LogWatcher) checkRotate() {
    info, _ := os.Stat(w.filePath)

    // File smaller or mod time changed = possible rotation
    if info.Size() < w.offset || info.ModTime().Before(w.fileModTime) {
        w.notifyRotate()
        w.offset = 0
    }
}
```

## GC Log Parser

### G1 GC Unified Logging Format

```
[0.040s][info][gc] Using G1
[10.234s][info][gc,start     ] GC(0) Pause Young (Normal) (G1 Evacuation Pause)
[10.235s][info][gc,cpu       ] GC(0) User=0.01s Sys=0.00s Real=0.01s
[10.235s][info][gc,heap      ] GC(0) Heap: 128M(512M)->64M(512M)
[10.236s][info][gc           ] GC(0) Pause Young (Normal) (G1 Evacuation Pause) 15.234ms
```

### Parser Architecture

```go
type LineType int

const (
    LineTypeGCStart     LineType = iota
    LineTypeGCEnd
    LineTypeHeap
    LineTypeMetaspace
    LineTypeCPU
    LineTypeReference
    LineTypeRegion
    LineTypeOther
)

type ParserState struct {
    currentGCID   int
    currentEvent  *GCEvent
    pendingEvents map[int]*GCEvent
}

func (p *Parser) ParseLine(line string) *GCEvent {
    lineType := p.identifyLine(line)

    switch lineType {
    case LineTypeGCStart:
        gcid := p.extractGCID(line)
        p.state.currentEvent = NewGCEvent(gcid)
        p.state.pendingEvents[gcid] = p.state.currentEvent

    case LineTypeHeap:
        if p.state.currentEvent != nil {
            p.parseHeapInfo(line, p.state.currentEvent)
        }

    case LineTypeGCEnd:
        gcid := p.extractGCID(line)
        if event, ok := p.state.pendingEvents[gcid]; ok {
            p.parseEndInfo(line, event)
            delete(p.state.pendingEvents, gcid)
            return event
        }
    }

    return nil
}
```

## REST API

### Endpoints

```
/api/v1
├── /files                    # File/monitoring session management
│   ├── POST   /              # Add monitoring file (path-based, real-time)
│   ├── POST   /upload        # Upload historical file for analysis
│   ├── GET    /              # List all files
│   ├── GET    /:id           # Get file details
│   ├── DELETE /:id           # Stop and remove file/monitoring
│   ├── POST   /:id/pause     # Pause monitoring (real-time only)
│   └── POST   /:id/resume    # Resume monitoring (real-time only)
│
├── /parse                    # Parsing control
│   ├── GET    /:file_id/progress   # Get parsing progress
│   │   ?include_stats=true         # Include partial statistics
│   └── POST   /:file_id/cancel     # Cancel ongoing parsing
│
├── /events                   # GC events query
│   ├── GET    /              # Query events list
│   │   ?file_id=xxx
│   │   &start_time=xxx
│   │   &end_time=xxx
│   │   &event_type=xxx
│   │   &page=1&size=100
│   └── GET    /stream        # WebSocket real-time event stream
│
├── /statistics               # Statistics analysis
│   ├── GET    /:file_id      # Get statistics overview
│   ├── GET    /:file_id/pause      # Pause time distribution
│   ├── GET    /:file_id/memory     # Memory trend
│   └── GET    /:file_id/timeline   # Timeline data
│
├── /diagnoses                # Diagnosis analysis
│   ├── GET    /:file_id      # Get diagnosis results
│   └── POST   /:file_id/refresh  # Re-diagnose
│
└── /health                   # Health check
    └── GET    /              # Service status
```

### File Upload API (Historical Analysis)

```
POST /api/v1/files/upload
Content-Type: multipart/form-data

Request:
- file: GC log file

Response:
{
    "id": "678a1b2c...",
    "name": "gc.log.2024-01-15",
    "size": 52428800,
    "status": "parsing",     // parsing | completed | failed
    "parse_progress": {
        "total_bytes": 52428800,
        "parsed_bytes": 0,
        "percentage": 0,
        "events_parsed": 0
    }
}

GET /api/v1/parse/:file_id/progress

Response:
{
    "status": "parsing",
    "progress": {
        "total_bytes": 52428800,
        "parsed_bytes": 31457280,
        "percentage": 60,
        "events_parsed": 850,
        "elapsed_seconds": 3.2,
        "estimated_remaining_seconds": 2.1
    }
}
```

### WebSocket Real-time Events

```
WS /api/v1/events/stream?file_id=xxx

Client -> Server:
{
    "action": "subscribe",
    "file_id": "678a1b2c..."
}

Server -> Client (on new GC event):
{
    "type": "gc_event",
    "data": {
        "gcid": 1501,
        "event_type": "G1EvacuationPause",
        ...
    }
}

Server -> Client (on statistics update):
{
    "type": "statistics_update",
    "data": {
        "total_events": 1501,
        "throughput": 98.5,
        ...
    }
}
```

## Frontend

### Tech Stack

| Technology | Choice | Reason |
|------------|--------|--------|
| Framework | Vue 3 | Consistent with Jifa, component reuse |
| UI Library | Element Plus | Consistent with Jifa |
| Charts | ECharts | Used in Jifa, GC timeline friendly |
| HTTP | Axios | Standard choice |
| Real-time | WebSocket | Incremental event push |
| Build | Vite | Fast, Vue 3 standard |

### Component Reuse from Jifa

The following components will be copied and adapted from Jifa (`frontend/src/components/gclog/`):

| Jifa Component | Target Component | Notes |
|----------------|------------------|-------|
| `TimeGraph.vue` | `GCTimelineChart.vue` | Timeline visualization |
| `Pause.vue` | `PauseDistribution.vue` | Pause time distribution |
| `MemoryStats.vue` | `MemoryTrend.vue` | Memory trend chart |
| `Diagnosis.vue` | `DiagnosisPanel.vue` | Diagnosis results display |
| `EventView.vue` | `GCEventsTable.vue` | Event list table |
| `Overview.vue` | `StatCards.vue` | Overview statistics cards |
| `utils.ts` | `gc-utils.ts` | Utility functions |

### Page Structure

```
┌─────────────────────────────────────────────────────────────────┐
│  GC Analyzer                                    [File List] [+] │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐                                               │
│  │ File List   │   ┌─────────────────────────────────────────┐ │
│  │             │   │  Dashboard                              │ │
│  │ order-svc   │   │  ┌──────────┐ ┌──────────┐ ┌──────────┐│ │
│  │ user-svc    │   │  │ Throughput│ │ GC Count │ │ Avg Pause││ │
│  │ pay-svc     │   │  │ 98.5%    │ │ 1500     │ │ 45ms     ││ │
│  │             │   │  └──────────┘ └──────────┘ └──────────┘│ │
│  └─────────────┘   │                                         │ │
│                    │  ┌─────────────────────────────────────┐│ │
│                    │  │ GC Timeline Chart (ECharts)         ││ │
│                    │  └─────────────────────────────────────┘│ │
│                    │                                         │ │
│                    │  ┌───────────┐ ┌───────────────────────┐│ │
│                    │  │ Pause Dist│ │ Memory Trend          ││ │
│                    │  └───────────┘ └───────────────────────┘│ │
│                    └─────────────────────────────────────────┘ │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────────────┐
│  │ GC Events Table                                             │
│  │ Time       │ Type        │ Duration │ Memory │ Cause       │
│  │ 10:30:45   │ G1 Young    │ 45ms     │ 128M→64M│ Normal     │
│  └─────────────────────────────────────────────────────────────┘
└─────────────────────────────────────────────────────────────────┘
```

### Component Structure

```
src/
├── components/
│   ├── layout/
│   │   ├── AppHeader.vue
│   │   └── AppSidebar.vue
│   ├── dashboard/
│   │   ├── StatCard.vue
│   │   ├── ThroughputGauge.vue
│   │   └── HealthScore.vue
│   ├── charts/
│   │   ├── GCTimelineChart.vue
│   │   ├── PauseDistribution.vue
│   │   ├── MemoryTrend.vue
│   │   └── GCPhaseBreakdown.vue
│   ├── table/
│   │   └── GCEventsTable.vue
│   └── forms/
│       └── AddFileDialog.vue
├── views/
│   ├── Dashboard.vue
│   ├── FileList.vue
│   └── EventDetail.vue
├── api/
│   ├── files.ts
│   ├── events.ts
│   └── websocket.ts
├── stores/
│   ├── files.ts
│   └── events.ts
└── composables/
    ├── useWebSocket.ts
    └── useGCTimeline.ts
```

## Docker Deployment

### docker-compose.yml

```yaml
version: '3.8'

services:
  gc-analyzer:
    build: .
    container_name: gc-analyzer
    ports:
      - "8080:8080"
    volumes:
      - /var/log/java:/logs:ro
    environment:
      - MONGODB_URI=${MONGODB_URI:-mongodb://localhost:27017/gc_analyzer}
      - GIN_MODE=release
    restart: unless-stopped
```

### Dockerfile

```dockerfile
# Stage 1: Frontend Build
FROM node:lts-alpine AS frontend-builder

WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm ci --only=production

COPY frontend/ .
RUN npm run build

# Stage 2: Backend Build
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s" \
    -o gc-analyzer \
    ./cmd/server

# Stage 3: Runtime
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/gc-analyzer .
COPY --from=frontend-builder /app/frontend/dist ./static

RUN adduser -D -u 1000 appuser
USER appuser

EXPOSE 8080

CMD ["./gc-analyzer"]
```

### Usage

```bash
# Set environment variable
export MONGODB_URI="mongodb://user:password@your-mongo:27017/gc_analyzer"

# Build and run
docker-compose up -d

# Or direct docker run
docker run -d \
  -p 8080:8080 \
  -v /var/log/java:/logs:ro \
  -e MONGODB_URI="mongodb://..." \
  gc-analyzer:latest
```

## Project Structure

```
gc-analyzer/                    # Independent repository
├── cmd/
│   └── server/
│       └── main.go            # Entry point
├── internal/
│   ├── api/
│   │   ├── handler/           # HTTP handlers
│   │   ├── middleware/        # Gin middleware
│   │   └── websocket/         # WebSocket handling
│   ├── parser/
│   │   ├── g1.go              # G1 GC parser
│   │   ├── linetype.go        # Line type identification
│   │   └── state.go           # Parser state machine
│   ├── watcher/
│   │   ├── file_watcher.go    # fsnotify integration
│   │   └── tail.go            # Incremental read
│   ├── service/
│   │   ├── file_service.go    # File management
│   │   ├── event_service.go   # Event queries
│   │   └── parse_service.go   # Parsing orchestration
│   ├── diagnose/
│   │   ├── rules.go           # Diagnosis rules
│   │   └── suggester.go       # Suggestion generation
│   ├── model/
│   │   ├── file.go
│   │   ├── event.go
│   │   ├── statistics.go
│   │   └── diagnosis.go
│   ├── store/
│   │   ├── mongodb.go         # MongoDB client
│   │   └── repository/        # Data access layer
│   └── config/
│       └── config.go          # Configuration
├── pkg/
│   └── timeline/              # Timeline utilities (shared)
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── views/
│   │   ├── api/
│   │   ├── stores/
│   │   └── composables/
│   ├── package.json
│   └── vite.config.ts
├── go.mod
├── go.sum
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## Performance Estimates

| Scenario | Estimated Performance |
|----------|----------------------|
| Initial parse 100MB file | ~10 seconds (single thread) |
| Real-time incremental parsing | 10k+ lines/second |
| MongoDB writes | 10k events/second (batch insert) |
| Memory usage | < 100MB (streaming processing) |

## Implementation Tasks

See task files in `.rick/jobs/job_1/plan/` for detailed implementation plan.

### Task Summary

| Phase | Tasks | Duration |
|-------|-------|----------|
| 1. Core Foundation | task1 (project init), task2 (parser) | 3 days |
| 2. Backend Services | task3 (watcher), task4 (diagnosis), task5 (API), task6 (cleanup) | 5.5 days |
| 3. Frontend | task7 (base), task8 (charts), task9 (events) | 4.5 days |
| 4. Deployment | task10 (Docker) | 1 day |

**Total Estimate: 10-12 days**
