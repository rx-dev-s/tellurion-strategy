package asset

// I-V43.P4 策略制品腿：晋级 / 回退的**阶段单调**（跳级与借回退绕过一律拒绝）。
//
// 为什么放在 promotions 路径：晋级与回退是同一个动作的两个方向，判据必须来自
// **同一张阶梯**。各自一套顺序 = 各自一套跳级豁免，第二个真相就是这么长出来的。
//
// 三条纪律：
//
//  1. **阶段词表与顺序的唯一真相在 core**：`tellurion:internal/champion/stage_gate.go`
//     的 `stageLadder`（`draft → shadow → production`）。本仓无法 import core
//     （core 的 module path 是单段 `tellurion`，任何仓都 require 不了），所以这里
//     的 `stageLadder` 是**镜像**而不是第二套定义：名字、数量、顺序由
//     `TestStageLadderMirrorsCore` 与 core 源文件逐项比对（core 只读）；core 增删
//     一级而本仓没跟，该腿即红。
//  2. **规则只从阶梯取相邻关系**：晋级只能「下一级」、回退只能「上一级」，
//     调用方不能传入自己的顺序（能传顺序就能自带跳级豁免）。
//  3. **拒绝要点名被跳过的阶段**：只说「不允许」等于让人自己猜；`Skipped` 与
//     detail 都逐项写出跳过了谁。
//
// 本文件是**纯规则**：无 IO、不读库、不判证据。证据（影子对照 / OOS / V1 五要素）
// 归 core `champion.StageGate`；参数包判定（I-V43.P2）归 `v2_gate.go`。
//
// **已接线（2026-12-16，STRATEGY-V2-W5-V43-STAGE-GATE）**：阶段状态住
// `strategy.strategy_definitions.stage`（本仓资产聚合），`Service.Promote` 可选带
// target stage，读改写事务内用 `EvaluateStageAdvance` 校验单调性。`from` 一律由
// 服务端从存储的当前阶段推导，**不接受调用方自报**；本仓只做登记面，按 V3 边界
// 阶段只能单调前进（回退 / 跳级一律拒绝），证据判定仍归 core。

import (
	"fmt"
	"strings"
)

// Stage 是策略制品的阶段（词表与 core `champion.Stage` 逐字一致）。
type Stage string

const (
	// StageDraft 是登记但未验证的阶段（阶梯最低级，不可再回退）。
	StageDraft Stage = "draft"
	// StageShadow 是影子运行阶段（阶梯中间级）。
	StageShadow Stage = "shadow"
	// StageProduction 是生产阶段（阶梯最高级）。
	StageProduction Stage = "production"
)

// stageLadder 是**阶段序的唯一镜像**（真相在 core `internal/champion/stage_gate.go`
// 的 `stageLadder`）。晋级与回退都从这张表取相邻关系，不另写一套顺序。
var stageLadder = []Stage{StageDraft, StageShadow, StageProduction}

// StageLadder 返回阶段序的拷贝：调用方拿到的是快照，改它改不到唯一真相。
func StageLadder() []Stage {
	out := make([]Stage, len(stageLadder))
	copy(out, stageLadder)
	return out
}

// stageRank 返回阶段在阶梯上的位置；不在词表内返回 -1。
func stageRank(stage Stage) int {
	for i, candidate := range stageLadder {
		if candidate == stage {
			return i
		}
	}
	return -1
}

// Valid 报告阶段名是否在阶梯内（空串不是合法阶段）。
func (s Stage) Valid() bool { return stageRank(s) >= 0 }

// stageAt 返回阶梯上第 rank 级；越界 ok=false（不返回零值冒充合法阶段）。
func stageAt(rank int) (Stage, bool) {
	if rank < 0 || rank >= len(stageLadder) {
		return "", false
	}
	return stageLadder[rank], true
}

// stageVocabulary 把阶梯渲染成点名串（错误信息用：合法值本身就来自阶梯）。
func stageVocabulary() string {
	names := make([]string, len(stageLadder))
	for i, stage := range stageLadder {
		names[i] = string(stage)
	}
	return strings.Join(names, " / ")
}

// StageDirection 是本次迁移的方向（取值与 core `champion.StageDirection` 一致）。
type StageDirection string

const (
	// StageDirectionPromote 是晋级（向阶梯上方一级）。
	StageDirectionPromote StageDirection = "promote"
	// StageDirectionDemote 是回退（向阶梯下方一级）。
	StageDirectionDemote StageDirection = "demote"
	// StageDirectionNone 是既不晋级也不回退（非法请求或被拒绝）。
	StageDirectionNone StageDirection = "none"
)

