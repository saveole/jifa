# 依赖关系
task1

# 任务名称
实现 G1 GC 日志解析器

# 任务目标
实现 G1 GC unified logging 格式（JDK 17+）的解析器，能够正确解析 GC 事件的各个字段，包括时间戳、内存区域、CPU 时间、Reference GC 等。支持流式解析和批量解析两种模式。

# 测试数据
使用 `docs/data/` 目录下的生产环境日志：
- `p1_gc.log` (5.5MB, 3,726 GC 事件)
- `p1_gc.log.3` (20MB, 14,403 GC 事件，包含 Mixed GC)

# 关键结果
1. 完成 LineType 识别器（start, end, heap, metaspace, cpu, reference, region, phases, marking）
2. 完成 GCEvent 状态机解析器实现
3. 完成多行 GC 事件聚合逻辑（一个 GC 事件跨多行）
4. 实现解析错误处理和恢复机制（记录错误行但继续解析）
5. 支持所有测试数据中的事件类型：
   - Pause Young (Normal/Concurrent Start/Prepare Mixed/Mixed)
   - Pause Remark, Pause Cleanup
   - Concurrent Mark/Cleanup
6. 添加解析性能基准测试

# 测试方法
1. 使用 `docs/data/p1_gc.log` 验证 Young/Remark/Cleanup 解析
2. 使用 `docs/data/p1_gc.log.3` 验证 Mixed GC 解析
3. 对比解析结果与 Jifa Java 解析器输出一致性
4. 注入格式错误的日志行，验证错误处理不中断解析
5. 运行性能基准测试：20MB 文件解析 < 2 秒
6. 测试边界情况：空文件、超大行、截断的 GC 事件
