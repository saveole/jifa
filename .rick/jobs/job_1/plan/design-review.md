# GC Log Analyzer Go 版本 - 设计审议报告

**Date:** 2026-04-02
**Status:** Review Complete

## 测试数据

位于 `docs/data/` 目录的生产环境 GC 日志：

| 文件 | 大小 | 行数 | GC 事件数 | 事件类型 |
|------|------|------|-----------|----------|
| `p1_gc.log` | 5.5MB | 55,132 | 3,726 | Young, Remark, Cleanup |
| `p1_gc.log.3` | 20MB | 211,001 | 14,403 | Young, Mixed, Prepare Mixed, Remark, Cleanup |

**环境信息：**
- JDK: 17.0.7+7
- GC: G1 GC
- Heap: 2868M max, 2M regions
- Workers: 2 parallel, 1 concurrent

**覆盖的事件类型：**
1. `Pause Young (Normal) (G1 Evacuation Pause)` - 常规 Young GC
2. `Pause Young (Concurrent Start) (Metadata GC Threshold)` - 并发开始 Young GC
3. `Pause Young (Prepare Mixed) (G1 Evacuation Pause)` - Mixed GC 准备
4. `Pause Young (Mixed) (G1 Evacuation Pause)` - Mixed GC
5. `Pause Remark` - G1 Remark 阶段
6. `Pause Cleanup` - G1 Cleanup 阶段
7. 并发标记/清理操作

## 确认的设计决策

| 决策项 | 确认结果 |
|-------|---------|
| 项目定位 | 轻量级监控工具，与现有 Java 系统并存 |
| 数据库 | MongoDB（已有实例） |
| 诊断类型 | 与现有 Jifa AbnormalType 对齐 |
| 项目位置 | 独立仓库 |
| JDK/收集器 | 仅支持 G1 GC + JDK 17+ |
| 分析模式 | 实时监控 + 历史文件分析 |
| 前端策略 | 复制 Jifa 组件代码，Vue 3 + Element Plus + ECharts |

## 需要修正的设计问题

### 1. 诊断类型需要与 Jifa 对齐

**原设计的 6 种类型（需删除）：**
- LONG_PAUSE, LOW_THROUGHPUT, HIGH_FREQUENCY, MEMORY_LEAK_SUSPECT, MIXED_GC_EXCESS, TO_SPACE_EXHAUSTED

**应对齐的 Jifa AbnormalType（G1 相关）：**
- `LONG_YOUNG_GC_PAUSE` - Young GC 暂停时间过长
- `LONG_G1_REMARK` - G1 Remark 阶段过长
- `FREQUENT_YOUNG_GC` - Young GC 频率过高
- `HEAP_MEMORY_FULL_GC` - 堆内存触发的 Full GC
- `METASPACE_FULL_GC` - Metaspace 触发的 Full GC
- `OUT_OF_MEMORY` - OOM 事件
- `SYSTEM_GC` - System.gc() 调用

### 2. 需要增加历史文件分析能力

原设计侧重实时监控，需要补充：
- 静态文件上传/解析接口
- 完整文件解析流程（而非增量）
- 文件解析进度反馈

### 3. 数据模型需要补全字段

**gc_events 集合缺失字段：**
```javascript
{
    // 新增字段
    "allocation": 262144000,      // 分配量
    "reclamation": 129830912,     // 回收量
    "cause_interval": 3000.0,     // 相同原因的间隔
    "booleans": {                 // 事件标记
        "initial_mark": false,
        "prepare_mixed": false,
        "to_space_exhausted": false,
        "ignore_pause": false
    }
}
```

### 4. 前端组件复用清单

从 Jifa 可复用的组件：
- `TimeGraph.vue` → 时间线图表
- `Pause.vue` → 暂停分布图
- `MemoryStats.vue` → 内存统计
- `Diagnosis.vue` → 诊断结果展示
- `EventView.vue` → 事件列表
- `Overview.vue` → 概览卡片
- `utils.ts` → 工具函数

### 5. 缺失的设计细节

需要补充：
- [ ] 解析错误处理策略（malformed lines, partial writes）
- [ ] WebSocket 重连机制、心跳
- [ ] 日志轮转的完整处理
- [ ] 历史文件解析进度反馈
- [ ] 测试策略

## 修正后的架构调整

### REST API 补充

```
/api/v1
├── /files
│   ├── POST   /upload           # 新增：上传历史文件
│   └── POST   /:id/reparse      # 新增：重新解析文件
│
├── /parse
│   ├── POST   /progress         # 新增：获取解析进度
│   └── POST   /cancel           # 新增：取消解析
```

### 数据模型调整

```javascript
// gc_diagnoses 调整 - 与 Jifa 对齐
{
    "_id": ObjectId("..."),
    "file_id": ObjectId("..."),

    "issues": [
        {
            "type": "LONG_YOUNG_GC_PAUSE",  // 使用 Jifa 类型名
            "severity": "warning",
            "description": "...",
            "event_gcids": [123, 456],
            "time_ranges": [                // 新增：时间段列表
                {"start": 12345.0, "end": 12645.0}
            ],
            "suggestions": [                // 改为列表
                {
                    "type": "INCREASE_HEAP",
                    "description": "..."
                }
            ]
        }
    ],

    "most_serious_problem": {       // 新增：最严重问题摘要
        "type": "LONG_YOUNG_GC_PAUSE",
        "time_ranges": [...],
        "suggestions": [...]
    },

    "health_score": 75,
    "created_at": ISODate("...")
}
```

## 建议的实现顺序

1. **Phase 1: 核心基础** (后端数据层 + 解析器)
2. **Phase 2: 实时监控** (文件监控 + WebSocket)
3. **Phase 3: 诊断分析** (诊断引擎 + 统计计算)
4. **Phase 4: 前端界面** (Vue 3 + 组件复用)
5. **Phase 5: 部署运维** (Docker + 清理任务)
