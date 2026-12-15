package asset

// I-V43.P2 策略制品腿：V2 参数包门禁。
//
// 设计（`tellurion-docs:docs/design/v2-0-implementation-design.md` §1 `I-V43.P2`）
// 给这条门禁的语义只有一句：**无参数包 ⇒ 不可判，保持原级**。这不是「先空着」
// 的占位，而是一条明确要求：被门禁对象（V2 参数包）当前不存在，所以任何一次
// V2 晋升都**不可判定**，结论必须是「原级不动」—— 既不是「通过」，也不该被
// 报成「缺证据拒绝」。
//
// 三条纪律：
//
//  1. **三态**：`passed` / `rejected` / `undecidable`。`undecidable` 与
//     `rejected` 在推进语义上等价（都不晋级），但必须在报告里分开 ——
//     「没法判」不等于「判过」。
//  2. **不可判定不得长得像通过**：`Promote()` 只在 `passed` 时返回 true；
//     缺席与未定义口径一律 false。
//  3. **本仓不造参数包**（ADR-045 D8：V2 参数包不进因子账本），只消费它的
//     身份指针；参数包本体与质量/可解释/校准判定归 `I-V42.P1~P3`。

import "strings"

// V2GateDecision 是 V2 门禁的结论。
type V2GateDecision string

const (
	// V2GatePassed 允许一次 V2 晋升。当前切片**没有**任何输入能返回它：
	// 判定口径（质量/可解释/校准）随 `I-V42.P1~P3` 落地后才应出现这条路径，
	// 在那之前保持不可判比先给一个假通过安全。
	V2GatePassed V2GateDecision = "passed"
	// V2GateRejected 是判定为不合格（口径落地后才会产生）。
	V2GateRejected V2GateDecision = "rejected"
	// V2GateUndecidable 是无法判定：保持原级，不晋级。
	V2GateUndecidable V2GateDecision = "undecidable"
)

// V2ParameterPackRef 是 V2 参数包的身份指针（本体不在本仓）。
type V2ParameterPackRef struct {
	// IdentityHash 是参数包身份 hash（缺它等于没有可门禁的对象）。
	IdentityHash string
	// Ref 是参数包在证据账本里的坐标（人可读、可回溯）。
	Ref string
}

// V2GateResult 是门禁结论与理由。
type V2GateResult struct {
	// Decision 是三态结论。
	Decision V2GateDecision
	// Reasons 是逐条理由（点名缺什么 / 为什么不可判）。
	Reasons []string
}

// Promote 报告这条结论是否允许发生一次 V2 晋升。
//
// **只有 `passed` 为 true**：不可判定与拒绝都不得被调用方当成「没意见」。
func (r V2GateResult) Promote() bool { return r.Decision == V2GatePassed }

// EvaluateV2Gate 判定一次 V2 门禁（纯函数，不做 IO）。
//
// ⚠️ not_evaluated（CORE-V2-GATES-UNWIRED 裁决，2026-12-15）：本仓今天**仍无生产
// 调用方**，且属于「接不上」而非「忘了接」——
//  1. 本门禁的两条可达路径**都**返回 `undecidable`（参数包缺席 / 判定口径未落地，
//     见下）。把它接进 `Service.Promote` 只会让**每一次 V1 晋升**都撞上「不可判 ⇒
//     保持原级」，等于把 V1（builtin / wasm）也一起锁死——那是错误的接线。
//  2. V2 晋升路径本身尚不存在：`V2ParameterPackRef` 在本仓**没有任何生产者**
//     （参数包本体与质量/可解释/校准判定归 `I-V42.P1~P3`，未落地），也就没有
//     可被门禁的对象。给它接一个假参数包 = 自造对照。
//
// 因此本函数与其单测只证明「不可判分支的形状正确（永不冒充通过）」，
// **不得**作为「V2 门禁已生效」的关闭证据。反证 `TestV2GateUndecidable` 钉住
// 「undecidable / rejected 的 `Promote()` 恒为 false」。重开条件：`I-V42.P1~P3`
// 给出判定口径 + 参数包身份存在后，在**真正的 V2 晋升点**（而非 V1 promote）接线
// 并补「负例必须红」用例（见本仓 `docs/TASKS.md` 的 E2 条目）。
//
// 当前只有两条可达路径，都返回 `undecidable`：
//   - 参数包缺失 / 没有身份 hash ⇒ 点名 `v2_parameter_pack`；
//   - 参数包在场但判定口径未落地（`I-V42.P1~P3`）⇒ 点名 `v2_gate_criteria`。
//
// 两条都不晋级，也都不冒充「通过」。
func EvaluateV2Gate(pack *V2ParameterPackRef) V2GateResult {
	if pack == nil || strings.TrimSpace(pack.IdentityHash) == "" {
		return V2GateResult{
			Decision: V2GateUndecidable,
			Reasons: []string{
				"v2_parameter_pack 缺失（或被门禁对象没有身份 hash）：按设计 I-V43.P2「无参数包 ⇒ 不可判、保持原级」，本次不晋级",
			},
		}
	}
	return V2GateResult{
		Decision: V2GateUndecidable,
		Reasons: []string{
			"v2_gate_criteria 未落地（质量/可解释/校准判定归 I-V42.P1~P3）：参数包身份在场也不足以判过，保持原级",
		},
	}
}
