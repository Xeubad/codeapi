# 上游逐提交评估模式历史摘要

> 本文仅供追溯，不构成当前流程。现行规则见 [FORK_MAINTENANCE_CN.md](../FORK_MAINTENANCE_CN.md) 与 [UPSTREAM_DECISIONS_CN.md](../UPSTREAM_DECISIONS_CN.md)。

2026-10-29 曾按逐提交模式盘点 `v0.2.17..upstream/main`：覆盖 v0.2.18、v0.2.19，共 121 个提交；记录的上游头为 `a3298b46ebe239fb0720b068a1eb3383955bdac2`，当时 `origin/main` 基线为 `55351a7e2`。历史干跑记录 43 个冲突文件、32 个双方都修改过的文件。

2026-10-31 fork 改为完全解耦、按需借鉴。上述 121 个提交不再构成待办；不再维护逐提交拒绝/延后清单或“评估到哪个 tag”的进度。只记录实际落地的借鉴来源。

历史模式曾使用安全、协议/Provider、新功能、其他四条决策车道，以及逐 release 模板和 `UP-YYYY-NNNN` 台账号。这些规则已废止，不应复制用于新工作。
