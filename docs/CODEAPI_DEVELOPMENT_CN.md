# CodeAPI 开发入口 · F01～F14

2026-12-20｜静态核对基线 `df5568ba0`。本页管理任务和验收，不声称新功能已经交付。先读[需求基线](./CODEAPI_REQUIREMENTS_CN.md)、[架构契约](./CODEAPI_ARCHITECTURE_CN.md)和[仓库规则](../AGENTS.md)。历史研究稿不能覆盖这三份文件。

**首个开发动作：F01。** 在隔离环境用两个本地模拟站跑一次「建厂家 → 录条目 → 探测预览 → 勾选保存 → 重读」，先记录差异，再补缺口。不要从重写网关或更换 UI 库开始。

## 1. 状态表与执行顺序

编号保持原义。按表从上往下取满足依赖的一行；先建采购台账和报价，再接入可能产生多次尝试的转发。依赖列是必须已验收的任务，`—` 表示可独立开展。每行的「待核验」表示已有代码线索，不表示全部缺失。最后一列只填真实证据或阻塞原因。

| 任务 | 批次 | 交付 | 依赖 | 状态 | 证据或阻塞 |
|---|---|---|---|---|---|
| F01 | P0 | 厂家与条目适配 | — | 待核验 | — |
| F02 | P0 | 协议模型组 | F01 | 待核验 | — |
| F03 | P0 | 同模型跨厂家聚合 | F02 | 待核验 | — |
| F04 | P0 | 厂家共享并发、冷却 | F03 | 待核验 | — |
| F06 | P0 | 独立采购账本、双模式 | F01 | 待核验 | — |
| F07 | P0 | 采购定价与成本快照 | F06 | 待核验 | — |
| F05 | P0 | 统一调度、安全回退 | F04、F07 | 待核验 | — |
| F08 | P1 | 余额实查、比价与告警 | F07 | 待核验 | — |
| F09 | P1 | 探活与调度解释 | F05、F08 | 待核验 | — |
| F10 | P1 | 独立意图路由 | F09 | 待核验 | — |
| F11 | P1 | Docker 资源优化 | — | 待核验 | — |
| F12 | P1 | 跨站迁移与恢复 | F06、F07 | 阻塞 | 仅限隔离设计和合成演练；架构 §7 的恢复门槛未验证 |
| F13 | P2 | 设计系统与分批迁移 | F03 | 待核验 | — |
| F14 | P2 | 品牌、合规与独立版本 | F13 | 待核验 | 判版规则已有 PR #13；不是发行授权 |

## 2. 如何自动续做

1. **先判断授权**。只读、文档、开发、提交、合并、发布和生产操作不是同一件事。收到「按本文继续开发」才进入代码环节。若本轮只授权单项，完成该项即停。不得把本文或上一次 PR 的指令视为永久发布授权。
2. **恢复现场**。从仓库根运行 `git status -sb`、`git log -5 --oneline`，核对当前分支、[工作日志](./WORK_LOG_CN.md)、本表及已有 PR。开发前按 AGENTS 刷新 origin；新任务从对齐的 `main` 切主题分支。已有未提交设计文档不得丢弃；如切换会覆盖改动，先停。不得读写或暂存 `backup/`，不用生产连接、真实密钥或收费接口。
3. **取一项**。优先恢复有证据的「进行中」或「待验收」；否则按表取第一项可做任务。已验收项若基线漂移，复跑受影响用例再依赖。不得把跳过、缺环境、零匹配测试当通过。独立任务可绕过阻塞继续；若全部剩余项被阻塞，集中列出最小所需决定。
4. **一次做完一条用户路径**。先重现现状，复用已有端点和测试；补失败用例，再改必要的迁移、服务、页面和双语文案，再跑同一用例与回归。若原功能已满足，提交验证证据即可，不重复建表或另造页面。每次只处理一个主题，不擅自引入新框架。
5. **回填后再推进**。状态仅用「待核验 → 进行中 → 待验收 → 已验收」或「阻塞」。本表最后一列写工作日志日期、测试名或 PR；工作日志记 `Fxx｜基线与分支｜已做与未做｜命令/环境/结果｜变更文件｜下一步或解除条件`。失败保留现场并回到进行中；需要外部授权、不可逆数据转换、合规语义改变或接口事实缺失时停止相关动作，写阻塞。没有实测不得标已验收。
6. **交付**。在授权范围内按仓库规则拆提交、提中文 PR，标注版本影响；合并后按合并 SHA 验证主线。没有发行许可，不改发版号、不打标签。连续开发授权内，完成一项后回到第 2 步，无需重复询问已定决策。

