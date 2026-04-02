# 依赖关系
task1, task2

# 任务名称
实现统计计算和诊断引擎

# 任务目标
实现 GC 统计指标计算和问题诊断功能，诊断类型与 Jifa AbnormalType 对齐。包括吞吐量计算、暂停分布、内存趋势、以及各类异常检测规则。

# 测试数据
使用 `docs/data/` 目录下的生产环境日志验证诊断结果：
- `p1_gc.log`: 3,726 事件，验证 Young/Remark/Cleanup 诊断
- `p1_gc.log.3`: 14,403 事件，包含 Mixed GC，验证完整场景

# 关键结果
1. 完成统计计算器实现（吞吐量、暂停分布 P50/P90/P99、内存均值/峰值）
2. 完成诊断规则实现，对齐 Jifa AbnormalType：
   - `LONG_YOUNG_GC_PAUSE` - Young GC 暂停过长
   - `LONG_G1_REMARK` - G1 Remark 阶段过长
   - `FREQUENT_YOUNG_GC` - Young GC 频率过高
   - `HEAP_MEMORY_FULL_GC` - 堆内存触发的 Full GC
   - `METASPACE_FULL_GC` - Metaspace 触发的 Full GC
   - `SYSTEM_GC` - System.gc() 调用
3. 实现健康分数计算逻辑
4. 实现诊断建议生成（suggestion 类型）
5. 支持增量更新统计和诊断结果

# 测试方法
1. 使用 `docs/data/p1_gc.log.3` 验证 Mixed GC 识别和统计
2. 使用 Jifa TestGlobalDiagnoser 测试用例验证诊断结果一致性
3. 验证统计指标计算准确性（与手动计算对比）
4. 测试健康分数边界情况（全正常=100，严重问题<50）
5. 验证增量更新后统计结果的正确性
6. 对比 Jifa 诊断输出，确认类型名称和建议内容一致
