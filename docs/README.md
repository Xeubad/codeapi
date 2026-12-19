# CodeAPI 文档索引

## 二开从这里开始

| 想知道什么 | 读哪份 | 用途 |
|---|---|---|
| 接下来做什么 | [开发入口 · F01～F14](./CODEAPI_DEVELOPMENT_CN.md) | 唯一任务状态表、依赖顺序、断点续做、验收命令与停手条件。首次从 F01 开始。 |
| 为什么这样做 | [需求基线](./CODEAPI_REQUIREMENTS_CN.md) | 19 项选择、余额双模式和模型组引用边界 |
| 如何实现 | [业务架构与接口](./CODEAPI_ARCHITECTURE_CN.md) | 六大体系、一次请求、数据约束、失败处理和结算算例；现有与拟增分开标记 |
| 怎样验证和交付 | [仓库规则](../AGENTS.md) · [本地开发指南](../DEV_GUIDE.md) · [维护手册](./FORK_MAINTENANCE_CN.md) | 环境、主题分支、判版、中文 PR、CI 和发布授权 |
| 以前做过什么 | [工作日志](./WORK_LOG_CN.md) · [上游借鉴记录](./UPSTREAM_DECISIONS_CN.md) | 历史证据，不作当前待办 |

建议交接指令：**读 `docs/CODEAPI_DEVELOPMENT_CN.md`，按状态表继续下一个可执行任务，先验证现状，完成后回填证据。** 这条指令只在明确要求开发时使用。F12 的隔离恢复条件未满足前，不开放跨站导入。

## 现行专题与接口参考

- **部署与运维**：[Docker 资源调优 F11](./RESOURCE_TUNING_DEVELOPMENT_CN.md) · [资源安全](./agent-resource-safety.md) · [渠道监控默认值](./channel-monitor-v2-safe-defaults.md)。
- **网关与接入**：[组合分组](./COMPOSITE_GROUPS.md) · [插件开发](./PLUGIN_DEVELOPMENT.md) · [管理员 API Key](./admin-api-keys.md) · [MCP](./mcp.md) · [JSON 批处理](./moego-json-batching.md)。
- **模型与媒体**：[GPT-5.5 退役迁移](./OPENAI_GPT55_RETIREMENT.md) · [Codex 图像](./OPENAI_IMAGES_CODEX.md) · [异步图像任务](./ASYNC_IMAGE_TASKS.md) · [批量图像 MVP](./BATCH_IMAGE_MVP.md) · [Seedance API](./seedance-api.md)。
- **支付与合规**：[支付集成 API](./ADMIN_PAYMENT_INTEGRATION_API.md) · [支付指南（中文）](./PAYMENT_CN.md) · [支付指南（英文）](./PAYMENT.md) · [合规说明（中文）](./legal/admin-compliance.zh.md) · [合规说明（英文）](./legal/admin-compliance.en.md)。

## 历史资料（非执行指令）

- [首页设计](./archive/GATEWAY_HOME_DESIGN_RESEARCH_CN.md) · [上游聚合 MVP](./archive/UPSTREAM_HUB_DESIGN_CN.md) · [UI 选型](./archive/UI_REFACTOR_RESEARCH_CN.md) · [意图路由旧稿](./PENDING_INTENT_ROUTING_CN.md)。根目录原摘要保留作兼容入口。F10 的时序和 F13 的范围以现行架构和任务表为准。
- [2026-12-10 合并对齐](./archive/合并后自研功能对齐-20261210.md) · [合并前借鉴候选](./archive/上游借鉴清单-20261210.md) · [历史决策摘要](./archive/UPSTREAM_DECISIONS_HISTORY_CN.md)。旧稿中的分支、推送和版本规则不可直接沿用。
- [2026-11-12 请求内存变更](./changes/2026-11-12-request-memory.md)。

## 生产数据与本地资料

仓库根目录的 `backup/` 是截至 2026-11 的真实生产环境数据，严禁删除、移动、改写或用于文档归档。文档整理和 Git 操作不得将其纳入暂存或提交。仅本地保留的 `docs/BACKUP_IMPORT_DESIGN_CN.md` 不作为新环境的必读依赖；[架构 §7](./CODEAPI_ARCHITECTURE_CN.md)保留其八项阻塞条件。
