# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Eclipse Jifa is an online analyzer for Java profiling files: Heap Dump, GC Log, Thread Dump, and JFR files. It provides both a web frontend and backend services for analyzing JVM diagnostic data.

## Build Commands

```bash
# Full build (compiles, runs tests, builds frontend)
./gradlew build

# Build without running tests
./gradlew build -x test

# Clean build
./gradlew clean build
```

## Test Commands

```bash
# Run all tests
./gradlew test

# Run tests for a specific module
./gradlew :server:test
./gradlew :common:test
./gradlew :analysis:test
./gradlew :analysis:heap-dump:impl:test

# Run a specific test class
./gradlew :<module>:test --tests "org.eclipse.jifa.server.TestClassName"

# Run a specific test method
./gradlew :<module>:test --tests "org.eclipse.jifa.server.TestClassName.testMethodName"
```

## Running the Application

```bash
# Run in standalone mode (single-node, uses H2 database)
./gradlew :server:runStandaloneWorker

# Run standalone with MySQL
./gradlew :server:runStandaloneWorkerWithMysql

# Run in cluster mode - master node
./gradlew :server:runMaster

# Run in cluster mode - static worker node
./gradlew :server:runStaticWorker
```

## Frontend Development

```bash
cd frontend

# Install dependencies
npm install

# Development server with hot-reload
npm run dev

# Build for production
npm run build

# Type checking
npm run type-check

# Lint
npm run lint

# Run unit tests
npm run test:unit
```

## Architecture

### Module Structure

- **`common/`** - Shared utilities, domain objects, and common code (Guava, Gson, Commons-Lang, Commons-IO)
- **`analysis/`** - Analysis framework base module
  - **`analysis/heap-dump/`** - Heap dump analysis (further divided into api, impl, provider, hook, eclipse-mat-deps)
  - **`analysis/gc-log/`** - GC log analysis
  - **`analysis/thread-dump/`** - Thread dump analysis
  - **`analysis/jfr/`** - Java Flight Recorder analysis
- **`server/`** - Spring Boot backend application
- **`frontend/`** - Vue 3 + TypeScript + Vite frontend
- **`site/`** - Documentation site (GitHub Pages)

### Backend Architecture

The server is a Spring Boot 3.x application with the following key packages:
- `controller/` - REST API endpoints
- `service/` - Business logic layer
- `domain/` - JPA entities and domain objects
- `repository/` - Spring Data JPA repositories
- `component/` - Reusable Spring components
- `configurer/` - Spring configuration classes
- `filter/` - Web filters
- `enums/` - Server-specific enums

### Deployment Roles

Jifa supports multiple deployment roles (configured via `--jifa.role=<role>`):
- **STANDALONE_WORKER** - Single-node deployment, uses H2 by default
- **MASTER** - Cluster master node, manages elastic workers via Kubernetes
- **ELASTIC_WORKER** - Dynamically spawned worker pods (managed by master)
- **STATIC_WORKER** - Fixed worker nodes in cluster mode

### Frontend Architecture

Vue 3 application with:
- **Pinia** for state management
- **Vue Router** for routing
- **Element Plus** for UI components
- **ECharts** and **Chart.js** for visualizations
- **Axios** for HTTP requests
- **WebSocket/STOMP** for real-time updates

Frontend components are organized by analysis type:
- `components/heapdump/` - Heap dump analysis views
- `components/gclog/` - GC log analysis views
- `components/jfr/` - JFR analysis views
- `components/threaddump/` - Thread dump analysis views

### Analysis API Pattern

The analysis framework uses an annotation-based API system:
- `@Api` annotation marks classes that expose analysis APIs
- `AbstractApiExecutor` handles API execution
- APIs are discovered and registered via the `ApiService`
- Each analysis module (heap-dump, gc-log, etc.) implements its own set of APIs

## Key Configuration

Server configuration is managed via `Configuration.java` with properties prefixed by `jifa.`:
- `jifa.role` - Deployment role (required)
- `jifa.storage-path` - File storage location (required except for master with K8s)
- `jifa.port` - Server port (default: 8102)
- `jifa.allow-login` - Enable authentication
- `jifa.allow-anonymous-access` - Allow anonymous access (default: true)

## Notes

- Java 17 is required (configured via toolchain)
- Uses Lombok extensively - ensure annotation processing is enabled
- Frontend build output goes to `server/src/main/resources/static/`
- Tests use JUnit 5 with Mockito
