# 依赖关系
(无)

# 任务名称
初始化 Go 项目结构和数据模型

# 任务目标
创建 gc-analyzer Go 项目的基础骨架，包括目录结构、依赖管理、配置系统和 MongoDB 数据模型定义。数据模型需与 Jifa 现有 GCEvent/GCModel 对齐，确保诊断结果可互通。

# 关键结果
1. 完成项目目录结构创建（cmd/, internal/, pkg/, frontend/）
2. 完成 go.mod 初始化，添加 gin、mongo-driver、fsnotify 等依赖
3. 完成 MongoDB 数据模型定义（File, GCEvent, GCModel, GCDiagnosis）
4. 完成配置系统实现（环境变量 + 配置文件）
5. 数据模型字段与 Jifa GCEvent/GCModel 对齐验证通过

# 测试方法
1. 运行 `go mod tidy` 确认依赖解析正常
2. 运行 `go build ./...` 确认编译通过
3. 运行单元测试验证数据模型 JSON 序列化/反序列化
4. 验证 MongoDB 连接和数据模型 CRUD 操作
5. 对比 Jifa GCEvent 字段，确认无遗漏关键字段
