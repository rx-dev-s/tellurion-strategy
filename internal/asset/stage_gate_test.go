package asset

// I-V43.P4 的验收判据（E-V43-2 的规则级腿）：阶段单调**只**判「逐级」，
// 三条负例（跳级 / 借回退绕过 / 同阶段）与两条正例（逐级晋级 / 逐级回退）
// 都必须在场。用例名 `TestStagePromotion` 与 docs/TASKS.md、docs/ARCHITECTURE.md
// §9.1 的指向一致。

import (
	"strings"
	"testing"
)

// TestStagePromotion 钉住 P4 纯规则的四类结论。
func TestStagePromotion(t *testing.T) {
	t.Run("合法逐级：阶梯上每一对相邻阶段双向都放行", func(t *testing.T) {
		ladder := StageLadder()
		if len(ladder) < 2 {
			t.Fatalf("阶段阶梯只有 %d 级，无法验证相邻关系", len(ladder))
		}
		for i := 0; i+1 < len(ladder); i++ {
			lower, upper := ladder[i], ladder[i+1]

			up := EvaluateStageTransition(StageTransitionRequest{StrategyID: "st_1", From: lower, To: upper})
			if !up.Allowed {
				t.Fatalf("%s → %s 是逐级晋级，应放行，实际拒绝：%+v", lower, upper, up.Rejections)
			}
			if up.Direction != StageDirectionPromote {
				t.Fatalf("%s → %s 方向应为 promote，实际 %q", lower, upper, up.Direction)
			}
			if len(up.Skipped) != 0 {
				t.Fatalf("%s → %s 是相邻级，不应有被跳过的阶段，实际 %v", lower, upper, up.SkippedStages())
			}

			down := EvaluateStageTransition(StageTransitionRequest{StrategyID: "st_1", From: upper, To: lower})
			if !down.Allowed {
				t.Fatalf("%s → %s 是逐级回退，应放行，实际拒绝：%+v", upper, lower, down.Rejections)
			}
			if down.Direction != StageDirectionDemote {
				t.Fatalf("%s → %s 方向应为 demote，实际 %q", upper, lower, down.Direction)
			}
			if len(down.Skipped) != 0 {
				t.Fatalf("%s → %s 是相邻级，不应有被跳过的阶段，实际 %v", upper, lower, down.SkippedStages())
			}
		}
	})

	t.Run("跳级晋级：拒绝并点名被跳过的阶段", func(t *testing.T) {
		decision := EvaluateStageTransition(StageTransitionRequest{
			StrategyID: "st_1",
			From:       StageDraft,
			To:         StageProduction,
		})
		if decision.Allowed {
			t.Fatal("draft → production 是跳级，必须拒绝")
		}
		if decision.Direction != StageDirectionPromote {
			t.Fatalf("方向应为 promote，实际 %q", decision.Direction)
		}
		assertRejectedWithSkip(t, decision, []Stage{StageShadow}, "shadow")
		if !strings.Contains(detailOf(decision, StageRejectSkipLevel), "晋级只能逐级") {
			t.Fatalf("detail 应说明晋级只能逐级，实际 %q", detailOf(decision, StageRejectSkipLevel))
		}
	})

	t.Run("借回退绕过：跨级回退同样拒绝并点名被跳过的阶段", func(t *testing.T) {
		decision := EvaluateStageTransition(StageTransitionRequest{
			StrategyID: "st_1",
			From:       StageProduction,
			To:         StageDraft,
		})
		if decision.Allowed {
			t.Fatal("production → draft 是借回退绕过 shadow，必须拒绝")
		}
		if decision.Direction != StageDirectionDemote {
			t.Fatalf("方向应为 demote，实际 %q", decision.Direction)
		}
		assertRejectedWithSkip(t, decision, []Stage{StageShadow}, "shadow")
		detail := detailOf(decision, StageRejectSkipLevel)
		if !strings.Contains(detail, "绕过") {
			t.Fatalf("detail 应点明「借回退绕过」，实际 %q", detail)
		}
		if !strings.Contains(detail, string(StageShadow)) {
			t.Fatalf("detail 应点名先退到 shadow，实际 %q", detail)
		}
	})

	t.Run("同阶段：没有迁移可判", func(t *testing.T) {
		decision := EvaluateStageTransition(StageTransitionRequest{
			StrategyID: "st_1",
			From:       StageShadow,
			To:         StageShadow,
		})
		if decision.Allowed {
			t.Fatal("首末阶段相同不应放行")
		}
		if len(decision.Rejections) != 1 || decision.Rejections[0].Code != StageRejectSameStage {
			t.Fatalf("期望单条 %s，实际 %+v", StageRejectSameStage, decision.Rejections)
		}
		if decision.Direction != StageDirectionNone {
			t.Fatalf("同阶段方向应为 none，实际 %q", decision.Direction)
		}
	})

	t.Run("未知阶段：拒绝且合法值取自阶梯", func(t *testing.T) {
		for _, req := range []StageTransitionRequest{
			{StrategyID: "st_1", From: Stage("staging"), To: StageProduction},
			{StrategyID: "st_1", From: StageDraft, To: Stage("prod")},
		} {
			decision := EvaluateStageTransition(req)
			if decision.Allowed {
				t.Fatalf("%q → %q 不在阶梯内，不应放行", req.From, req.To)
			}
			if len(decision.Rejections) != 1 || decision.Rejections[0].Code != StageRejectInvalidStage {
				t.Fatalf("期望单条 %s，实际 %+v", StageRejectInvalidStage, decision.Rejections)
			}
			if !strings.Contains(decision.Rejections[0].Detail, stageVocabulary()) {
				t.Fatalf("detail 应列出阶梯合法值 %q，实际 %q", stageVocabulary(), decision.Rejections[0].Detail)
			}
		}
	})

	t.Run("缺策略身份：不可判定", func(t *testing.T) {
		decision := EvaluateStageTransition(StageTransitionRequest{From: StageDraft, To: StageShadow})
		if decision.Allowed {
			t.Fatal("没有策略身份的迁移不应放行")
		}
		if len(decision.Rejections) != 1 || decision.Rejections[0].Code != StageRejectInvalidRequest {
			t.Fatalf("期望单条 %s，实际 %+v", StageRejectInvalidRequest, decision.Rejections)
		}
	})

	t.Run("阶梯是镜像：全量组合里只有相邻级放行", func(t *testing.T) {
		ladder := StageLadder()
		for _, from := range ladder {
			for _, to := range ladder {
				decision := EvaluateStageTransition(StageTransitionRequest{StrategyID: "st_1", From: from, To: to})
				adjacent := absInt(stageRank(to)-stageRank(from)) == 1
				if decision.Allowed != adjacent {
					t.Fatalf("%s → %s：allowed=%v，期望 %v（只有相邻级可迁移）", from, to, decision.Allowed, adjacent)
				}
				if !adjacent && len(decision.Rejections) == 0 {
					t.Fatalf("%s → %s 被拒绝但没有理由", from, to)
				}
			}
		}
	})

	t.Run("阶段序只读：改动返回值不影响唯一真相", func(t *testing.T) {
		before := StageLadder()
		mutated := StageLadder()
		mutated[0] = Stage("tampered")
		after := StageLadder()
		if after[0] != before[0] {
			t.Fatalf("StageLadder 返回了内部切片：改返回值改到了唯一真相（%q → %q）", before[0], after[0])
		}
	})
}