// 拒绝码：调用方按 code 分支，人读 detail（取值与 core 同一套 wire 词，
// 不另造拼写）。
const (
	// StageRejectInvalidRequest 是请求形状不合法（缺策略身份）。
	StageRejectInvalidRequest = "invalid_request"
	// StageRejectInvalidStage 是阶段名不在阶梯内。
	StageRejectInvalidStage = "invalid_stage"
	// StageRejectSameStage 是首末阶段相同（没有迁移可判）。
	StageRejectSameStage = "same_stage"
	// StageRejectSkipLevel 是跳级（晋级跨多级，或借回退绕过中间阶段）。
	StageRejectSkipLevel = "skip_level"
	// StageRejectDemotion 是回退（本仓登记面只允许单调前进；core 的证据化回退
	// 不在这里——本仓没有回退证据面，放行等于给了一条无据的下行通道）。
	StageRejectDemotion = "demotion_rejected"
)

// StageRejection 是一条拒绝理由（机器可判的 code + 人可读的 detail）。
type StageRejection struct {
	Code   string
	Detail string
}

// StageTransitionRequest 是一次阶段迁移的输入（只判单调，不判证据）。
type StageTransitionRequest struct {
	// StrategyID 是被迁移的策略身份。
	StrategyID string
	// From / To 是迁移的首末阶段。
	From Stage
	To   Stage
}

// StageTransitionDecision 是阶段单调规则的结论。
type StageTransitionDecision struct {
	// Allowed 报告本次迁移在**单调性**上是否放行（不含证据判定）。
	Allowed bool
	// From / To / Direction 是本次迁移的形状。
	From      Stage
	To        Stage
	Direction StageDirection
	// Skipped 是本次迁移跨过的中间阶段（空 = 逐级）。
	Skipped []Stage
	// Rejections 是拒绝理由（一次列全，不早退）。
	Rejections []StageRejection
}

// SkippedStages 返回被跳过阶段的字符串形式（便于日志与对外回显）。
func (d StageTransitionDecision) SkippedStages() []string {
	out := make([]string, len(d.Skipped))
	for i, stage := range d.Skipped {
		out[i] = string(stage)
	}
	return out
}

// EvaluateStageTransition 判定一次阶段迁移是否逐级（纯函数，不做 IO）。
//
// 判定顺序是刻意的：先查形状与阶梯，再判方向与相邻——跳级必须在任何证据
// 判定之前被拦下，否则一条跳级请求可能因为「证据齐全」被误放行。
func EvaluateStageTransition(req StageTransitionRequest) StageTransitionDecision {
	decision := StageTransitionDecision{
		From:      req.From,
		To:        req.To,
		Direction: StageDirectionNone,
	}

	if strings.TrimSpace(req.StrategyID) == "" {
		decision.reject(StageRejectInvalidRequest, "缺少策略身份 strategy_id：没有对象的阶段迁移不可判定")
	}
	if stageRank(req.From) < 0 {
		decision.reject(StageRejectInvalidStage,
			fmt.Sprintf("阶段 %q 不在阶段表内（合法值：%s）", req.From, stageVocabulary()))
	}
	if stageRank(req.To) < 0 {
		decision.reject(StageRejectInvalidStage,
			fmt.Sprintf("阶段 %q 不在阶段表内（合法值：%s）", req.To, stageVocabulary()))
	}
	if len(decision.Rejections) > 0 {
		return decision
	}
	if req.From == req.To {
		decision.reject(StageRejectSameStage, fmt.Sprintf("首末阶段都是 %s：没有迁移可判定", req.From))
		return decision
	}

	fromRank := stageRank(req.From)
	toRank := stageRank(req.To)

	if toRank > fromRank {
		decision.Direction = StageDirectionPromote
		if toRank != fromRank+1 {
			decision.Skipped = intermediateStages(fromRank, toRank)
			decision.reject(StageRejectSkipLevel, fmt.Sprintf(
				"从 %s 晋级到 %s 跳过了 %s：晋级只能逐级（每一级都要有自己的证据）",
				req.From, req.To, joinStages(decision.Skipped)))
			return decision
		}
		decision.Allowed = true
		return decision
	}

	decision.Direction = StageDirectionDemote
	if fromRank != toRank+1 {
		decision.Skipped = intermediateStages(fromRank, toRank)
		next, _ := stageAt(fromRank - 1)
		decision.reject(StageRejectSkipLevel, fmt.Sprintf(
			"从 %s 回退到 %s 跳过了 %s：借回退绕过中间阶段不被允许（先退到 %s）",
			req.From, req.To, joinStages(decision.Skipped), next))
		return decision
	}
	decision.Allowed = true
	return decision
}

