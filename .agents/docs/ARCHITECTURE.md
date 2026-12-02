# 架构

## 业务架构

磐石（Bedrock）：项目开发基石平台，把「写代码 → 构建 → 部署 → 协作 → 智能化」串成闭环，面向开发团队。核心域：

- **CI/CD**：代码仓库、构建任务/执行、制品下载、Webhook/Cron；分发支持 rsync / sftp / scp / local / Deploy Agent
- **资源管理**：共享仓库、服务器、凭证、AI CLI 运行时、个人访问令牌（PAT）
- **项目管理**：产品项目、成员 ACL、需求、Markdown 接口文档树；与 CI/CD 松耦合，按需关联
- **AI**：智能体编排、异步 Agent Run、开放 Agent Skills 资产库
- **运维**：进程管理、开发环境（Go/Node/Java/Python 等）；写操作仅超级管理员
- **系统管理**：用户、多角色 RBAC、字典、操作日志；仪表盘卡片与菜单受 RBAC 约束

信息架构：控制台收敛为「门户首页 + 三大板块（项目管理 / CI/CD / 系统管理）」，跨板块的仪表盘、操作手册与全局 AI 对话归 `global`。RBAC 菜单分组带 `workspace`（`global` | `project` | `cicd` | `system`）标记所属板块，供前端按板块裁剪导航与授权树；权限 `full_code` 按板块前缀命名（`project_*` / `cicd_*` / `system_*`），跨板块的 `dashboard:*`、`handbook:*`、`harness_chat:*` 保留原前缀。

前端壳层：全站共用一层统一极简全局顶栏（左侧回门户 + 按权限裁剪的三大板块切换器，右侧全局 AI 模式、`Cmd+K` 命令搜索、站内通知、操作手册、主题切换与含个人设置/退出的用户菜单），顶栏之下由 `web/src/layouts/` 的布局分层各自成壳：`global-layout` 承载顶栏与全局 AI 模式，`project-layout` / `cicd-layout` / `system-layout` 分别承载项目管理（大厅 ↔ 单项目空间双态）、CI/CD（约 60px 极简窄图标栏）、系统管理（类系统设置分栏）的独立导航形态；门户首页 `/`、操作手册 `/handbook`、个人设置 `/profile` 只挂全局顶栏、无侧栏。板块切换、回门户与跳转个人设置均先退出全局 AI 模式；不保留跨全局多页签栏、面包屑与仪表盘 iframe 嵌入模式。菜单分组按 `workspace` 组装各板块内导航，无任何可见菜单的板块在切换器与门户入口卡片中整体隐藏。

跨板块跳转统一落三大板块新路由：`Cmd+K` 命令搜索结果按 `workspace` 标注所属板块并可直接跨块跳转；全局 AI 对话的工具结果、卡片与面板链接输出 `/project/*`、`/cicd/*`、`/system/*`；站内通知按 `build_run_id` / `agent_run_id` 走具名路由，`issue_id` 经 `GET /projects/issues/{issueID}` 解析所属项目与类型后直达缺陷或需求视图，跳转前均退出全局 AI 模式。

## 技术架构

架构形态与 PROJECT.md 一致：前后端代码不分离（同一仓库），但开发上遵循前后端分离——Vue SPA 经 Vite 代理联调，生产由 Go 二进制 embed 前端构建产物，对外只有 Server 一个进程。

- 单体 **Bedrock Server**（Go/Gin）：HTTP API（`/api/v1`）、WebSocket（`/ws`）、调度器、Cron、本机构建执行、本机 AI CLI，全部内嵌同一进程；前端静态资源 embed
- 独立 **Deploy Agent**（Go，独立二进制）：在远端目标机执行部署，与 Server 同版本发布，支持 Linux/Windows
- **浏览器插件**（`extension/`；Manifest V3，仅最新 Chrome）：任意页面弹窗向平台报缺陷——自动截当前页可见区域为附件、描述带来源网址，PAT（`br_`）鉴权调用 `/api/v1`；开发者模式加载已解压目录使用，不随 Server 二进制分发
- 数据：GORM + sqlite（默认，零外部依赖）/ postgres / mysql；版本化 migration + `schema_migrations`；启动时连通性失败拒绝启动
- 认证：JWT（access）+ 刷新 Cookie + PAT（Bearer）；RBAC 多角色权限判定
- 配置：Viper，`BEDROCK_` 前缀环境变量覆盖；`encryption.key`（64 hex，AES-GCM）敏感字段加密
- 日志：zap，请求带 `request_id`
- 前端分层：路由顶层挂 `global-layout`（顶栏 + 全局 AI 模式），三大板块各挂独立布局（`project-layout` 双态空间 / `cicd-layout` 约 60px 窄图标栏 / `system-layout` 类系统设置分栏），业务页面只负责自身内容；`cicd-layout` 的窄栏与 `system-layout` 的左侧分类目录均直接由 `auth.menus` 中对应 `workspace` 的细分组驱动，无独立配置。板块可见性与落地路径由 `web/src/lib/workspace.ts` 依 `auth.menus` 的 `workspace` 计算，其 `WORKSPACE_LABELS` / `WORKSPACE_OPTIONS` 同时供菜单分组维护页（所属板块列与下拉）与角色授权树的板块分层复用

### 技术栈

| 层 | 选型 | 备注 |
| --- | --- | --- |
| 语言 / runtime | Go 1.26+（Server/Agent）；TypeScript（前端） |  |
| 框架 | Gin；GORM；Vue 3.5+ / Pinia / Vue Router |  |
| UI | `@veltra/*`（desktop / ai / styles 等） | 工具库 `@cat-kit/*` |
| 数据 | sqlite / postgres / mysql | 版本化 migration，禁止仅 AutoMigrate |
| 构建 / 包管理 | Makefile；`go build`；bun + vite-plus（`vp`） | 生产 embed web 产物 |
| 测试 | `go test ./...`（含 `-tags=contract` 三驱动合同测试）；`vp check`；`make smoke` |  |
| 部署 | 单体二进制 + Deploy Agent；rsync / sftp / scp / local / agent 分发 | Server 生产 Linux amd64/arm64，开发 macOS |
| 认证 | JWT + PAT（Bearer）；bcrypt（密码）、AES-GCM（敏感字段） |  |
| 日志 | zap（请求 `request_id`） |  |
| 配置 | Viper（`BEDROCK_` 前缀） |  |

## 未决

- `.agents/api.md`（响应信封/分页/认证通用契约，被 `api/*.md` 引用）当前缺失，待另行修复
- 无其它
