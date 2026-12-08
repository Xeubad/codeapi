# 上游聚合状态

> 本文是已交付功能的状态摘要；完整设计与实施记录已归档至 [archive/UPSTREAM_HUB_DESIGN_CN.md](./archive/UPSTREAM_HUB_DESIGN_CN.md)。

上游聚合 MVP 已落地，包含厂家与条目管理、模型探测与登记、分组挂载、聚合调度、归一模型路由及余额估算台账。具体可用能力以当前代码、测试和管理员界面为准。归档稿中的已知缺口及实施计划均是 2026-10-28 至 31 的历史快照，不代表当前未完成事项。

意图路由仍未实现，继续由 [PENDING_INTENT_ROUTING_CN.md](./PENDING_INTENT_ROUTING_CN.md) 单独跟踪。涉及第三方协议兼容、预算、安全和计费的行为，不能仅凭旧 mock 验证记录推定为已验证。