// reject 追加一条拒绝理由并把 Allowed 置否。
func (d *StageTransitionDecision) reject(code, detail string) {
	d.Allowed = false
	d.Rejections = append(d.Rejections, StageRejection{Code: code, Detail: detail})
}

// EvaluateStageAdvance 是**本仓登记面**的阶段策略：在单调性之上再禁回退。
//
// 与 core `champion.StageGate` 的差异是刻意的：core 允许携带 `DemotionRecord`
// 的有据回退，本仓资产聚合没有回退证据面（没有事故单 / 报告坐标的落点），按 V3
// 边界「阶段只能单调前进」把回退一律拒绝——放行一条无据下行通道比拒绝更糟。
// 逐级晋级仍走 `EvaluateStageTransition` 的相邻关系，不另写一套顺序。
func EvaluateStageAdvance(req StageTransitionRequest) StageTransitionDecision {
	decision := EvaluateStageTransition(req)
	if decision.Allowed && decision.Direction == StageDirectionDemote {
		decision.reject(StageRejectDemotion, fmt.Sprintf(
			"从 %s 回退到 %s：本仓阶段只允许单调前进（回退须另立单并带证据）", req.From, req.To))
	}
	return decision
}

// planStageAdvance 把「当前阶段 + 目标阶段」收成一个写入计划（在事务内调用）。
//
// target 为空 = 不推进（既有 promote 调用方不带阶段，语义一字不变）；target 等于
// 当前阶段 = 幂等（不写阶段）；其余必须逐级前进，回退 / 跳级 / 未知阶段一律报错。
// from 只由调用方从**存储的当前阶段**传入，请求体里没有 from 可填。
func planStageAdvance(strategyID string, current, target Stage) (Stage, bool, error) {
	if target == "" {
		return current, false, nil
	}
	if target == current {
		return current, false, nil
	}
	decision := EvaluateStageAdvance(StageTransitionRequest{StrategyID: strategyID, From: current, To: target})
	if !decision.Allowed {
		return "", false, stageAdvanceError(decision)
	}
	return decision.To, true, nil
}

// stageAdvanceError 把拒绝结论收成哨兵错误（HTTP 层按哨兵分 400 / 409）。
func stageAdvanceError(decision StageTransitionDecision) error {
	for _, rejection := range decision.Rejections {
		switch rejection.Code {
		case StageRejectInvalidStage:
			return fmt.Errorf("%w: %s", ErrInvalidStage, rejection.Detail)
		case StageRejectSkipLevel:
			return fmt.Errorf("%w: %s", ErrStageSkipLevel, rejection.Detail)
		case StageRejectDemotion:
			return fmt.Errorf("%w: %s", ErrStageDemotion, rejection.Detail)
		}
	}
	if len(decision.Rejections) > 0 {
		return fmt.Errorf("%w: %s", ErrInvalidStage, decision.Rejections[0].Detail)
	}
	return fmt.Errorf("%w: stage transition was rejected", ErrInvalidStage)
}

// intermediateStages 返回从 fromRank 跨到 toRank 时被跳过的中间阶段。
//
// 方向无关（晋级取升序、回退取降序），两端都不含：被跳过的只是**中间**那几级。
func intermediateStages(fromRank, toRank int) []Stage {
	out := make([]Stage, 0, absInt(toRank-fromRank))
	if toRank > fromRank {
		for rank := fromRank + 1; rank < toRank; rank++ {
			stage, ok := stageAt(rank)
			if !ok {
				continue
			}
			out = append(out, stage)
		}
		return out
	}
	for rank := fromRank - 1; rank > toRank; rank-- {
		stage, ok := stageAt(rank)
		if !ok {
			continue
		}
		out = append(out, stage)
	}
	return out
}

// joinStages 把阶段切片渲染成点名串。
func joinStages(stages []Stage) string {
	names := make([]string, len(stages))
	for i, stage := range stages {
		names[i] = string(stage)
	}
	return strings.Join(names, " / ")
}

// absInt 返回整数绝对值（只用于容量估算）。
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