## 3. 每项执行卡

下列路径相对仓库根。`S` = `backend/internal/service/`，`R` = `backend/internal/repository/`，`V` = `frontend/src/views/admin/`。验证代号对应 §4。入口是查找位置，新增契约见架构；不要把计划名当成已有接口。

### F01 · 录入两家上游（01、02）

- 入口：`S/upstream_hub.go`、`S/upstream_models.go`、`R/upstream_vendor_repo.go`、`frontend/src/api/admin/upstreamHub.ts`、`V/UpstreamHubView.vue`。保留原账号导入，补平台类型、能力展示、地址选择及探测来源。为 Sub2API 和 New API 分别记录经过验证的版本、字段、单位和不支持项。
- 验收 U/W：模拟两种站点及一个不支持模型列表的站点。预览前后数据库相同；只保存勾选结果；接口缺失可手填，失败不清空旧模型；切换地址只影响后续请求。普通客户不可见采购配置。

### F02 · 以协议组织模型（03、09）

- 入口：`V/AggregationView.vue`、`V/GroupsView.vue`、`S/upstream_hub.go`、`R/upstream_vendor_repo.go`。先做直连成员编辑和客户组授权绑定，保存时校验端点能力及组内公开名唯一性。F03 再启用聚合组引用。
- 验收 U/I/W：同一条目挂两个组，仅停用一组，重存后状态不反弹。未授权或手动停用的模型不展示且不可调用；临时故障在控制台标不可用。旧账号分组不变。

### F03 · 跨厂家只暴露一个模型（06、09）

- 入口：`backend/ent/schema/composite_model_route.go`、`S/composite_route_resolver.go`、`S/composite_platform.go`、`V/AggregationView.vue`。管理员确认 A、B 的异名模型等价，建立有序成员，按架构 §2 限制引用。解析、预览、调度使用同一候选约束。
- 验收 U/I/W：A、B、C 走同一协议，仅选 A/B。公开名只返回一次，A 不可用可落 B；两者不可用也绝不落到 C。拒绝循环、类型错误和删除被引用组。检查普通 HTTP、流式及支持的 WS 入口。

### F04 · 两组同时抢同一家额度（04、05）

- 入口：`S/concurrency_service.go`、`R/concurrency_cache.go`、`S/gateway_scheduling.go`、`S/openai_gateway_scheduling.go`、`V/UpstreamHubView.vue`。支持独立设置总上限和条目上限，取消新共享模式中「各条目上限相加不得超过厂家」的静态分配限制。
- 验收 U/I/W：厂家上限 3，两条目各 2，跨组并发实测峰值分别 ≤3、≤2；空闲时允许跑满 3。覆盖部分获取失败、流取消、重复释放、进程退出租约回收、单条与全厂 429。不得重复占用原账号槽。

### F06 · 记录独立采购流水（10、11、补充①C）

