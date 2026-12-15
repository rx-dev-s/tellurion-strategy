# TASKS 归档 — tellurion-strategy（2026-12）

> **本文件是 `docs/TASKS.md` 的按月历史归档，进 git、不删除**。收录范围 = 2026-12 已收口（✅）的任务原文与当时施工记录，**逐字搬入、未改写**（原文件 frontmatter 留在新台账；任务标题与正文原样保留，标题上方补 `<a id="<ID>">` 锚供索引跳转）。

> **检索方式**：按任务 ID `grep -n "<ID>" docs/archive/tasks-archive-2026-12.md`；按 commit `grep -n "<sha>" docs/archive/tasks-archive-2026-12.md`。

## 检索索引

| ID | 标题 | 收口日期 | commit / 正文所记 | 证据链接 |
|---|---|---|---|---|
| STRATEGY-V2-W5-V43-STAGE-GATE | 分级准入的策略制品腿（V2 门禁 / 晋级回退单调性） | 2026-12-16 | PR #7 merge `880ecf7`；真库腿 CI run `49653342110` | [原文](#STRATEGY-V2-W5-V43-STAGE-GATE) |
| STRATEGY-V2-P1D-EVIDENCE-REGISTRATION | 精验凭证登记（promote 读冻结节） | 2026-12-15 | 内部端点 + 三态判定；V2 门禁仍未接线 | [原文](#STRATEGY-V2-P1D-EVIDENCE-REGISTRATION) |
| STRATEGY-V2-P1D-FROZEN-V1-IDENTITY | 冻结 V1 的资产侧身份 | 2026-12-15 | 关闭口径：`frozen_champions` 是唯一载体 | [原文](#STRATEGY-V2-P1D-FROZEN-V1-IDENTITY) |
| STRATEGY-V2-W3-V25-P1-BASELINE-IDENTITY | 影子对照的基线身份 | 2026-12-01 | `b868bb6` | [原文](#STRATEGY-V2-W3-V25-P1-BASELINE-IDENTITY) |
| STRATEGY-V2-W3-V25-P6-SHADOW-GATE | 晋级影子门禁 | 2026-12-01 | `175b1cf` | [原文](#STRATEGY-V2-W3-V25-P6-SHADOW-GATE) |
| STRAT-V3-M3C-LIFECYCLE | 策略退役八态生命周期账 + 读面 + 冻结节互引 | 2026-12-08 | pin `v0.31.0`；独立 worktree 3 条破坏验证 | [原文](#STRAT-V3-M3C-LIFECYCLE) |
| STRAT-V3-M4-MODEL-LIFECYCLE | 模型制品 / 校准 / 服务配置存储 + 复用八态 | 2026-12-08 | pin `v0.32.0`；3 条破坏验证 | [原文](#STRAT-V3-M4-MODEL-LIFECYCLE) |

---

## 2026-12-16 台账瘦身归档

> 来源：2026-12-16 台账瘦身（docs-governance）。本批只改台账，零业务代码、零 DDL、不改 contracts；
> 以下 6 条 ✅ 及其所在的 `####` / `##` 分节标题自 `docs/TASKS.md` 逐字搬运，未改写、未重算证据。

#### 2026-11-13 五角审查 · 档 4（已收口）

> `STRATEGY-CI-GATES` 已 ✅（2026-11-13），原文与施工记录在归档「2026-11-13 收口」节，索引见归档顶部检索表。

**其余无未做 / 挂起 / 外部依赖项**（截至 2026-11-13）。已收口单的正文与施工记录全部在归档文件里；新增工作一律另立单。

#### 2026-11-30 v2.0 门禁任务单（只立单不施工）

> 来源：`tellurion-docs:docs/design/v2-0-target-architecture.md` §4/§6。本仓目标增量 = 登记通过精验的定义与版本、被冻结的 V1；仅在 V2 触发时管已审参数包。

<a id="STRATEGY-V2-P1D-EVIDENCE-REGISTRATION"></a>

### STRATEGY-V2-P1D-EVIDENCE-REGISTRATION · 精验凭证登记（promote 读冻结节） [P2] ✅（2026-12-15；V2 门禁仍未接线）

> 档 5（v2 门禁）· 来源：v2 目标 §6 P1d + §4 · 依赖：无（本仓先行；P1b verdict 产出未到位 ⇒ 本单只做**消费面**，不产 verdict）

- **① 目标（2026-12-15 重写后口径）**：让 `promote` 在资产面能回答「这份资产有没有一份已通过的 5+1 verdict 支撑」。证据的**唯一载体**是 `strategy.frozen_champions` 的现有列（`evidence_id` / `evidence_hash` / `review_refs` / `protocol_ref`），**不新增列、不建第二本证据账**。
- **② 写入面（裁决 A）**：内部端点 `POST /internal/strategies/{id}/evidence`（service-only，`internal/httpapi`）；public 面**不可写**——promote body 带任何证据字段一律 400 `invalid_request`（严格解码），禁止请求方自报 `pass`（选项 B 被否）。证据登记与冻结是同一张表的同一次 append；`RegisterEvidence` 对同身份（`set_hash`）重登记幂等 200，`Freeze` 保持重复 409 `already_frozen`。
- **③ 判定（`internal/asset/evidence.go`）**：三态 `passed` / `rejected` / `not_evaluated`，只有 `passed` 让 `Promote()` 为真。有活跃冻结节时：证据字段缺失（`evidence_id` / `evidence_hash` / `protocol_ref` / `review_refs<2`）⇒ 409 `evidence_missing`；冻结的 `(version_hash, artifact_hash)` 与 promote 目标不一致 ⇒ 409 `evidence_mismatch`。没有活跃冻结节 ⇒ `not_evaluated`：结论随 promote 响应回显（`evidence.decision`），**不得冒充 passed**，但也不阻断——V1 builtin / wasm 按既有逻辑保持可用。
- **④ 已关掉的字段**（原 ③ 中由 `frozen_champions` 覆盖的部分）：verdict 形状、六维结论与 `unassessed`、`NumTrials/FailedTrials`、生成时间、run 三 hash、只读引用字段与读面——全部由冻结节现有列 + `frozen.Champion` 契约承载，本单不再另立。「引用 run 失效 ⇒ `evidence_stale`」也不在本仓：本仓没有 run 读面，失效判定归 orchestration / `tellurion-agent`。
- **⑤ 验收（已真跑）**：`go test ./... -count=1 -p 1` 全绿（无 DSN：PG 腿按设计 SKIP）。用例：`TestEvaluatePromotionEvidence`（三态 + `not_evaluated` 不冒充通过）、`TestPromoteReadsFrozenEvidence`（缺证据拒绝且不推进 active / 不匹配拒绝 / 匹配通过 / 无冻结节 not_evaluated 但按 V1 推进 / 读面报错 fail-closed / builtin 不被锁死）、`TestHTTP_EvidenceRegistrationRequiresInternalCredential`（public 401 / 非 service 403 / service 进业务层）、`TestHTTP_PromoteBodyCannotSelfAttestEvidence`（promote body 自证 ⇒ 400）、`TestHTTP_PromoteReadsFrozenEvidence`（not_evaluated / passed + 幂等 / evidence_missing / evidence_mismatch）。
- **⑥ 边界**：登记字段、promote 门与内部端点在本仓；verdict 产出归 `tellurion-agent`；冻结与对照口径归 core（`CORE-V2-P1D-FREEZE-V1`）。
- **未接 / 等上游（不冒充完成）**：① V2 门禁 `I-V43.P2` 仍是 `not_evaluated`（无参数包生产者，接进 V1 promote 会锁死 V1，见 `STRATEGY-V2-W5-V43-STAGE-GATE` 2026-12-15 复核）；② 是否把「无活跃冻结节」从 `not_evaluated` 收紧为拒绝，要等 P1b verdict 真实产出（本仓没有 fixture 以外的证据源）。
- **历史**：原 ⑦ 的写入面三选一已于 2026-12-15 由用户裁决为 **A（内部端点 + 内部凭据）**；原「重开条件」三条随之关闭（本单不再 ⏸）。

<a id="STRATEGY-V2-P1D-FROZEN-V1-IDENTITY"></a>

### STRATEGY-V2-P1D-FROZEN-V1-IDENTITY · 冻结 V1 的资产侧身份（不可变、可对账） [P2] ✅（2026-12-15 关闭：`frozen_champions` 是唯一载体）

> 档 5（v2 门禁）· 来源：v2 目标 §6 P1d · 依赖：`STRATEGY-V2-P1D-EVIDENCE-REGISTRATION`（已落地）

- **① 目标**：让被冻结的 V1 在资产面有一个**不可变身份**：同一 `(strategy_id, version_hash, artifact_hash)` 永远指向同一份已精验资产，且能与 core 的冻结节逐字段对账。
- **② 关闭口径（2026-12-15 用户裁决）**：`strategy.frozen_champions` 就是冻结身份的唯一载体，**不再新增 `frozen_v1` 标记、不建第二张冻结节 / 读面**。原 ③ 的四个「新增」项按实测逐一关掉：
  - 「复用既有身份字段 `active_version_hash` + `active_artifact_hash`」——不需要也不应复用：V1 冻结身份已由冻结节（`definition_hash` + `version_hash` + `artifact_hash` + `set_hash` / `freeze_id`）承载；`active_*` 只回答「线上版本」，两者刻意分离（原 ④ 的要求）。
  - 「新增 `frozen_v1` 标记与冻结节」——已由 V3 M2 T4 的 `frozen_champions` 覆盖（`internal/asset/ddl.go`：append-only + 解冻审计 + 活跃唯一部分索引）。
  - 「冻结后禁止覆盖或删除」——已由既有守卫覆盖：活跃冻结节下登记不同定义 / deprecate 冻结版本 ⇒ 409 `strategy_frozen`；冻结节身份列不可改（解冻只写 `unfrozen_*` 四列白名单 + 守卫测试）。
  - 「`GET /api/assets/v1` 六元组读面」——不新增：既有公开读面 `GET /api/strategy-definitions/{id}/frozen-state` 返回 `{active, history}`，`frozen.Champion` 已含六元组（`strategy_id` 在行上，`version_hash` / `artifact_hash` / `evidence_id` / `approved_at` / `set_hash` 在冻结节里），core 对拍直接用它。
- **③ 未做（明确边界）**：不改 `active` 语义；不做参数包 / 选包 / 防抖（V2）；对拍用例在 `tellurion:CORE-V2-P1D-FREEZE-V1`，本仓不反向依赖 core。
- **最近复核（2026-12-15）**：前置 `EVIDENCE-REGISTRATION` 已落地 ⇒ 本单按「`frozen_champions` 唯一载体」关闭；若 core 对拍需要额外坐标，另立单，不在本单续做。

#### 2026-12-01 v2.0 W3 任务单（策略侧）

> 来源：`tellurion-docs:docs/design/v2-0-implementation-design.md` §1 V-25、§2.2 W3 ⑥、§3 E-V25-1/E-V25-3。本仓在 W3 的施工腿只有 V-25 的 P1/P6；`I-V43` 在本仓的 P2/P4 属 §2.2 W5 且依赖未成立，另立挂起条目见本节末。

<a id="STRATEGY-V2-W3-V25-P1-BASELINE-IDENTITY"></a>

### STRATEGY-V2-W3-V25-P1-BASELINE-IDENTITY · 影子对照的基线身份（四项齐备、内容寻址、可追溯） [P1] ✅

> 档 5（v2 门禁）· 来源：v2 实现设计 §1 `I-V25.P1` + §2.2 W3 ⑥ + §3 `E-V25-1` · 依赖：无（本仓先行）

- **① 目标**：给出影子对照的**基线身份**值类型：策略版本 + 参数包 + 数据快照 + 引擎版本四项齐备才成立；同一内容只对应一个身份 hash，缺任一项即「基线缺失，不可比较」。
- **② 上下文（实测）**：本仓只有 `internal/asset/hash.go:41` 的 `VersionHash` / `hash.go:68` 的 `ArtifactHash`（策略源码与字节码的内容寻址），**没有**基线身份；`promotions.go:16` 只有 promote 审计；运行口径锁（`run_context.go`）在 core，不在本仓。
- **③ 要求**：① `BaselineIdentity` 承载四项：`strategy_id` + `version_hash`（+`artifact_hash`，builtin 允许为空）+ 参数包引用（id + hash）+ 数据快照引用（id + hash）+ 引擎版本；② `Validate` 对四项做 fail-closed 校验（hash 形状、必填、未知留空一律拒）；③ `IdentityHash()` 用**固定域标签 + 定长前缀编码**做内容寻址（同内容同 hash、任一项变则 hash 变）；④ 提供与当前 active 的两个 hash 比对的方法，供 P6 门禁判「基线条目就是线上那一条」。
- **④ 约束与非目标**：**不承载任何因子**（ADR-045 D1/D2：因子账本唯一权威在 core `pkg/mining`，本仓只承载策略制品）；**不建参数包生命周期、不做选包/保持/防抖**（V2 触发才做，参见 `STRATEGY-V2-P1D-FROZEN-V1-IDENTITY` 的「不立项」）；不建基线库表、不做基线读面（首个切片只落值类型 + hash，登记在 P6 的审计引用列）；不产出 Δ 报告（归 analytics `I-V25.P5`）；不校验参数包/快照内容本身（本仓只认引用与 hash）。
- **⑤ 验收**（可机械执行）：① `go test ./internal/asset -run TestBaselineIdentity -count=1 -v` PASS（四项齐备才成立；缺任一腿拒绝；同内容 hash 稳定、逐项改字段 hash 变；`MatchesActive` 只认同版本同 artifact）；② 破坏验证：在独立 worktree / `%TEMP%` 副本里把域标签或编码字段序临时改一处 ⇒ 用例红，逐字节还原后复绿。
- **⑥ 边界**：身份值与 hash 在本仓 `internal/asset/baseline.go`；口径锁定（同窗口/同标的池/成本/撮合）归 core `pkg/backtest`（`I-V25.P2`）；Δ 报告与预注册指标归 analytics（`I-V25.P3/P5`）；影子任务与证据账本归 orchestration（`I-V25.P4`）。域标签暂住本仓：跨仓只**携带**身份 hash，不要求他仓重算；若日后 analytics 必须重算，按 contracts 收编流程迁走（不在本单范围）。
- **收口（2026-12-01，`b868bb6`）**：`baseline.go` 落地四项 fail-closed 校验 + 域标签内容寻址 hash（`EstablishedAt` 不进身份）+ `MatchesActive`；参数包/快照「只存引用 + hash、不进因子账本」写进类型注释。`go test ./internal/asset -run TestBaselineIdentity -v` PASS；`%TEMP%` 副本删快照腿 ⇒ 红、还原 ⇒ 绿；函数覆盖 100%。证据：`reports/v2/COVERAGE.d/w3-v25-baseline-shadow-gate.md`。

<a id="STRATEGY-V2-W3-V25-P6-SHADOW-GATE"></a>

### STRATEGY-V2-W3-V25-P6-SHADOW-GATE · 晋级影子门禁（未达标 / 样本内比较拒绝替换线上基线） [P1] ✅

> 档 5（v2 门禁）· 来源：v2 实现设计 §1 `I-V25.P6` + §2.2 W3 ⑥ + §3 `E-V25-3` · 依赖：`STRATEGY-V2-W3-V25-P1-BASELINE-IDENTITY`（本仓内先行）

- **① 目标**：让「替换线上基线」这件事必须拿出**样本外、预注册指标达标、基线与当前线上一致**的对照凭证；拿不出或不合格一律拒绝替换，通过后仍需人工（`X-Actor`）发起 promote——门禁不自动上线。
- **② 上下文（实测）**：`internal/asset/service.go:504` 的 `Promote` 只校验 artifact 状态位（`validated`）与工具链；`promotions.go:16` 只有审计三件套（人/时间/结论），**没有任何对照凭证入口**；`strategy_promotions` 表只有六列（`ddl.go:106`）。
- **③ 要求**：① promote 请求可携带 `shadow` 凭证（Δ 报告坐标 + 比较口径 + 基线身份 + 候选身份 + 逐条预注册指标结果）；② **存在线上基线（`active_version_hash` 非空）且候选与线上不同**时，无凭证拒绝替换；③ 凭证必须：口径为样本外（样本内直接拒）、基线条目与当前 active 两个 hash 一致、候选项与本次 promote 目标一致、每条指标带 `metric_caliber_id` 与置信区间且全部已判达标（任一未达标记拒）；④ 无线上基线时视为建立基线：不比较，携带凭证反而拒绝（无基线可比较，不接受假对照）；⑤ 通过后在 `strategy_promotions` 审计行追加 `baseline_identity_hash` + `shadow_report_ref` 两列，供回溯「凭哪份对照上的线」；⑥ 新拒绝语义进 `api-schema.md` 的错误码表（409 分码），不借 `invalid_transition` 冒充。
- **④ 约束与非目标**：**不计算** Δ 指标、**不定义**阈值与预注册口径（归 analytics `I-V25.P3/P5`），本仓只判「是否已判定达标」与身份/口径自洽；不建证据账本（归 orchestration `I-V43.P5`）；不做自动上线、不做候选排队；不把参数包状态塞进因子账本（ADR-045 D8）；不校验 Δ 报告内容真实性（本仓无报告生产与回查面，重开条件见证据登记文件）。
- **前置依赖（跨仓，2026-12-01 实测未落地）**：`I-V25.P3` 预注册指标在 analytics 侧尚无落地，真实 Δ 报告（`I-V25.P5`）也未到达 ⇒ 本单只做**门禁消费面**（不产默认阈值）；在该依赖成立前，替换线上基线一律 `shadow_evidence_missing` fail-closed，**不得**对外声称「影子对照已跑通」。
- **⑤ 验收**（可机械执行）：① `go test ./internal/asset -run TestShadowGate -count=1 -v` PASS（无凭证替换 ⇒ 拒；样本内 ⇒ 拒；任一指未达标 ⇒ 拒；基线与当前 active 不符 ⇒ 拒；候选与 promote 目标不符 ⇒ 拒；四腿样本外且全达标 ⇒ 放行并回写状态；无基线时携带凭证 ⇒ 拒）；② 破坏验证：把门禁判断临时短路为放行 ⇒ 用例红，逐字节还原后复绿；③ 审计列落值：真 PG 上 promote 后读回 `baseline_identity_hash` / `shadow_report_ref` 与凭证一致（无 DSN 时该腿按设计 skip，CI 带 DSN 必跑）。
- **⑥ 边界**：门禁判定与审计引用在本仓 `internal/asset/promotions.go` + `service.go` + `ddl.go`；Δ 报告、阈值、预注册指标归 analytics；同口径运行 spec 归 core；证据账本归 orchestration；`I-V43` 的分级门禁（V2/V3 不可判）不在本单。
- **收口（2026-12-01，`175b1cf`）**：`guardBaselineReplacement` 接入 `Promote`（builtin 与 wasm/so 两条路径都在写 active 之前判）；`strategy_definitions.baseline_established` 区分首次建立 / 历史断档（用户裁决：清空 active 后重建一律 `baseline_history_gap`）；`promote` body 增可选 `shadow`，8 个领域码进 api-schema；审计两列 + 读面回显。`TestShadowGate`（12 子例）/`TestShadowGate_PG`（真库）/`TestPromoteShadowGateHTTP` 全 PASS；`%TEMP%` 副本短路门禁 ⇒ 红、还原 ⇒ 绿；全仓覆盖率 78.1%（floor 72%）。证据同上文件。


## 二、V3.0 M3c 施工单（2026-12-08，已授权）

> 来源：`tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4.3 / §7 / §8.3 / §9.3 T12；用户 2026-12-08 授权 M3（D-6 退役账归本仓）。只在本仓建生命周期账，不建第二本证据账。

<a id="STRAT-V3-M3C-LIFECYCLE"></a>

### STRAT-V3-M3C-LIFECYCLE · 策略退役八态生命周期账 + 读面 + 冻结节互引 [P0] ✅（2026-12-08）

- **① 目标**：新增 append-only `strategy.lifecycle_transitions` 与纯转移校验、只读读面；当前态由最新迁移行派生（不物化）；与 M2 `strategy.frozen_champions` 互引（设计 §4.3、§8.3）。
- **② 上下文**：M2 T4 已落 `strategy.frozen_champions`（`internal/asset/ddl.go:181`，`freeze_id` / `definition_hash` / 解冻四列）；DDL 唯一入口 `internal/asset/ddl.go`；迁移历史与解冻审计已有先例（`internal/registry/pgstore.go`）；纯转移模式参照 core `pkg/state/transition.go`（纯函数 + 显式边表 + 缺边拒绝）。
- **③ 要求**：① DDL：`strategy.lifecycle_transitions`（`transition_id` 主键，`definition_hash` 索引，append-only，含 `from/to/reason/evidence_refs/actor/approver/rollback_to/freeze_id/decided_at/transition_hash`）；② 纯转移校验：只允许设计 §8.3 边、`from` 必须等于该定义最新行派生态、`agent:` 身份不得作 approver、`retired/superseded` 为终态无出边；③ 读面：按 `definition_hash` 取当前态与历史；④ 与 `frozen_champions` 互引：退役 / 取代必须带 `freeze_id`，终态后旧证据、旧冻结节、旧迁移行永久可读；⑤ 无自动迁移链路（只有人类 API 触发）。
- **④ 约束与非目标**：不做自动休眠 / 降权 / 退役；不删迁移行、不改历史行；不写 `run.run_evidence`（唯一权威是本表，D-7）；不改 `frozen_champions` 既有列语义；不复制 core 状态机实现。
- **⑤ 验收**：`go build ./...` / `go vet ./...` / `gofmt -l .` 空 / `go test ./... -count=1 -p 1` 全绿；真库腿（仓内 PG 套件，带 DSN）实跑迁移幂等与 append-only；`TestLifecycleTransitionsAppendOnly`、`TestRetiredKeepsOldEvidenceReadable`、`TestLifecycleRejectsIllegalEdge`。破坏验证 3 条（自动休眠 / 删除旧行 / 退役删证据），独立 worktree 真做。
- **⑥ 边界**：生命周期账与读面在本仓；触发评估与事件归 orchestration；运行时证据归 core；契约形状 pin 待 `CT-V3-M3-LIFECYCLE-SHAPES` 发 tag 后升级。

**交付（2026-12-08，T12 完成）**

- **契约 pin**：`tellurion-contracts` `v0.28.0` → **`v0.31.0`**（`lifecycle` 包：8 态 / 18 条边 / `Transition` 12 字段 / 严格 `ParseTransition`）。`replace` 与 `go.work` 均无。
- **DDL**：`internal/asset/ddl.go` 数组末尾追加 `CREATE TABLE IF NOT EXISTS strategy.lifecycle_transitions`（13 列，逐一对齐契约 json 字段；`from`/`to` 是 SQL 关键字故列名 `from_state`/`to_state`）+ `lifecycle_transitions_definition_idx (definition_hash, decided_at DESC)`。既有语句一字未改。
- **代码**：新增 `internal/lifecycle/`（`Store` 端口 `Latest` / `AppendIfCurrent` / `History` / `TransitionExists` / `Freezes`；`Memory` 与 `PG` 两实现；`Service` 做契约 `Validate` + 历史性校验 + 读面 `Snapshot`）；`internal/httpapi` 新增两条端点（`GET /api/strategy-lifecycle/{definition_hash}` 公开读、`POST /api/strategy-lifecycle/{definition_hash}/transitions` service-only 写）与 7 个领域码；`cmd/assetservice` 装配（有 PG 池走 PG，否则内存）。
- **验收证据**（本地 PG 16.15，库 `tellurion_strategy_m3c_test`，**非部署库**）：`go build ./...` / `go vet ./...` 通过，`gofmt -l .` 无输出；`go test ./... -count=1 -p 1` 全绿（带 DSN），覆盖率 **78.0%**（地板 72%）。真库腿实跑：`TestLifecycleTransitionsAppendOnly` / `TestRetiredKeepsOldEvidenceReadable` / `TestLifecycleRejectsIllegalEdge` 全 PASS；迁移幂等由 `internal/asset` 的 `TestPGMigrationsAreReplayable` 覆盖（新表进指纹，连跑两次不变）。
- **破坏验证 3 条（独立 worktree，已还原）**：① `Current` 里自动 `Append` ⇒ `TestLifecycleAppendOnlyReachableFromHTTP` 红；② 给 store 加 `Delete` 并被终态路径调用 ⇒ `TestLifecycleStoreHasNoUpdateOrDelete` 红；③ 退役跳过 `frozen_champions` 存在性校验 ⇒ `TestLifecycleRejectsIllegalEdge`（退役冻结点属于别的定义）与 `TestAppendRejectsHistoricalViolations` 红。
- **偏差 / 澄清**：
  1. **端点前缀**用 `/api/strategy-lifecycle/...` 而非 `.../strategy-definitions/lifecycle/...`——后者与既有 `{id}/frozen-state` 在 Go 1.22 mux 里对 `/api/strategy-definitions/lifecycle/frozen-state` 判不出更具体者，注册期 panic。
  2. **隐式 `active`**：某定义还没有任何迁移行时 `Current` 回答 `active` + `derived_from=bootstrap`（设计留白）；首条迁移的 `from` 必须是 `active`。
  3. **`superseded` 的冻结点归属**：只校验 `freeze_id` 存在，不校验 `definition_hash`（后继定义的 hash 由 `evidence_refs` 的 `strategy-definition://` 坐标携带，v1 不加字段）；`retired` 则必须同定义。
  4. **append-only 兜底**：单角色部署下 `REVOKE UPDATE/DELETE` 无意义，改为「接口不给 Update/Delete（反射守卫）+ 主键拒绝重放 + `AppendIfCurrent` 事务内 advisory lock 复核当前态」。
  5. **CI 加 `-p 1`**：库侧用例共享同一 `strategy` schema，跨包并行会互相污染（T12 实测：`internal/registry` 夹具清 `frozen_champions` 时并行跑的 `internal/lifecycle` 读到空表 → 假红）。`go test` 两步都加 `-p 1`，与 tellurion-agent 同口径。
  6. `ErrTerminalState`（409）是**防线二**：正常情况契约边表先以 400 拒掉终态出边，该分支只在契约未来加出边时生效。
- **未做**：不写 `run.run_evidence`（D-7）、不写 `risk.*`、不做触发评估（orchestration T13）、不写 `frozen_champions`。


## 三、V3.0 M4 施工单（2026-12-08，已授权）

> 来源：`tellurion-docs:docs/design/v3-0-m4-implementation-design.md` §5 / §6 / §7 / §8.1 / §10 T2 与 §4.0 第 1 条；用户 2026-12-08 批准 D-1~D-8。本仓只落「模型的存储 + 生命周期复用」，不建第二套状态机、不建第二库。

<a id="STRAT-V3-M4-MODEL-LIFECYCLE"></a>

### STRAT-V3-M4-MODEL-LIFECYCLE · 模型制品 / 校准 / 服务配置存储 + 复用八态做再训练 / 回退 / 退役 [P0] ✅（2026-12-08）

- **① 目标**：模型制品、校准、回退策略、服务配置四类事实在 `strategy` schema 有 append-only 账；再训练 / 回退 / 退役**复用** `strategy.lifecycle_transitions` 的八态，不新增状态、不建第二张状态表。
- **② 上下文**：M3c T12 已落 `internal/lifecycle`（`Store` / `Memory` / `PG` / `Service`，`Append` 做契约边表 + 历史性校验）与 `strategy.lifecycle_transitions`（`internal/asset/ddl.go`）；M2 T4 已落 `frozen_champions`；契约 `tellurion-contracts@v0.32.0` 新增纯形状包 `model`（五形状 + `Validate` + `Compute*` + 严格 `Parse*`，设计 §5 / §6）。DDL 唯一入口仍是 `internal/asset/ddl.go`。
- **③ 要求**：① 四张账表 append-only，重登同一身份即拒；② 制品身份绑定 `definition_hash`，校准 / 服务配置 / 回退策略的引用必须真实存在且对齐（坐标 hash = 已登记 `content_hash`）；③ 再训练＝新 `definition_hash` 下的新制品行 + 旧定义 `superseded` 边；回退＝目标制品已登记 + `rollback_to` 历史非终态 + 边在边表内（不得 `suspended → active` 跳级）；退役＝`retired` 终态；三者的迁移行 `evidence_refs` 必须带 `model-artifact://<definition_hash>/<artifact_hash>` 坐标；④ 一律复用 contracts `Validate`（未知族类 / 未知方法 / 未知回退动作 / 改字节不换 hash 全拒）；⑤ 无 HTTP 端点、无后台循环（本单只落存储层）。
- **④ 约束与非目标**：不改义 `asset.Definition`；不做训练 / 推理 / 评估（core / orchestration / analytics）；不写 `ModelEvaluation`（owner = orchestration，D-7 走 `run.run_evidence`）；不新建库、不跨 schema 写、不新增主键状态列；不加 `replace` / `go.work`。
- **⑤ 验收**：`go build ./...` / `go vet ./...` / `gofmt -l .`（空）/ `go test ./... -count=1 -p 1` 全绿；真库腿（`STRATEGY_TEST_DSN`）实跑；用例 `TestModelArtifactAppendOnly` / `TestCalibrationHashReproducible` / `TestRetrainAndRollbackUseLifecycleEdges` / `TestServingConfigRequiresKnownRefs` + 真库同名 `TestPG_*`；破坏验证 3 条（覆盖旧制品 / 删迁移行仍放行 / 回退跳级）在 `%TEMP%` 副本真做。
- **⑥ 边界**：存储与生命周期复用在本仓 `internal/model` + `internal/asset/ddl.go`；训练与推理归 core（T4）、预注册与评估调度归 orchestration（T3）、扣费后增量与漂移报告归 analytics（T5）、形状归 contracts（T1）。

**交付（2026-12-08）**

- **契约 pin**：`tellurion-contracts` `v0.31.0` → **`v0.32.0`**（`model` 包五形状 + `Validate` / `Compute*` / 严格 `Parse*`）。`replace` 与 `go.work` 均无。
- **DDL**：`internal/asset/ddl.go` 数组末尾追加四条建表 + 三条索引（`model_artifacts` / `model_calibrations` / `model_fallback_policies` / `model_serving_configs`）。既有语句一字未改。
- **代码**：新增 `internal/model/`（`model.go`：`Store` 端口、`Service`、`Transitioner` 端口、哨兵族、`ArtifactCoordinate`；`memory.go`；`pgstore.go`；`guard_test.go`；`model_test.go`；`pgstore_test.go`）。`Service` 只做契约 `Validate` + 引用自洽 + 复用 `lifecycle.Service.Append`。
- **守卫调整（有意、已登记）**：`internal/lifecycle/guard_test.go` 的 `TestLifecycleAppendOnlyReachableFromHTTP` 允许文件列表从 1 个扩到 2 个（新增 `internal/model/model.go`，D-4 直接后果），并按**文件**去重（一个入口文件内可有多处 `Append`：`Retrain` / `Rollback` / `Retire`）；新增 `internal/model` 的 `TestModelLifecycleVerbsAreNotAutoInvoked` 保证这三个动词在仓内**零生产调用点**且无 ticker / timer / goroutine。
- **验收证据**（本地 PG 16，隔离库 `tellurion_strategy_m4_test`，**非部署库**）：`go build ./...` / `go vet ./...` 通过、`gofmt -l .` 无输出；`go test ./... -count=1 -p 1`（带 DSN）全绿；`internal/model` 带 DSN 2 条真库用例 PASS（无 DSN 时 SKIP）。
- **破坏验证 3 条（`%TEMP%` 副本，已逐字节还原）**：① 放开制品覆盖（删 memory 的两道重复校验）⇒ `TestModelArtifactAppendOnly` 红（`Expected error … but got nil`）；② `Retrain` 直接返回 nil（等价于删掉迁移行仍放行）⇒ `TestRetrainAndRollbackUseLifecycleEdges/再训练＝…` 红（history 0 条）；③ 关掉回退边检查（`if false && …`）⇒ `TestRetrainAndRollbackUseLifecycleEdges/回退不得跳级` 红（拿到的错误退化为 `lifecycle: transition does not satisfy the contract`，本包 `ErrIllegalEdge` 判据失守）。还原后 SHA256 与改前逐字节一致、用例复绿。
- **未做 / 未验证**：不加 HTTP 端点（消费方未到位，另立单）；`ModelEvaluation` 不落本仓（owner = orchestration）；`-race` 与 CI 未跑（本机未跑，按口径记「未跑」）；真栈 e2e 未跑。

## 2026-12-16 台账归档搬入（V43 阶段门禁单）

> 来源：2026-12-16 台账归档（docs-governance）。本批只改台账，零业务代码、零 DDL、不改 contracts；
> 以下 ✅ 条目自 `docs/TASKS.md` 逐字搬运，未改写、未重算证据，标题上方补 `<a id="STRATEGY-V2-W5-V43-STAGE-GATE">` 锚。

<a id="STRATEGY-V2-W5-V43-STAGE-GATE"></a>

### STRATEGY-V2-W5-V43-STAGE-GATE · 分级准入的策略制品腿（V2 门禁 / 晋级回退单调性） [P2] ✅ 实现（2026-12-16；真库腿 ✅ CI run 49653342110，PR #7 / merge `880ecf7`）

> 档 5（v2 门禁）· 来源：v2 实现设计 §1 `I-V43.P2/P4` + §2.2 W5 ⑥/⑨ + §3 `E-V43-1/E-V43-2` · 依赖：`I-V42.P1~P3`（路由/参数包判定口径）

> **解挂裁决（2026-12-16，按 V3 边界）**：阶段状态属于 **strategy 资产聚合**，落本仓
> `strategy.strategy_definitions.stage`；服务端从存储的当前阶段推导 `from`，**不接受调用方自报**；
> 阶段只能单调前进（回退 / 跳级一律拒绝）。取证依据：v2 实现设计 `I-V43.P4` 明写落
> `strategy:internal/asset/promotions.go`；core `internal/champion/stage_gate.go` 自述「纯判定（无 IO、
> 无状态）……写入审计、更新状态都不在这里」⇒ 证据判定归 core、阶段状态归本仓，**无需 core 先改契约**。
> 原「策略腿已并入 core `CORE-V2-GATES-UNWIRED`」只指 **V2 参数包门禁**（`EvaluateV2Gate`），与阶段登记面是两件事。

- **① 目标**：策略制品侧的分级准入——V2 参数包门禁在缺少被门禁对象时**判不可判、保持原级**，晋级/回退按阶段单调（不跳级、不借回退绕过）。
- **② 上下文（实测，2026-12-01）**：本仓无参数包本体（`STRATEGY-V2-P1D-FROZEN-V1-IDENTITY` 明写「不做参数包」，ADR-045 D8 也不进因子账本）；core 侧前置**已齐**：`internal/champion/stage_gate.go`（`dec0f0f` + 本轮五要素补记）、`pkg/router/enable.go`（`c5295c0`）；orch 证据账本已具备（`I-V43.P5` 复用）。**原台账把「V2 参数包存在」当成施工前置，与设计相反** —— 设计 `I-V43.P2` 的原话是「无参数包⇒不可判，保持原级」，即门禁**本就该在没有参数包时建成并只走不可判分支**。
- **③ 要求**：① `internal/asset/v2_gate.go` 三态（`passed` / `rejected` / `undecidable`），参数包缺失或无身份 hash ⇒ `undecidable` 并点名 `v2_parameter_pack`；身份在场但判定口径（质量/可解释/校准，`I-V42.P1~P3`）未落地 ⇒ 仍 `undecidable` 并点名 `v2_gate_criteria`；`Promote()` 只认 `passed`。**已完成（仍未接线，见 2026-12-15 复核）。** ② `promotions.go` 增阶段单调：跳级与回退绕过拒绝（`I-V43.P4`）。**已完成并接线（2026-12-16）**：规则住 `internal/asset/stage_gate.go`（阶段词表 / 顺序镜像 core `tellurion:internal/champion/stage_gate.go` 的 `stageLadder`），`PromoteOnStage` / `SetActiveOnStage` 在读改写事务里（PG 定义行 `FOR UPDATE`）从存储推导 `from` 并校验单调；HTTP `promote` body 可带 `stage` 目标。③ 证据引用沿用既有 `baseline_identity_hash`/`shadow_report_ref` 形态扩展，不另立第三本账（ADR-045 D8）。
- **④ 约束与非目标**：不在本仓造参数包；不做 V3 训练链路（`I-V43.P3` 挂起）；不改 core 冻结节（归 `I-V44.P6`/`I-V43.P6`）；V2 参数包的判定口径不在这里发明（归 `I-V42.P1~P3`），口径未落地前不返回 `passed`。
- **⑤ 验收**：`go test ./internal/asset -run TestV2GateUndecidable -count=1` PASS —— 它只证明**不可判分支**（参数包缺席、无身份 hash、身份在场但口径未落地三条都 `undecidable` 且 `Promote()==false`），**不证明判定分支**（判定分支仍未落地，见 `TestV2GateUndecidable` 注释）。P4（`I-V43.P4`）：`go test ./internal/asset -run 'TestStagePromotion|TestStageLadderFrozen|TestStageAdvance' -count=1` PASS —— 规则级五条负例 + 登记面五条判据（单调前进 / 同阶段幂等 / 回退拒绝 / 跳级拒绝 / 并发写）；`go test ./internal/httpapi -run TestPromoteStageRegistrationHTTP -count=1` PASS —— wire 层 200 / 200 幂等 / 409 `demotion_rejected` / 409 `skip_level` / 400 `invalid_stage` 与详情、列表回 `stage`；`TELLURION_CORE_REPO=<core 仓> go test ./internal/asset -run TestStageLadderMirrorsCore -count=1` PASS —— 镜像与 core `stageLadder` 逐项一致；core 源不在场时该腿显式 skip（**skip ≠ 通过**，CI 只 checkout 本仓）。真库腿：`STRATEGY_TEST_DSN=<dsn> go test ./internal/asset -run 'TestStageAdvance_PG|TestStageAdvanceConcurrent_PG' -count=1` —— 本地无库按仓内约定 SKIP 并点名 `STRATEGY_TEST_DSN`（**skip ≠ 通过**）；CI run `49653342110`（PR #7，postgres:16 service + job 级 DSN）全绿，两条 PG 用例已实跑。**E-V43-1 在本仓仍记为「不可判定」**（需要 P2 的判定分支可用 + core V1 五要素**验收证据** E-V44-1/2/3 产出 + P3 解挂）；**E-V43-2 的规则级与链路级判据均已落地**，跨仓的「阶段证据判定」仍归 core `champion.StageGate`，不在本仓声称通过。
- **⑥ 边界**：策略制品侧门禁在本仓；V1 门禁与身份冻结归 core（`I-V43.P1/P6`、`I-V44.P6`）；证据账本归 orchestration（`I-V43.P5`）。
- **状态（2026-12-16 解挂）**：本单的**阶段登记面**（`I-V43.P4` 接线）已 ✅ 实现；剩下的两条都**不在本单**：
  ① V2 参数包门禁（`EvaluateV2Gate` 接线）仍随 core 母单 `CORE-V2-GATES-UNWIRED` 挂起（等 `I-V42.P1~P3`
  判定口径 + 参数包身份生产者）；② E-V43-1 仍不可判定（缺 core V1 五要素验收证据）。本单原来的三条重开条件
  已因解挂失效：① core `stage_gate.go` 落地（已成立且本仓只做镜像）；② `v2_gate.go` 从「施工前置」改为
  「判定分支的验证前置」（仍等口径）；③ V1 五要素验收证据（仍缺，但不阻塞本仓阶段登记面）。
- **重开条件变化（2026-12-16）**：阶段登记面**不再有挂起条件**；若要**支持有据回退**（`demotion` 从拒绝改为
  放行），须另立单并先定义回退证据面（事故单 / 报告坐标的落点）——否则回退仍是 409 `demotion_rejected`。
  V2 参数包门禁的重开条件仍以 core `CORE-V2-GATES-UNWIRED` 为准。
- **最近复核（2026-12-01）**：设计原文判读 + 不可判分支落地；`E-V43-1/E-V43-2` 在本仓仍**不可判定**，不得声称通过。
- **最近复核（2026-12-15 `CORE-V2-GATES-UNWIRED`）**：`EvaluateV2Gate` 维持 **not_evaluated**（接不上，非忘记接）。两条理由：① 本门禁两条可达路径都返回 `undecidable`，接进 `Service.Promote` 会让**每次 V1（builtin/wasm）晋升**都撞「不可判 ⇒ 保持原级」，等于锁死 V1——错误接线；② V2 晋升路径不存在（`V2ParameterPackRef` 无生产者，`I-V42.P1~P3` 未落地），无可门禁对象。反证 `TestV2GateUndecidable`（`undecidable/rejected` 的 `Promote()` 恒 false）。重开条件同 ⑤/状态段：等判定口径 + 参数包身份后，在**真正的 V2 晋升点**接线并补负例。

**施工记录（2026-12-16，阶段登记面接线）**

- **改动**：`strategy.strategy_definitions` 追加 `stage TEXT NOT NULL DEFAULT 'draft'`（一条数组末尾的可重入
  `ALTER`，已落地语句一字未改）；`internal/asset` 的 `Stage` 读写（`Store.Stage` /
  `PromoteOnStage` / `SetActiveOnStage`）与 `EvaluateStageAdvance` / `planStageAdvance`
  （`stage_gate.go`）；`Service.PromoteWithStage`（`Promote` / `PromoteWithEvidence` 保持原签名、
  stage 为空时语义不变）；`ResolveResult.Stage` / `VersionView.Stage`；HTTP `promote` body 可选
  `stage` 并在响应回 `stage`；三个哨兵 `ErrInvalidStage` / `ErrStageSkipLevel` / `ErrStageDemotion`
  → 400 `invalid_stage` / 409 `skip_level` / 409 `demotion_rejected`。`go.mod` / contracts / core 未动。
- **裁决理由**：阶段是策略聚合状态（不是 artifact 行状态、也不是 core 的判定结果），按 V3 边界落
  `strategy_definitions.stage`；**`from` 一律由存储推导**，因为请求体一旦能带 `from`，调用方就能自报一次
  跳级豁免。单调性在**读改写事务内**判定（PG `SELECT ... FOR UPDATE` / Memory 单锁），拒绝时整体回滚，
  不留「artifact 已 promoted、阶段没动」。回退一律拒绝：本仓没有回退证据面（core 的 `DemotionRecord`
  落点不在本仓），放行等于给一条无据下行通道。
- **接线细节**：同一已生效字节可只推进阶段（不必重造 artifact）；`guardBaselineReplacement` 增加
  「目标即当前生效字节 ⇒ 不是替换、也不是历史断档」的短路，否则幂等重复会撞 `baseline_history_gap`。
  阶段进 resolve 详情缓存，promote 成功统一失效 latest。
- **本地证据（Go 1.26.12，无 DSN）**：`go build ./...` / `go vet ./...` 通过，`gofmt -l internal` 无输出；
  `TestStageAdvance*`（6 条内存腿）/ `TestPromoteStageRegistrationHTTP` / `TestStagePromotion` /
  `TestStageLadderFrozen` 全 PASS；`TestStageAdvance_PG` / `TestStageAdvanceConcurrent_PG` 按设计
  SKIP（信息点名 `STRATEGY_TEST_DSN is not set; skipping PostgreSQL integration tests`，**skip ≠ 通过**）。
- **破坏验证（2 条，真做真还原）**：① `EvaluateStageAdvance` 的回退拒绝短路成
  `if false && …` ⇒ `TestStageAdvanceRejectsDemotion` 红（得到 `<nil>`）、
  `TestPromoteStageRegistrationHTTP` 红（回退返回 200，body `stage=draft`）；② 去掉
  `Memory.PromoteOnStage` 的阶段写入 ⇒ `TestStageAdvanceIsMonotonic` 红
  （`draft → shadow 后阶段 = "draft"`）。两刀各自还原后复绿。
- **真库腿（本地 🔶 → CI ✅）**：两条 PG 用例（阶段列迁移、单调推进 / 幂等 / 跳级 / 回退、并发行锁）
  只在 `STRATEGY_TEST_DSN` 存在时执行；本机无库未实跑（SKIP 并点名 `STRATEGY_TEST_DSN`，skip ≠ 通过），
  已由 CI run `49653342110` 的 `postgres:16` service 实跑全绿。CI 的 DB 腿同时证明迁移可重放
  （`stage` 列 `ADD COLUMN IF NOT EXISTS` 幂等）与并发定义行锁无丢更新。
- **交付记录**：PR [#7](https://github.com/rx-dev-s/tellurion-strategy/pull/7)（merge commit `880ecf7`）——
  代码、测试与文档同一原子提交 `b56b8c1`；本行与状态头行的 CI 证据为随后一笔纯文档补记（CI 绿后订正 🔶）。
- **未做**：不接 V2 参数包门禁（仍随 core 母单）、不产 core 侧阶段证据判定、不改 `asset.Definition`
  字段集（V3 M1 钉住，阶段走 `Store.Stage` 读面）。

**交付（2026-12-15，`I-V43.P4` 纯规则）**

- **改动**：新增 `internal/asset/stage_gate.go`（阶段单调纯规则）与两份用例——`stage_gate_test.go`（`TestStagePromotion` / `TestStageLadderFrozen`）、`stage_ladder_parity_test.go`（`TestStageLadderMirrorsCore`）。无 DDL、无接口、无依赖变更（`go.mod` 未动）。
- **阶段源**：词表 / 顺序**镜像** core `tellurion:internal/champion/stage_gate.go` 的 `stageLadder`（`draft → shadow → production`）。core 的 module path 是单段 `tellurion`，本仓无法 import（单仓可自证，AGENTS §2），所以「引用」落在**源文件级比对**：`TestStageLadderMirrorsCore` 用 AST 读 core 的 `var stageLadder` 与同文件 const，逐项比名字与顺序；`TELLURION_CORE_REPO` 或邻接 checkout 都不在场时**显式 skip 并在信息里写明 skip ≠ 通过**（CI 不 checkout 其他仓）。本仓侧另有 `TestStageLadderFrozen` 钉死期望序列，防仓内被顺手重排。
- **规则**：`EvaluateStageTransition(req)` 是纯函数（无 IO、不判证据）。合法 = 相邻级（晋级下一级 / 回退上一级）；跳级、跨级回退（借回退绕过）、同阶段、未知阶段、缺 `strategy_id` 一律拒绝，`Skipped` 与 detail **逐项点名**被跳过的阶段；`invalid_request` / `invalid_stage` / `same_stage` / `skip_level` 四个拒绝码沿用 core 同一套 wire 词。
- **未接线（刻意）**：`Service.Promote` / HTTP 一行未改。本仓资产模型**没有阶段状态列**，`Promote` 也不知道「当前在哪一级」；硬接就得让调用方自报 `from`（自报即可绕过）或凭空造阶段（= 第二份阶段状态，正是 core 注释里「阶段归 strategy 登记面」要避免的）。同批**不接 V2 门禁**：`V2ParameterPackRef` 无生产者，接进去会锁死 V1 晋升（同上条 2026-12-15 复核）。接线点 = 阶段登记面出现生产者之后的真正晋级点，届时补正例 + 负例。
- **本地证据**（Go 1.26.12，无 DSN）：`go build ./...` / `go vet ./internal/asset` 通过，`gofmt -l internal/asset` 无输出；`TestStagePromotion`（8 子例）/ `TestStageLadderFrozen` / `TestStageLadderMirrorsCore`（带 `TELLURION_CORE_REPO`）全 PASS。
- **破坏验证（3 条，全部在隔离副本里做，共享工作树未改动）**：① 镜像重排（shadow / production 互换）⇒ `TestStageLadderFrozen` 红（「顺序即规则，不得重排」）；② 用一份多一级的假 core 源作 `TELLURION_CORE_REPO` ⇒ `TestStageLadderMirrorsCore` 红并列出两侧阶梯（证明该腿不是假绿）；③ 去掉晋级跳级拒绝分支 ⇒ `TestStagePromotion` 的「跳级晋级」与「只有相邻级放行」两子例红。
- **未做**：不接 V2 门禁（理由同上）、不在本仓存阶段状态、不改 core、不改 contracts、不产 E-V43-2 的链路级证据。
