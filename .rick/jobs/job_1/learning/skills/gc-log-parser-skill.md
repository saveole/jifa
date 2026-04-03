# GC Log Parser Skill

**技能名称**: JVM GC 日志解析器
**适用场景**: 需要解析和分析 JVM GC 日志的项目
**技术栈**: Go
**复杂度**: 中等

## 📋 技能描述

这是一个可复用的技能，用于解析 JVM G1 GC 的 unified logging 格式日志，提取 GC 事件、内存信息、CPU 时间等关键数据。

## 🎯 适用场景

- JVM 性能分析工具
- GC 日志分析平台
- APM 系统集成
- 故障诊断工具

## 📦 核心组件

### 1. LineType 识别器

**文件**: `internal/parser/linetype.go`

**功能**: 根据日志标签识别行类型

**支持的行类型**:
- `GCStart`: `[gc,start]` - GC 事件开始
- `GCEnd`: `[gc]` - GC 事件结束
- `Heap`: `[gc,heap]` - 堆区域信息
- `Metaspace`: `[gc,metaspace]` - 元空间信息
- `CPU`: `[gc,cpu]` - CPU 时间
- `Phases`: `[gc,phases]` - GC 阶段
- `Marking`: `[gc,marking]` - 并发标记
- `Init`: `[gc,init]` - GC 初始化
- `Reference`: `[gc,ref]` - 引用处理
- `Task`: `[gc,task]` - GC 任务
- `Other`: 其他类型

### 2. 解析器状态机

**文件**: `internal/parser/state.go`

**功能**: 管理多行事件聚合和状态转换

**核心结构**:
```go
type ParserState struct {
    PendingEvents  map[string]*GCEvent  // 未完成的事件
    CompletedEvents []*GCEvent          // 已完成的事件
    LastEventTime   time.Time           // 上次事件时间
    Errors          []*ParseError       // 解析错误
}
```

**关键方法**:
- `AddPendingEvent()`: 添加未完成事件
- `CompleteEvent()`: 完成事件并计算 interval
- `FlushPendingEvents()`: 刷新所有未完成事件（处理截断日志）

### 3. G1 GC 解析器

**文件**: `internal/parser/g1.go`

**功能**: 解析 G1 GC 日志并生成 GC 事件

**支持的 GC 类型**:
- Pause Young (Normal)
- Pause Young (Concurrent Start)
- Pause Young (Prepare Mixed)
- Pause Young (Mixed)
- Pause Remark
- Pause Cleanup
- Concurrent Mark Cycle

**核心方法**:
```go
// 流式解析
func (p *G1Parser) ParseStream(ctx context.Context, reader io.Reader) <-chan *GCEvent

// 批量解析
func (p *G1Parser) ParseAll(reader io.Reader) ([]*GCEvent, error)
```

## 🔧 使用方法

### 基本使用

```go
package main

import (
    "os"
    "your-project/internal/parser"
)

func main() {
    // 1. 创建解析器
    p := parser.NewG1Parser("file-id")

    // 2. 打开日志文件
    file, err := os.Open("gc.log")
    if err != nil {
        panic(err)
    }
    defer file.Close()

    // 3. 批量解析
    events, err := p.ParseAll(file)
    if err != nil {
        panic(err)
    }

    // 4. 处理事件
    for _, event := range events {
        fmt.Printf("GC Event: %s, Pause: %v\n", event.EventType, event.Pause)
    }
}
```

### 流式解析（大文件）

```go
func processLargeFile(filename string) {
    file, _ := os.Open(filename)
    defer file.Close()

    p := parser.NewG1Parser("file-id")
    
    ctx := context.Background()
    eventChan := p.ParseStream(ctx, file)

    for event := range eventChan {
        // 实时处理事件
        processEvent(event)
    }
}
```

## 📊 数据模型

### GCEvent