- 入口：`R/upstream_vendor_repo.go` 的 `SumAccountConsumption`、`S/upstream_hub.go`、`V/UpstreamHubView.vue`。新增钱包和流水；先支持期初、充值、赠送、校正及按尝试记消费的内部接口；提供历史余额迁移预览。旧值不明时不自动结转。
- 验收 U/I/W：共享钱包充 100，两条目消费 3 和 7，剩 90；相同事件重送仍为 90。独立模式各充 50，剩 47 和 43。清理合成用量日志后不变；并发校正不丢账；导入中断重跑不重复记期初。

### F07 · 计算每次实际采购成本（10）

- 入口：`S/pricing_modelsdev.go`、`S/upstream_billing_probe.go`、`S/gateway_usage_billing.go`、`S/openai_gateway_usage.go`、`R/usage_billing_repo.go`。补厂家报价、条目覆盖和调用时快照。先在单路请求验证，再由 F05 接多次尝试。
- 验收 U/I/W：对照架构 §5 算例验证费率只乘一次。检查缓存、阶梯、图片、未知价格和时区边界。价格变化后旧流水不变；相同请求输入下新旧客户计费一致。

### F05 · 完成一次可解释的安全回退（06、07）

- 入口：`S/composite_route_resolver.go:131`、`S/composite_platform.go:361`、两条 scheduling 路径、`V/AggregationView.vue`。接入四策略、候选限制、调度原因和每次尝试的采购记录。没有 F08/F09 信号时使用缺省规则，不依赖探测成功。
- 验收 U/I/W：冻结时钟与候选样本，逐策略断言排序。连接未建立可换 B；已输出、工具可能执行、扣费未知不得重放。复跑同一结算事件只扣一次。通过 §5 的 P0 联调后方可推进智能路由。

### F08 · 实查余额与业务比价（10、11）

- 入口：`S/upstream_billing_probe.go`、`S/pricing_modelsdev.go`、`V/UpstreamHubView.vue`。区分倍率探测与余额读取，展示账面/实查/差异、来源和时间、同口径模型成本及毛利。
- 验收 U/I/W：模拟正常、超时、不支持、余额为零和过期结果。失败显示未知或带时间的旧值；不得自动调账、禁用、把不同币种相加或重复累计共享余额。

### F09 · 探活和调度记录（05、07、08）

- 入口：`backend/internal/server/routes/admin.go`、`S/upstream_models.go`、`V/AggregationView.vue`。复用已有监控配置和请求指标，补采样窗口、探测开关、次数和费用上限、调度详情。
- 验收 U/I/W：默认付费探测次数为 0。伪时钟推进至样本过期，排序回到缺省值；冷却到期可恢复。按请求编号能看到排除原因、最终来源与尝试次数，不显示原文或凭据。

### F10 · 让意图规则复用组（12、13、补充②B）

- 入口：`S/composite_route_resolver.go`、`backend/internal/server/routes/admin.go`、`frontend/src/router/index.ts`。独立规则页与测试面板，接入两种模拟分类器。分类器和目标可引用已有组，不修改组内成员。旧稿只作对照。
- 验收 U/I/W：同一组样例对比命中、耗时、费用；覆盖关闭、仅统计、当前请求、后续请求、手动指定、超时、未知标签、循环引用和越权目标。分类器不能调用自身；原请求不能因分类失败被拒绝。

### F11 · 资源建议、确认与回滚（14）

- 入口：`backend/internal/handler/admin/ops_resource_tuning_handler.go`、`backend/internal/config/managed_pool.go`、`V/ops/components/OpsDashboardHeader.vue`、[调优手册](./RESOURCE_TUNING_DEVELOPMENT_CN.md)。分开呈现应用连接池与容器配额，后者输出部署建议，不通过 Web 操作 Docker。
- 验收 U/I/W：样本或容量不足不出可应用数值；预览不写入；保存后显示待重启，重启核对失败不能显示成功。隔离环境验证回滚。1C1G 测试未给定负载和指标门槛前不得宣称容量达标。

### F12 · 自有实例迁移（15，阻塞）

