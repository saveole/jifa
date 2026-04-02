# GC Analyzer - Deployment Guide

GC Analyzer is a high-performance GC log analysis service built with Go. It provides real-time GC log parsing, statistical analysis, and diagnostic capabilities through both REST API and WebSocket connections.

## Features

- Real-time GC log parsing and monitoring
- G1 GC unified logging format support
- Statistical analysis with percentile calculations
- Intelligent GC diagnosis and recommendations
- WebSocket real-time updates
- Single container deployment with embedded frontend
- MongoDB for persistent storage

## Quick Start

### Prerequisites

- Docker 20.10+
- Docker Compose 2.0+ (optional)

### Using Docker Compose (Recommended)

1. Clone the repository:
```bash
cd gc-analyzer
```

2. Create environment file:
```bash
cp .env.example .env
# Edit .env to match your configuration
```

3. Start the services:
```bash
docker-compose up -d
```

4. Access the application:
- Web UI: http://localhost:8080
- API: http://localhost:8080/api/v1
- Mongo Express (optional): http://localhost:8081

### Using Docker Only

1. Build the image:
```bash
docker build -t gc-analyzer:latest .
```

2. Run with MongoDB:
```bash
# Start MongoDB first
docker run -d --name mongodb mongo:7.0

# Start GC Analyzer
docker run -d \
  --name gc-analyzer \
  -p 8080:8080 \
  -e MONGODB_URI=mongodb://mongodb:27017 \
  -v gc-analyzer-data:/app/data \
  --link mongodb:mongodb \
  gc-analyzer:latest
```

## Configuration

### Environment Variables

See `.env.example` for all available configuration options.

#### Server Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_PORT` | Server listen port | `8080` |
| `GIN_MODE` | Gin mode (debug/release) | `release` |
| `SERVER_READ_TIMEOUT` | Read timeout | `30s` |
| `SERVER_WRITE_TIMEOUT` | Write timeout | `30s` |
| `SERVER_IDLE_TIMEOUT` | Idle timeout | `120s` |

#### MongoDB Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `MONGODB_URI` | MongoDB connection URI | `mongodb://localhost:27017` |
| `MONGODB_DATABASE` | Database name | `gc_analyzer` |
| `MONGODB_CONNECT_TIMEOUT` | Connection timeout | `10s` |

#### Storage Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `STORAGE_PATH` | Path for uploaded files | `./data` |
| `LOG_MOUNT_PATH` | Host log path to mount | `/var/log` |

#### Analyzer Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `ANALYZER_LONG_PAUSE_THRESHOLD` | Long GC pause threshold | `100ms` |
| `ANALYZER_FREQUENT_GC_THRESHOLD` | Frequent GC interval threshold | `500ms` |
| `ANALYZER_DATA_RETENTION_DAYS` | Data retention period | `14` |
| `ANALYZER_CLEANUP_SCHEDULE_HOUR` | Cleanup hour (0-23) | `2` |

## API Endpoints

### Health Check

```
GET /api/v1/health     # Basic health check
GET /api/v1/ready      # Readiness check (includes MongoDB)
GET /api/v1/live       # Liveness check
GET /api/v1/metrics    # Basic metrics
```

### File Management

```
GET    /api/v1/files                      # List all files
POST   /api/v1/files                      # Create file entry
POST   /api/v1/files/upload               # Upload GC log file
GET    /api/v1/files/:id                  # Get file details
DELETE /api/v1/files/:id                  # Delete file
POST   /api/v1/files/:id/pause            # Pause file monitoring
POST   /api/v1/files/:id/resume           # Resume file monitoring
POST   /api/v1/files/:id/parse            # Parse file
GET    /api/v1/files/:id/progress         # Get parse progress
POST   /api/v1/files/:id/cancel           # Cancel parsing
```

### Events

```
GET  /api/v1/files/:id/events             # List events (paginated)
GET  /api/v1/files/:id/events/latest      # Get latest event
GET  /api/v1/files/:id/events/count       # Count events
GET  /api/v1/files/:id/events/long-pause  # Get long pause events
GET  /api/v1/events/:id                   # Get event by ID
```

### Statistics & Diagnosis

```
GET  /api/v1/files/:id/statistics         # Get statistics
POST /api/v1/files/:id/statistics/calculate  # Recalculate statistics
GET  /api/v1/files/:id/diagnosis          # Get diagnosis
POST /api/v1/files/:id/diagnosis/run      # Run diagnosis
```

### Cleanup

```
GET  /api/v1/cleanup/stats                # Storage statistics
GET  /api/v1/cleanup/status               # Cleanup status
POST /api/v1/cleanup/run                  # Trigger cleanup
POST /api/v1/cleanup/dry-run              # Dry run cleanup
```

### WebSocket

```
WS /api/v1/ws                             # WebSocket connection
```

## WebSocket Messages

### Subscribe to File Events

```json
{
  "type": "subscribe",
  "topic": "file:FILE_ID"
}
```

### Subscribe to Statistics

```json
{
  "type": "subscribe",
  "topic": "statistics:FILE_ID"
}
```

### Event Notification

```json
{
  "type": "event",
  "topic": "file:FILE_ID",
  "data": { /* GCEvent */ }
}
```

## Volume Mounts

### Docker Compose Volumes

| Volume | Description |
|--------|-------------|
| `gc-analyzer-data` | Persistent file storage |
| `mongodb-data` | MongoDB data persistence |
| `${LOG_MOUNT_PATH}` | Host logs mounted read-only |

### Mounting Host Logs for Analysis

To analyze GC logs from the host system:

```yaml
services:
  gc-analyzer:
    volumes:
      - /path/to/your/logs:/host-logs:ro
```

Then create file entries pointing to `/host-logs/your-gc.log`.

## Health Checks

The container includes built-in health checks:

```bash
# Check container health
docker inspect --format='{{.State.Health.Status}}' gc-analyzer
```

## Troubleshooting

### Container won't start

1. Check logs: `docker logs gc-analyzer`
2. Verify MongoDB is running: `docker logs gc-analyzer-mongodb`
3. Check environment variables: `docker exec gc-analyzer env`

### MongoDB connection issues

1. Ensure MongoDB is running: `docker ps | grep mongo`
2. Check network connectivity: `docker exec gc-analyzer ping mongodb`
3. Verify MONGODB_URI is correct

### Frontend not loading

1. Check if the binary was built with embedded files
2. Verify `/assets` and `/` routes return content
3. Check browser console for errors

## Development

### Building Locally

```bash
# Build frontend first
cd frontend && npm install && npm run build

# Copy frontend dist to static directory
cp -r frontend/dist internal/static/dist

# Build Go binary
go build -o gc-analyzer ./cmd/server
```

### Running Tests

```bash
go test -v ./...
```

## Security Considerations

1. The container runs as a non-root user (uid 1000)
2. Host log mounts are read-only
3. MongoDB should be secured in production
4. Enable authentication for Mongo Express in production

## License

Apache License 2.0
