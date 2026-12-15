package asset

// P1D 证据门禁：promote 读冻结节（`strategy.frozen_champions`）。
//
// 设计口径（2026-12-15 用户裁决，写入 `docs/TASKS.md` 的
// `STRATEGY-V2-P1D-EVIDENCE-REGISTRATION`）：
//
//  1. **冻结节是冻结身份与证据的唯一载体**：证据字段（`evidence_id` /
//     `evidence_hash` / `review_refs` / `protocol_ref`）已经在 `frozen_champions`
//     的现有列里，本门禁**不新增列、不建第二本证据账**；
//  2. **写入面只在内部**：证据由内部端点登记（service token），public 面的
//     promote body 不接受任何自报证据（选项 A；选项 B「promote body 自证」被否）；
//  3. **三态**：`passed` / `rejected` / `not_evaluated`。只有 `passed` 允许以
//     「证据已核」的方式推进；`not_evaluated` 必须显式标成「判不了」，绝不得
//     冒充通过（`Promote()` 只对 `passed` 返回 true）；
//  4. **不锁死 V1**：策略没有活跃冻结节时是 `not_evaluated`——builtin / wasm
//     的常规晋升按既有逻辑继续可用。证据门禁只在**存在冻结节**时才有对象
//     （既不能凭空要求一份不属于本策略的证据，也不能把「没有冻结节」读成
//     「证据不合格」）。

import (
	"context"
	"fmt"
	"strings"
)

// FrozenEvidence 是 `strategy.frozen_champions` 中对 promote 有用的**只读投影**。
//
// 只带证据与身份字段，不带解冻审计：promote 不关心「这个冻结节是否被解冻」，
// 活跃与否由读面（`ActiveFreeze`）回答。
type FrozenEvidence struct {
	// FreezeID / SetHash 是冻结节身份（契约复算，读面不自造）。
	FreezeID string
	SetHash  string
	// DefinitionHash / VersionHash / ArtifactHash 是被冻结资产的三元身份。
	DefinitionHash string
	VersionHash    string
	ArtifactHash   string
	// ProtocolRef 是冻结时生效的研究协议引用。
	ProtocolRef string
	// EvidenceID / EvidenceHash 是 5+1 verdict 证据 bundle 的稳定身份与内容指纹。
	EvidenceID   string
	EvidenceHash string
	// ReviewRefs 是投资 + 技术两份复核的报告坐标（契约要求 ≥2、去重升序）。
	ReviewRefs []string
	// ApprovedBy / ApprovedAt 是人类批准人与批准时刻。
	ApprovedBy string
	ApprovedAt string
}

// FrozenEvidenceReader 是冻结节只读端口（生产实现 = `internal/registry.Service`；
// 未装配时 promote 一律 `not_evaluated`，即 V1 常规路径）。
//
// 第二个返回值 false = 该策略没有活跃冻结节（不是错误，「没有」与「读不到」
// 必须分开：后者是 error，必须 fail-closed）。
type FrozenEvidenceReader interface {
	PromotionEvidence(ctx context.Context, strategyID string) (FrozenEvidence, bool, error)
}

// EvidenceDecision 是证据门禁的结论。
type EvidenceDecision string

const (
	// EvidencePassed 表示冻结节证据在场且与 promote 目标逐项一致。
	EvidencePassed EvidenceDecision = "passed"
	// EvidenceRejected 表示有冻结节但证据缺失 / 与目标不一致：必须拒绝晋升。
	EvidenceRejected EvidenceDecision = "rejected"
	// EvidenceNotEvaluated 表示没有可判对象（无活跃冻结节）：不得冒充通过，
	// 但也不构成拒绝（V1 builtin / wasm 的常规晋升按既有逻辑继续）。
	EvidenceNotEvaluated EvidenceDecision = "not_evaluated"
)

