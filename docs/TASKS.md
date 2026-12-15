---
status: active
last-verified: 2026-12-16
verified-by: 2026-12-16 台账瘦身（docs-governance，只改文档）：六条已收口 ✅（`STRATEGY-V2-P1D-EVIDENCE-REGISTRATION` / `STRATEGY-V2-P1D-FROZEN-V1-IDENTITY` / `STRATEGY-V2-W3-V25-P1-BASELINE-IDENTITY` / `STRATEGY-V2-W3-V25-P6-SHADOW-GATE` / `STRAT-V3-M3C-LIFECYCLE` / `STRAT-V3-M4-MODEL-LIFECYCLE`）连同所在 `####`/`##` 分节标题逐字移入**新建的** [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)（该文件此前不存在，头部与索引表结构照抄 `-2026-11`），每条标题上方补 `<a id="<ID>">` 锚；「不立项」段改为「常设口径（非待办）」留在活卷；活跃层只剩 `STRATEGY-V2-W5-V43-STAGE-GATE` ⏸ 一条；分区由「一 / 二 / 三 / 四」收为「一 / 二」（跨仓指针表原 §四上移，全仓无引用旧编号）。另修 `AGENTS.md` §4 kit pin（`v0.9.0` → 实测 `v0.9.1`）。此前：2026-12-16 `TASKS-SUSPEND-MERGE` 台账处置（只改文档）：`STRATEGY-V2-W5-V43-STAGE-GATE` 标「策略腿已并入 core 母单（2026-12-16）」，原文 / 重开条件 / 交付记录保留。此前：2026-12-15 P1D 两单收口——`STRATEGY-V2-P1D-EVIDENCE-REGISTRATION` ✅（内部证据端点 `POST /internal/strategies/{id}/evidence` + `promote` 读冻结节三态；无活跃冻结节 = `not_evaluated`，V1 builtin/wasm 不锁死；V2 门禁仍未接线）、`STRATEGY-V2-P1D-FROZEN-V1-IDENTITY` ✅ 关闭（`frozen_champions` 唯一载体，不新增 `frozen_v1` / `/api/assets/v1`）。此前：2026-12-08 V3 M4 T2 施工并收口（`STRAT-V3-M4-MODEL-LIFECYCLE`：四张模型账 + 复用八态做再训练 / 回退 / 退役，contracts pin 升 `v0.32.0`）。此前：2026-12-08 V3 M3c T12 收口（`STRAT-V3-M3C-LIFECYCLE`，contracts pin 升 `v0.31.0`）；2026-12-01 v2.0 W3 策略侧两单施工并收口（`STRATEGY-V2-W3-V25-P1-BASELINE-IDENTITY` `b868bb6`、`STRATEGY-V2-W3-V25-P6-SHADOW-GATE` `175b1cf`；证据 `reports/v2/COVERAGE.d/w3-v25-baseline-shadow-gate.md`；`STRATEGY-V2-W5-V43-STAGE-GATE` 挂起，三条重开条件均不成立）；此前：2026-12-01 v2.0 W3 策略侧立单；2026-11-30 `STRATEGY-V2-P1D-*` 两单重开条件复核（均不成立：`EVIDENCE-REGISTRATION` 的 ①③ 未满足、② 已满足；`FROZEN-V1-IDENTITY` 前置未落地）；此前：2026-11-30 v2.0 门禁立单（P1d 拆两条：`STRATEGY-V2-P1D-EVIDENCE-REGISTRATION` 与 `STRATEGY-V2-P1D-FROZEN-V1-IDENTITY`，均 ⏸ 等 P1b/P1c；身份先立、core 冻结节后对拍，避免跨仓循环）；同批订正 `docs/api-schema.md` 的 W5/W6/W7 三行陈旧表述（`active_version_hash` 列、`strategy_artifacts` 表与状态机、`/versions` 读面均已存在）；此前：2026-11-13 `STRATEGY-CI-GATES` 施工收口（CI 起 `postgres:16` + 迁移步 + 覆盖率门 72，实测 total 77.6%；见 `completed-2026-11-13`）；此前：2026-11-13 五角审查档 4 立单（只立单不施工）——新立 `STRATEGY-CI-GATES`；此前：2026-11-12 `X-LOW-CLEANUP` strategy 腿——`Dockerfile` 产物名由退役的 `strategy-service` 改为 `assetservice`，镜像实建 + 入口实跑通过；2026-11-12 跨仓伞三腿——`X-DEP-BUMP-CONSUMERS`（kit `v0.2.0 → v0.5.0`、`go` 1.26.11、pgx 随 MVS 到 `v5.11.0`，CI 增 `govulncheck` 门，降版破坏验证复红、还原复绿；同日补 Dockerfile 工具链到 `golang:1.26.11-alpine`）、`X-AGENTS-DEPENDENCY-TABLE`（`AGENTS.md` §1/§4 按实际 `go.mod` 订正 contracts v0.10.0 / kit v0.5.0 / pgx v5.11.0）、`X-CI-RACE-STATICCHECK`（CI 补 `-race` 与 `staticcheck`；存量 1 条 `fixture.register` 测试死字段清理；`-race` 用 Docker golang:1.26 全量跑通 EXIT=0）；2026-11-12 第二轮补鉴权第 3 态（无 secret + 显式 `AUTH_INSECURE_EXPOSURE=loopback-published` ⇒ 任何绑定放开写面，启动 WARN 点名写面无鉴权 + 实际绑定地址；回环未声明仍 503，非回环未声明拒启），ADR-0005 / api-schema / runbook / README / AGENTS 已同步，三态实测矩阵与破坏验证通过；`STRAT-COMPOSE-AUTH-INJECT` 必要性改为条件性（仅统一栈注入 `JWT_SECRET` 时才需要 token）。2026-11-12 收口 `STRAT-WRITE-AUTH-ROLLOUT` 跨仓两步走——agent 侧带 token 能力先发布（`tellurion-agent@a59631e`），随后本仓把 5 条资产写端点并入 `servedPolicy`（`policy.go:20-29`，路由改 `requireAuth`），四判据 + 破坏验证通过；读端点仍公开（`TestReadRoutesRemainPublic` 钉住）；正文与施工记录已移入归档「续档（2026-11-12 收口）」。同时按实测立 `STRAT-COMPOSE-AUTH-INJECT`（⏸ 等 core compose 批次）：统一栈 ai-service 段缺 `STRATEGY_ASSET_URL` / `STRATEGY_ASSET_TOKEN`，strategy 段 `JWT_SECRET` 已就位（`tellurion/docker-compose.yml:474`）——原单「strategy 段补 JWT_SECRET」按实测订正。2026-11-12 裁决 A 第一步——订正「10 条公开端点」措辞为 **5 读 + 5 写**（ADR-0005 / api-schema / README / AGENTS / ARCHITECTURE / doc.go / policy.go 注释），并立跨仓单 `STRAT-WRITE-AUTH-ROLLOUT`。2026-11-12 收口 W7 三单（`STRAT-GRACEFUL-SHUTDOWN` 优雅停机 + 有界 drain；`STRAT-AUTH-ADR` 新增 ADR-0005 并订正「10 条读端点」措辞为 5 读 5 写；`STRAT-READYZ-PROBE` 探针改 HTTP `/readyz`）——正文与施工记录已移入归档「续档（2026-11-12 收口）」。2026-11-11 全面审查 W7 台账立单（A5 授权）——新立 3 条六字段单（`STRAT-GRACEFUL-SHUTDOWN` / `STRAT-AUTH-ADR` / `STRAT-READYZ-PROBE`），证据坐标引 ODR-072 / ODR-069（`tellurion-docs:docs/archive/odr/`）；其中 `STRAT-READYZ-PROBE` 系 W5-F6 归属订正（原 ODR 误记 analytics，实测 `nc -z 8090` 属本仓）；该轮只立单不修复。此前 SVC-STRAT-G3 收口（2026-11-10：主任裁决 A，按已落边界重写验收——内置策略走本地 registry 不联网、非空 `strategy_ref` 走本仓 resolve + 审批闸门、promote 由 agent/操作者直连本仓、旧 DB 注册表已删；原 ①/⑤ 作废，详见 ADR-0004）；此前 SVC-STRAT-G3 复核（2026-11-10：原文 ①/⑤ 与 core 本地 registry 裁决冲突，曾维持 ⛔ 并升级为待主任裁决）；SVC-STRAT-G3-B 读面收口（2026-11-10：`ResolveResult` 增 `status` + `GET /api/strategies/{id}/promotions` 审计读端点；Memory/PG 双腿全绿、两条破坏验证真做真还原）；SVC-STRAT-G4 真回写面停机 + 卡死 job 人工收口演练（2026-11-10，真 PG 16.15 + 真服务 `:18090` + 替身编译进程：非零退出自动 failed / 无终态回写留 running / 重启后仍 running / 内部端点收口 200 且同终态幂等、回退 running 409；库与临时件已清，0 代码改动）；SVC-STRAT-G4 PG 腿（2026-11-10，`tellurion_strategy_test` 全绿含迁移重放指纹 `10f6ee39…2954`）；QT-41c 收口 QT-41b 余项——编译进程状态回写内部端点 + `internal/compilerclient` + `cmd/assetservice` 外部编译器装配；2026-11-12 收口 `STRAT-COMPOSE-AUTH-INJECT`（core `0892bbc`）：统一栈 ai-service 段补齐 `STRATEGY_ASSET_URL` / `STRATEGY_ASSET_TOKEN`（token 为空占位、条件必需），真起 ai-service 已确认读到变量且空 token 显式 warn 401 —— 原文与施工记录移入归档。2026-11-12 二轮补正（core 新提交，未推送）：ai-service 的 `STRATEGY_ASSET_URL` 缺省改为 `http://strategy:8090`（Linux Docker 默认不解析 `host.docker.internal`），宿主网关改为调用方显式覆盖，core compose 注释 + `deploy/README.md` 记下这条差异；带真 service token 的 `create 201 → source 200` 已在隔离 strategy（:18090、内存存储、临时 secret）实测，错 secret 签的 token 与无 token 均 401，隔离 ai-service 日志 `token_configured=true` 且容器内 `strategy:8090/healthz` 200；agent copilot 自动登记链（LLM 配额）仍未触发。
completed-2026-11-13: `STRATEGY-CI-GATES` ✅（提交见 `git log --grep STRATEGY-CI-GATES`；实测库侧 14 条 SKIP→PASS、覆盖率 77.6% → 门 72%），原文与施工记录在 `docs/archive/tasks-archive-2026-11.md`
---

