# 上游借鉴来源记录

> 当前有效记录仅包括实际借鉴条目。下方逐提交台账与旧模板为历史模式存档，不再作为流程依据；流程以 [FORK_MAINTENANCE_CN.md](./FORK_MAINTENANCE_CN.md) 为准。
> 旧模式摘要见 [archive/UPSTREAM_DECISIONS_HISTORY_CN.md](./archive/UPSTREAM_DECISIONS_HISTORY_CN.md)。

> **2026-10-31 角色变更**：本文件从「逐提交决策台账」改为「**借鉴来源记录**」。
> 本 fork 已完全脱离上游节奏（见 `AGENTS.md` 与 [FORK_MAINTENANCE_CN.md](./FORK_MAINTENANCE_CN.md)），
> 不再要求评估每一个上游提交，也不再记录拒绝项与「已评估到哪个 tag」。
> 这里只记**实际拿进来的东西**：来源、落地方式、改动文件、与上游的差异。
> 下方 2026-10-29 的逐提交条目与模板保留作历史审计，不再按它执行。

上游镜像由 `upstream/main` 远端引用承担，只是只读参考，不是基线也不是待办来源。`main` 不与它保持祖先关系，且永不 `git merge upstream/main`。

## 2026-11-08：安全、兼容与请求路径优化

- 来源 `b6c0ca425`：按本 fork 依赖树升级 Brotli 和 klauspost/compress（`88786223e`），修复安全扫描指出的可达解压漏洞。
- 来源 `a0b058a9e`：Bedrock EventStream 在分配前校验帧及头长度（`de93d645e`）。
- 来源 `76221c9cb`、`9bb073d0d`、`1c83bb825`：按本 fork 认证快照结构改写 RPM 查询及隐私门（`cf2b4f8f9`）；额外验证 RPM 覆盖不跨分组使用。
- 来源 `f654c23eb`、`4ca1a2097`、`00660a227`：分别引入 Claude/Codex 解析预检和 Gemini 流式增量处理（`3be03bfab`、`f95f330ac`、`3dc5b7332`）。
- 来源 `e47abd8f9`：改善大批量用量 CSV 导出和限流重试（`7258afd08`）。
- 来源 `3425ba366`：增加网关请求体空闲读取超时和错误分类（`377c70139`）；参考 `d446c4a6b` 为 Antigravity 非流式响应接入现有大小限制（`ad9c82b`）。这只是资源边界的一部分，Gemini SSE 行限制、`457602c8f` 的资源预算及图片任务适配尚未整合。

## 借鉴条目模板（新）

每次借鉴落地后新增一节，新条目插在最上面。

```markdown
### <功能名>（借鉴自上游 v0.2.XX）

- 借鉴日期：YYYY-MM-DD
- 上游来源：<short-sha> <subject>（可多个；若为重写实现，写「参考自」而非提交清单）
- 落地方式：cherry-pick -x ／ 按本 fork 设计重写 ／ 部分搬运
- 改动文件：…
- 与上游的差异：…（哪些地方故意不同，为什么）
- 验证：…（跑了什么，结果）
- 回滚点：<短 SHA> 或 revert 说明
```

## 安全类内容的处理方式

每次借鉴仍需单独评估安全影响，由用户决定是否采纳。本 fork 自身不得删除、绕过或弱化平台已有的校验与审计逻辑。