- 入口：`S/backup_import_archive.go`、`S/backup_service.go`、`V/BackupView.vue`。仅先做合成数据的只读清单、兼容性报告和恢复演练方案；严禁使用根目录备份。
- 验收 U/I/W：先在隔离环境验证损坏包、版本和校验和不符、外部对象缺失、重启中断、回滚。全部门槛见架构 §7。未通过前不接生产导入入口，已有本站备份恢复必须回归。

### F13 · 逐页统一组件（16）

- 入口：`frontend/src/components/common/`、`V/UpstreamHubView.vue`、`V/AggregationView.vue`。先建立样式令牌、统一表单校验和基础组件封装。在两页验证后按页面清单迁移，未迁移页保留原实现。不预设必须更换组件库。
- 验收 W：抽测 390/1440 宽、浅深主题、键盘焦点、弹窗退出、重试、空态、长模型名、中英文切换。记录迁移页和未迁移页；仅两页通过不等于全站完成。

### F14 · 品牌、合规与版本（01、02、03、17、18、19）

- 入口：`frontend/src/components/admin/AdminComplianceDialog.vue`、`backend/internal/server/middleware/admin_compliance.go`、`frontend/src/components/common/VersionBadge.vue`、[维护手册](./FORK_MAINTENANCE_CN.md)。核对页面、邮件、功能开关和自有更新源。合规流程改动前确认适用范围、确认人、版本与留痕，未确认沿用原门禁。
- 验收 U/W：关闭非核心入口后保留底层数据，检查角色权限及合规状态；界面统一 CodeAPI，不改版权与 Go 模块路径。执行 `python3 -B -m unittest discover -s .github/release-tools -p 'test_next_version.py'`；只验证判版，不发版。

## 4. 验证命令

在隔离开发环境从仓库根执行。先检查 Go、Node、pnpm 与仓库版本要求；I 需要独立 PostgreSQL、Redis 及测试所需容器能力。若没有隔离条件，记录阻塞，不连接现网。按执行卡运行对应组，新增测试需在输出中点名并记录通过数；只通过编译、无匹配或全部跳过都不算验收。

```bash
# U：后端；第一行是 F01/F03/F12 的既有回归入口，并非所有验收用例
(cd backend && go test -tags=unit ./internal/service -run 'Test(CreateVendorValidation|CreateEntry|ImportAccountToVendor|CompositeRouteResolver|InspectBackupImportArchive)' -count=1 -v)
(cd backend && go test -tags=unit ./... -count=1 && go build ./...)
# I：集成；竞争、超时和幂等用例再单独加 -race 重跑
(cd backend && go test -tags=integration ./... -count=1)
# W：前端；新页面必须补对应组件测试，并以真实浏览器核对交互
pnpm --dir frontend run test:run
pnpm --dir frontend run lint:check
pnpm --dir frontend run build
# 交付前：涉及网关、计费、调度或鉴权时再跑完整回归
make test
git diff --check
```

所有适用命令退出码应为 0。涉及数据库时另做空库初始化、旧库升级、二次启动不重复迁移；写入路径覆盖失败回滚。检查接口响应与落库值，不能只看页面提示。

## 5. 跨任务验收

- **P0**：本地 A/B 两家映射到同一公开模型，C 有同名模型但未选中。客户只授权一个组。第一笔走 A；第二笔模拟 A 明确未发送，转 B；第三笔模拟 B 已输出后断流。核对上游实际收到的次数、客户结算次数、钱包余额、并发回收和选择原因；C 永远收到 0 次。预置相同请求走未改造的原生路径作客户计费对照。
- **P1**：分别断开余额服务和分类器，普通调用仍能用；关闭付费探测时无额外探测消费。资源优化与备份恢复分别交演练证据，迁移阻塞不得用其他项成功抵消。
- **P2**：新旧页面共存时分组权限、调用与计费回归不变；核对品牌、合规和版本规则。只在验收证据齐全后将对应行改为已验收。