// EvidenceGateResult 是门禁结论、逐条理由与被引用的冻结节坐标。
type EvidenceGateResult struct {
	Decision EvidenceDecision `json:"decision"`
	Reasons  []string         `json:"reasons"`
	FreezeID string           `json:"freeze_id,omitempty"`
	// EvidenceID / EvidenceHash 回显所依据的证据身份（便于运维对账）。
	EvidenceID   string `json:"evidence_id,omitempty"`
	EvidenceHash string `json:"evidence_hash,omitempty"`
	// Err 是拒绝时要包装的哨兵（`ErrEvidenceMissing` / `ErrEvidenceMismatch`）；
	// passed / not_evaluated 为 nil。不是 wire 字段。
	Err error `json:"-"`
}

// Promote 报告这条结论是否允许「以证据已核的身份」推进。
//
// **只有 `passed` 为 true**：`not_evaluated` 与 `rejected` 都不得被调用方
// 当成「没意见」或「通过」。
func (r EvidenceGateResult) Promote() bool { return r.Decision == EvidencePassed }

// EvaluatePromotionEvidence 判定一次 promote 的冻结节证据（纯函数，不做 IO）。
//
// node == nil（没有活跃冻结节）⇒ not_evaluated；有冻结节则依次判：
//   - 证据字段缺失（`evidence_id` / `evidence_hash` / `protocol_ref` /
//     `review_refs < 2`）⇒ rejected + `ErrEvidenceMissing`（fail-closed：
//     有冻结节就说明「应当有证据」，缺了不是「判不了」而是「账坏了」）；
//   - 冻结节点到的 `(version_hash, artifact_hash)` 与 promote 目标不一致
//     ⇒ rejected + `ErrEvidenceMismatch`（同一冻结身份永远只对应一份资产）；
//   - 其余 ⇒ passed。
func EvaluatePromotionEvidence(versionHash, artifactHash string, node *FrozenEvidence) EvidenceGateResult {
	if node == nil {
		return EvidenceGateResult{
			Decision: EvidenceNotEvaluated,
			Reasons: []string{
				"no_active_freeze: 本策略没有活跃冻结节，证据面判不了（V1 常规晋升按既有逻辑继续，不冒充通过）",
			},
		}
	}

	result := EvidenceGateResult{
		FreezeID:     node.FreezeID,
		EvidenceID:   node.EvidenceID,
		EvidenceHash: node.EvidenceHash,
	}
	var missing []string
	if strings.TrimSpace(node.EvidenceID) == "" {
		missing = append(missing, "evidence_id")
	}
	if strings.TrimSpace(node.EvidenceHash) == "" {
		missing = append(missing, "evidence_hash")
	}
	if strings.TrimSpace(node.ProtocolRef) == "" {
		missing = append(missing, "protocol_ref")
	}
	if len(node.ReviewRefs) < 2 {
		missing = append(missing, fmt.Sprintf("review_refs(需≥2，实为 %d)", len(node.ReviewRefs)))
	}
	if len(missing) > 0 {
		result.Decision = EvidenceRejected
		result.Err = ErrEvidenceMissing
		result.Reasons = []string{
			fmt.Sprintf("evidence_missing: 活跃冻结节 %s 缺少 %s；有冻结节就必须有证据，不得无凭证晋升",
				node.FreezeID, strings.Join(missing, ", ")),
		}
		return result
	}

	if node.VersionHash != versionHash || node.ArtifactHash != artifactHash {
		result.Decision = EvidenceRejected
		result.Err = ErrEvidenceMismatch
		result.Reasons = []string{
			fmt.Sprintf("evidence_mismatch: 冻结节 %s 的证据指向 (version=%s, artifact=%s)，promote 目标是 (version=%s, artifact=%s)",
				node.FreezeID, node.VersionHash, node.ArtifactHash, versionHash, artifactHash),
		}
		return result
	}

	result.Decision = EvidencePassed
	result.Reasons = []string{
		fmt.Sprintf("evidence_matched: 冻结节 %s 的证据（evidence_id=%s, evidence_hash=%s）覆盖 promote 目标 (version=%s, artifact=%s)",
			node.FreezeID, node.EvidenceID, node.EvidenceHash, versionHash, artifactHash),
	}
	return result
}