# TASKS — tellurion-strategy 未完成项

> **归档说明（2026-11-11；2026-12-16 续）**：本文件已瘦身为「只装未做的事」。2026-11-10 及以前已收口（✅）的任务原文、施工记录、验收输出与破坏验证，已逐字移入 [`docs/archive/tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)；2026-12 收口的六条（P1D 两单 / W3 V25 两单 / V3 M3c / V3 M4）在新建的 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)。两个归档文件顶部各有「检索索引」表（ID / 标题 / 收口日期 / commit / 证据链接）。检索：`grep -n "<任务ID或commit>" docs/archive/tasks-archive-2026-*.md`。
>
> 状态：`⬜ 待做` / `🔶 进行中` / `⛔ 阻塞（有未解除前置）` / `⏸ 挂起（外部依赖或已裁决暂不实施；**不计入开放项**，重开须另立单并满足该条「重开条件」）` / `✅ 完成（附日期，随即移入归档）`

## 一、未做 / 挂起 / 外部依赖

> 本节 = **只剩 `STRATEGY-V2-W5-V43-STAGE-GATE` 一条 ⏸**（策略腿已并入 core `CORE-V2-GATES-UNWIRED`，2026-12-16）。2026-12-16 台账瘦身：`STRATEGY-V2-P1D-EVIDENCE-REGISTRATION` / `STRATEGY-V2-P1D-FROZEN-V1-IDENTITY` / `STRATEGY-V2-W3-V25-P1-BASELINE-IDENTITY` / `STRATEGY-V2-W3-V25-P6-SHADOW-GATE` / `STRAT-V3-M3C-LIFECYCLE` / `STRAT-V3-M4-MODEL-LIFECYCLE` 六条 ✅ 原文逐字移入新建的 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)（索引见该文件顶部表）。

> **常设口径（非待办）**：**不立项**：已审参数包及其版本（仅 V2 触发时做，需「动态选包、隐私、校准与回退」ADR Accepted，**2026-11-30 口径 = 该 ADR 判定不起草、立项条件见目标 §9**）；参数优化 / 回测（非目标）。

### STRATEGY-V2-W5-V43-STAGE-GATE · 分级准入的策略制品腿（V2 门禁 / 晋级回退单调性） [P2] ⏸（P2 不可判分支 + P4 纯规则已落地；V2 门禁仍未接线）

> 档 5（v2 门禁）· 来源：v2 实现设计 §1 `I-V43.P2/P4` + §2.2 W5 ⑥/⑨ + §3 `E-V43-1/E-V43-2` · 依赖：`I-V42.P1~P3`（路由/参数包判定口径）

> **合并记录（2026-12-16，主任决定）**：本单的**策略腿**（`EvaluateV2Gate` 未接线 + 缺 `I-V42.P1~P3` 判定口径 / `V2ParameterPackRef` 生产者）已并入 core 母单 `tellurion:docs/TASKS.md` 的 `CORE-V2-GATES-UNWIRED`（2026-12-16，母单仍 ⏸）；本单原文、重开条件与交付记录原样保留。

- **① 目标**：策略制品侧的分级准入——V2 参数包门禁在缺少被门禁对象时**判不可判、保持原级**，晋级/回退按阶段单调（不跳级、不借回退绕过）。
- **② 上下文（实测，2026-12-01）**：本仓无参数包本体（`STRATEGY-V2-P1D-FROZEN-V1-IDENTITY` 明写「不做参数包」，ADR-045 D8 也不进因子账本）；core 侧前置**已齐**：`internal/champion/stage_gate.go`（`dec0f0f` + 本轮五要素补记）、`pkg/router/enable.go`（`c5295c0`）；orch 证据账本已具备（`I-V43.P5` 复用）。**原台账把「V2 参数包存在」当成施工前置，与设计相反** —— 设计 `I-V43.P2` 的原话是「无参数包⇒不可判，保持原级」，即门禁**本就该在没有参数包时建成并只走不可判分支**。
- **③ 要求**：① `internal/asset/v2_gate.go` 三态（`passed` / `rejected` / `undecidable`），参数包缺失或无身份 hash ⇒ `undecidable` 并点名 `v2_parameter_pack`；身份在场但判定口径（质量/可解释/校准，`I-V42.P1~P3`）未落地 ⇒ 仍 `undecidable` 并点名 `v2_gate_criteria`；`Promote()` 只认 `passed`。**已完成**。② `promotions.go` 增阶段单调：跳级与回退绕过拒绝（`I-V43.P4`）。**已完成（纯规则）**：规则住 `internal/asset/stage_gate.go`（与 `promotions.go` 同包、同一条晋级路径），阶段词表 / 顺序镜像 core `tellurion:internal/champion/stage_gate.go` 的 `stageLadder`，逐项由 `TestStageLadderMirrorsCore` 与 core 源文件比对（core 只读）；**未接线**到 `Service.Promote` / HTTP（理由见下方 2026-12-15 交付第 2 条）。③ 证据引用沿用既有 `baseline_identity_hash`/`shadow_report_ref` 形态扩展，不另立第三本账（ADR-045 D8）。
- **④ 约束与非目标**：不在本仓造参数包；不做 V3 训练链路（`I-V43.P3` 挂起）；不改 core 冻结节（归 `I-V44.P6`/`I-V43.P6`）；V2 参数包的判定口径不在这里发明（归 `I-V42.P1~P3`），口径未落地前不返回 `passed`。
- **⑤ 验收**：`go test ./internal/asset -run TestV2GateUndecidable -count=1` PASS —— 它只证明**不可判分支**（参数包缺席、无身份 hash、身份在场但口径未落地三条都 `undecidable` 且 `Promote()==false`），**不证明判定分支**（判定分支仍未落地，见 `TestV2GateUndecidable` 注释）。P4（`I-V43.P4`）：`go test ./internal/asset -run 'TestStagePromotion|TestStageLadderFrozen' -count=1` PASS —— 跳级 / 借回退绕过 / 同阶段 / 未知阶段 / 缺身份五条负例被拒且点名被跳过的阶段，逐级晋级与逐级回退放行；`TELLURION_CORE_REPO=<core 仓> go test ./internal/asset -run TestStageLadderMirrorsCore -count=1` PASS —— 镜像与 core `stageLadder` 逐项一致；core 源不在场时该腿显式 skip（**skip ≠ 通过**，CI 只 checkout 本仓）。**E-V43-1 / E-V43-2 在本仓当前仍记为「不可判定」**：E-V43-1 需要 P2 的判定分支可用 + core V1 五要素**验收证据**（E-V44-1/2/3）产出 + P3 解挂；E-V43-2 的**规则级**判据已落地（`TestStagePromotion`），但**链路级**不可判定——本仓资产模型没有阶段状态（阶段登记面尚无生产者），P4 规则未接到任何运行时晋级点。按验收矩阵通则，**不可判定期间不得记为通过，也不得写成「暂缓」**——要写成「不可判定（缺 X、Y）」，缺什么点名什么。
- **⑥ 边界**：策略制品侧门禁在本仓；V1 门禁与身份冻结归 core（`I-V43.P1/P6`、`I-V44.P6`）；证据账本归 orchestration（`I-V43.P5`）。
- **状态与解挂条件（2026-12-01 复核后重写）**：
  - 已成立：core `stage_gate.go` + `pkg/router/enable.go` 落地（原重开条件①）；
  - 已落地但只覆盖不可判分支：本仓 `v2_gate.go`（原重开条件②从「施工前置」改为「**判定分支的验证前置**」——等 `I-V42.P1~P3` 给出判定口径、参数包身份存在后，再补 `TestV2Gate` 判定分支）；
  - 仍未成立：V1 五要素**验收证据**（`E-V44-1/2/3`）未产出 ⇒ V1 未冻结，V2/V3 不得启动（设计 §2.2 W3 备注；core 侧五要素**门禁**已由 `TestV1Gate` 落地，但它只拦不生成证据）；`I-V43.P4` 已落地（纯规则，2026-12-15）。
  - 因此本单**保持 ⏸**，剩余工作是「P4 规则接上阶段登记面」与「等 V1 验收证据 / P2 判定口径」，不是「等参数包存在才开工」。
- **最近复核（2026-12-01）**：设计原文判读 + 不可判分支落地；`E-V43-1/E-V43-2` 在本仓仍**不可判定**，不得声称通过。
- **最近复核（2026-12-15 `CORE-V2-GATES-UNWIRED`）**：`EvaluateV2Gate` 维持 **not_evaluated**（接不上，非忘记接）。两条理由：① 本门禁两条可达路径都返回 `undecidable`，接进 `Service.Promote` 会让**每次 V1（builtin/wasm）晋升**都撞「不可判 ⇒ 保持原级」，等于锁死 V1——错误接线；② V2 晋升路径不存在（`V2ParameterPackRef` 无生产者，`I-V42.P1~P3` 未落地），无可门禁对象。反证 `TestV2GateUndecidable`（`undecidable/rejected` 的 `Promote()` 恒 false）。重开条件同 ⑤/状态段：等判定口径 + 参数包身份后，在**真正的 V2 晋升点**接线并补负例。

**交付（2026-12-15，`I-V43.P4` 纯规则）**

- **改动**：新增 `internal/asset/stage_gate.go`（阶段单调纯规则）与两份用例——`stage_gate_test.go`（`TestStagePromotion` / `TestStageLadderFrozen`）、`stage_ladder_parity_test.go`（`TestStageLadderMirrorsCore`）。无 DDL、无接口、无依赖变更（`go.mod` 未动）。
- **阶段源**：词表 / 顺序**镜像** core `tellurion:internal/champion/stage_gate.go` 的 `stageLadder`（`draft → shadow → production`）。core 的 module path 是单段 `tellurion`，本仓无法 import（单仓可自证，AGENTS §2），所以「引用」落在**源文件级比对**：`TestStageLadderMirrorsCore` 用 AST 读 core 的 `var stageLadder` 与同文件 const，逐项比名字与顺序；`TELLURION_CORE_REPO` 或邻接 checkout 都不在场时**显式 skip 并在信息里写明 skip ≠ 通过**（CI 不 checkout 其他仓）。本仓侧另有 `TestStageLadderFrozen` 钉死期望序列，防仓内被顺手重排。
- **规则**：`EvaluateStageTransition(req)` 是纯函数（无 IO、不判证据）。合法 = 相邻级（晋级下一级 / 回退上一级）；跳级、跨级回退（借回退绕过）、同阶段、未知阶段、缺 `strategy_id` 一律拒绝，`Skipped` 与 detail **逐项点名**被跳过的阶段；`invalid_request` / `invalid_stage` / `same_stage` / `skip_level` 四个拒绝码沿用 core 同一套 wire 词。
- **未接线（刻意）**：`Service.Promote` / HTTP 一行未改。本仓资产模型**没有阶段状态列**，`Promote` 也不知道「当前在哪一级」；硬接就得让调用方自报 `from`（自报即可绕过）或凭空造阶段（= 第二份阶段状态，正是 core 注释里「阶段归 strategy 登记面」要避免的）。同批**不接 V2 门禁**：`V2ParameterPackRef` 无生产者，接进去会锁死 V1 晋升（同上条 2026-12-15 复核）。接线点 = 阶段登记面出现生产者之后的真正晋级点，届时补正例 + 负例。
- **本地证据**（Go 1.26.12，无 DSN）：`go build ./...` / `go vet ./internal/asset` 通过，`gofmt -l internal/asset` 无输出；`TestStagePromotion`（8 子例）/ `TestStageLadderFrozen` / `TestStageLadderMirrorsCore`（带 `TELLURION_CORE_REPO`）全 PASS。
- **破坏验证（3 条，全部在隔离副本里做，共享工作树未改动）**：① 镜像重排（shadow / production 互换）⇒ `TestStageLadderFrozen` 红（「顺序即规则，不得重排」）；② 用一份多一级的假 core 源作 `TELLURION_CORE_REPO` ⇒ `TestStageLadderMirrorsCore` 红并列出两侧阶梯（证明该腿不是假绿）；③ 去掉晋级跳级拒绝分支 ⇒ `TestStagePromotion` 的「跳级晋级」与「只有相邻级放行」两子例红。
- **未做**：不接 V2 门禁（理由同上）、不在本仓存阶段状态、不改 core、不改 contracts、不产 E-V43-2 的链路级证据。

## 二、跨仓指针（不在本仓，勿双写）


| 事项 | 去哪 |
|---|---|
| 执行侧闸门与 `strategy_ref` 消费 | `tellurion:docs/TASKS.md` |
| 版本输入与 hash 契约 | `tellurion-contracts:docs/TASKS.md` |
| 编排侧提交 | `tellurion-orchestration:docs/TASKS.md` |

## 维护本文件

- **新增单**：写全六字段；六字段里必须显式引用**冻结契约的路径与节号**（契约仓的包路径、设计文档的节号），不许写"参考相关实现"。
- **派工前先证伪前提**：读码核对工单写的前提；不符就停下回报 + 给拆法，不硬做、不扩范围。
- **跨仓引用写 `repo:path`**（如 `tellurion:docs/TASKS.md`），不做可点击相对链接。
- **顺序纪律**：同一波次内撞同一批文件的单按单号串行，一单一 commit。
