# 依赖关系
task5

# 任务名称
实现前端基础框架和布局

# 任务目标
创建 Vue 3 前端项目，配置 Vite、Element Plus、ECharts、Axios 等依赖，实现基础布局（侧边栏文件列表 + 主内容区），以及 WebSocket 连接管理。

# 关键结果
1. 完成 Vue 3 + Vite 项目初始化
2. 完成基础布局组件（AppHeader, AppSidebar, Dashboard）
3. 完成 API 封装层（axios 实例、错误处理）
4. 完成 WebSocket 连接管理（连接、重连、心跳、断线处理）
5. 完成 Pinia store 定义（files, events, statistics）

# 测试方法
1. 运行 `npm run build` 验证构建成功
2. 验证页面布局响应式适配
3. 模拟 WebSocket 断线，验证重连机制
4. 验证 API 错误处理和用户提示
5. 测试 store 状态管理正确性