// TestStageLadderFrozen 把镜像的**期望内容**钉死：既防止本仓内部被顺手重排
// （重排 = 换一套晋级顺序），也让「core 变了而本仓没跟」在本仓侧先红一次。
// 与 core 源文件的逐项比对在 TestStageLadderMirrorsCore。
func TestStageLadderFrozen(t *testing.T) {
	want := []Stage{StageDraft, StageShadow, StageProduction}
	got := StageLadder()
	if len(got) != len(want) {
		t.Fatalf("阶段阶梯应为 %d 级（%s），实际 %d 级（%v）", len(want), joinStages(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("阶段阶梯第 %d 级应为 %q，实际 %q（顺序即规则，不得重排）", i, want[i], got[i])
		}
	}
}

// assertRejectedWithSkip 断言决策被 `skip_level` 拒绝，且点到名的被跳过阶段
// 与期望逐项一致（顺序也一致）。
func assertRejectedWithSkip(t *testing.T, decision StageTransitionDecision, wantSkipped []Stage, wantNamed string) {
	t.Helper()
	if len(decision.Rejections) != 1 || decision.Rejections[0].Code != StageRejectSkipLevel {
		t.Fatalf("期望单条 %s，实际 %+v", StageRejectSkipLevel, decision.Rejections)
	}
	got := decision.Skipped
	if len(got) != len(wantSkipped) {
		t.Fatalf("被跳过的阶段应为 %v，实际 %v", wantSkipped, got)
	}
	for i := range wantSkipped {
		if got[i] != wantSkipped[i] {
			t.Fatalf("被跳过的阶段第 %d 项应为 %q，实际 %q", i, wantSkipped[i], got[i])
		}
	}
	if !strings.Contains(detailOf(decision, StageRejectSkipLevel), wantNamed) {
		t.Fatalf("detail 应点名 %q，实际 %q", wantNamed, detailOf(decision, StageRejectSkipLevel))
	}
	// 字符串视图也要与结构一致：对外回显 / 日志用的是它。
	names := decision.SkippedStages()
	if len(names) != len(wantSkipped) {
		t.Fatalf("SkippedStages 应返回 %d 项，实际 %v", len(wantSkipped), names)
	}
	for i := range wantSkipped {
		if names[i] != string(wantSkipped[i]) {
			t.Fatalf("SkippedStages 第 %d 项应为 %q，实际 %q", i, wantSkipped[i], names[i])
		}
	}
}

// detailOf 返回指定拒绝码的 detail（没有该码返回空串）。
func detailOf(decision StageTransitionDecision, code string) string {
	for _, rejection := range decision.Rejections {
		if rejection.Code == code {
			return rejection.Detail
		}
	}
	return ""
}
