# 依赖关系
task5, task6, task7, task8, task9

# 任务名称
实现 Docker 部署和前端嵌入

# 任务目标
完成 Dockerfile 多阶段构建，将前端构建产物嵌入 Go 二进制，实现单一容器部署。配置 docker-compose 用于本地开发和测试。

# 关键结果
1. 完成 Dockerfile（frontend build + Go build + alpine runtime）
2. 完成前端静态文件嵌入 Go binary（使用 embed 包）
3. 完成 docker-compose.yml 配置
4. 完成环境变量配置文档
5. 完成部署 README 文档

# 测试方法
1. 运行 `docker build` 验证镜像构建成功
2. 运行 `docker-compose up` 验证服务启动
3. 验证前端页面可访问
4. 验证日志卷挂载正确（可读取宿主机日志）
5. 验证 MongoDB 连接正常
6. 测试容器重启后数据持久化
