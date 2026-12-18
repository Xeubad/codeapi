# 文档索引

这里只列当前有效的操作文档、接口说明和仍在推进的设计。已落地功能的详细研究稿放在 [archive/](./archive/) 供追溯；开发过程与历史决策见 [WORK_LOG_CN.md](./WORK_LOG_CN.md)。

## 当前维护与操作

- [Fork 维护流程](./FORK_MAINTENANCE_CN.md)：分支、上游借鉴、提交与发布约定。
- [插件开发](./PLUGIN_DEVELOPMENT.md)：Provider 与独立传输扩展边界。
- [GPT-5.5 退役迁移说明](./OPENAI_GPT55_RETIREMENT.md)：Codex ChatGPT 登录账号的模型可用性变化。
- [Channel Monitor 安全默认值](./channel-monitor-v2-safe-defaults.md)：监控功能的安全默认决策。

## 接口与功能说明

- [支付集成 API](./ADMIN_PAYMENT_INTEGRATION_API.md)、[支付指南（中文）](./PAYMENT_CN.md)、[Payment Guide](./PAYMENT.md)
- [异步图像任务](./ASYNC_IMAGE_TASKS.md)、[批量图像 MVP](./BATCH_IMAGE_MVP.md)
- [组合分组](./COMPOSITE_GROUPS.md)、[Seedance 原生 API](./seedance-api.md)
- [合规说明（中文）](./legal/admin-compliance.zh.md)、[Compliance (English)](./legal/admin-compliance.en.md)

## 仍在推进的设计

- [资源调优开发手册](./RESOURCE_TUNING_DEVELOPMENT_CN.md)：手动连接池配置已落地；自动建议与低资源实测未完成。
- [意图路由待定设计](./PENDING_INTENT_ROUTING_CN.md)：暂缓实现，仍需完成架构与计费边界论证。

## 历史研究稿

- [首页设计研究归档](./archive/GATEWAY_HOME_DESIGN_RESEARCH_CN.md)：首页方案已于 2026-10-26 收口，当前首页实现以代码为准。
- [上游聚合实现研究归档](./archive/UPSTREAM_HUB_DESIGN_CN.md)：MVP 已落地；文档中的缺口清单是历史快照，不能视为当前状态。
- [UI 重构调研归档](./archive/UI_REFACTOR_RESEARCH_CN.md)：选型与阶段建议是 2026-10-28 至 31 的研究记录，不代表已批准或正在执行的计划。
- [上游借鉴来源记录](./UPSTREAM_DECISIONS_CN.md)：只保留实际借鉴来源；旧逐提交台账见[历史摘要](./archive/UPSTREAM_DECISIONS_HISTORY_CN.md)。
- [2026-12-10 全量合并后自研功能对齐](./合并后自研功能对齐-20261210.md)：PR #10 全量合并上游时的冲突处理与自研功能对比快照；其中的待确认项以后续提交为准。
- [2026-12-10 上游借鉴候选清单](./上游借鉴清单-20261210.md)：合并前按「按需借鉴」整理的候选清单，后续改为全量合并（PR #10），仅作历史快照。

## 生产数据

仓库根目录的 `backup/` 是截至 2026-11 的真实生产环境数据，严禁删除、移动、改写或用于文档归档。文档整理和 Git 操作不得将其纳入暂存或提交。