```go
type GCEvent struct {
    GCID          string           // GC 事件 ID
    EventType     string           // 事件类型
    Cause         string           // GC 原因
    Timestamp     time.Time        // 时间戳
    Pause         time.Duration    // 暂停时间
    Interval      time.Duration    // 与上次 GC 的间隔
    Memory        MemoryInfo       // 内存信息
    Phases        []PhaseInfo      // GC 阶段
    CpuTime       *CpuTime         // CPU 时间
    Promotion     *int64           // 晋升大小
    Allocation    *int64           // 分配大小
    Reclamation   *int64           // 回收大小
    ReferenceGC   *ReferenceGC     // 引用 GC
    Flags         GCEventFlags     // 事件标志
}

type MemoryInfo struct {
    Young     *GCMemoryItem  // 年轻代
    Old       *GCMemoryItem  // 老年代
    Heap      *GCMemoryItem  // 整个堆
    Metaspace *GCMemoryItem  // 元空间
}

type GCMemoryItem struct {
    UsedBefore int64  // GC 前使用量
    UsedAfter  int64  // GC 后使用量
    Capacity   int64  // 容量
}

type PhaseInfo struct {
    Name     string
    Duration time.Duration
}

type CpuTime struct {
    User   time.Duration
    Sys    time.Duration
    Real   time.Duration
}

type ReferenceGC struct {
    SoftRefProcessingTime  time.Duration
    WeakRefProcessingTime  time.Duration
    FinalRefProcessingTime time.Duration
    PhantomRefProcessingTime time.Duration
}

type GCEventFlags struct {
    InitialMark      bool
    PrepareMixed     bool
    ToSpaceExhausted bool
}
```

## 🎨 扩展指南

### 添加新的 GC 类型

1. 在 `g1.go` 中添加新的事件类型识别：
```go
func (p *G1Parser) handleNewGCType(line string, state *ParserState) {
    // 解析逻辑
}
```

2. 更新 `handleGCStart` 或 `handleGCEnd` 方法

### 支持 CMS/Parallel GC

1. 创建新的解析器文件：`cms.go`, `parallel.go`
2. 实现 `Parser` 接口：
```go
type Parser interface {
    ParseStream(ctx context.Context, reader io.Reader) <-chan *GCEvent
    ParseAll(reader io.Reader) ([]*GCEvent, error)
}
```

### 添加自定义字段

1. 扩展 `GCEvent` 结构体
2. 在相应的 handler 方法中解析新字段
3. 更新测试用例

## ⚡ 性能优化

### 当前性能

- 单行解析: ~12μs
- 5.5MB 文件: ~1.66s
- 内存使用: ~2x 文件大小

### 优化建议

1. **并行解析**:
```go
// 使用 goroutine pool 并行解析多个文件
func ParallelParse(filenames []string) []*GCEvent {
    pool := worker.New(10)
    // ...
}
```

2. **缓冲优化**:
```go
// 使用更大的缓冲区
reader := bufio.NewReaderSize(file, 64*1024)
```

3. **内存池**:
```go
var eventPool = sync.Pool{
    New: func() interface{} {
        return &GCEvent{}
    },
}
```

## 🧪 测试

### 单元测试

```bash
go test -v ./internal/parser/
```

### 性能测试

```bash
go test -bench=. ./internal/parser/
```

### 使用真实日志测试

```go
func TestWithRealLog(t *testing.T) {
    file, _ := os.Open("testdata/real-gc.log")
    p := NewG1Parser("test")
    
    events, err := p.ParseAll(file)
    assert.NoError(t, err)
    assert.True(t, len(events) > 0)
}
```

## 📚 参考资料

- [JEP 158: Unified JVM Logging](https://openjdk.org/jeps/158)
- [G1 Garbage Collector](https://www.oracle.com/technical-resources/articles/java/g1gc.html)
- [GC Tuning Guide](https://docs.oracle.com/en/java/javase/17/gctuning/)

## 🔗 相关技能

- **File Watcher Skill**: 实时监控日志文件变化
- **WebSocket Push Skill**: 实时推送解析结果
- **Statistics Calculator Skill**: 计算统计指标
- **Diagnosis Engine Skill**: 生成诊断报告

## 📝 版本历史

- **v1.0** (2026-04-02): 初始版本，支持 G1 GC unified logging
- **待开发**: 支持 CMS, Parallel, ZGC 等其他 GC 类型

## 🤝 贡献

欢迎贡献代码和建议！

### 添加新 GC 类型支持的步骤

1. Fork 项目
2. 创建新分支 (`git checkout -b feature/add-cms-parser`)
3. 实现新解析器
4. 添加测试用例
5. 提交 PR

### 代码规范

- 遵循 Go 代码规范
- 添加详细注释
- 编写单元测试
- 更新文档
