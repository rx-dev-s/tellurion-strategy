package asset

import (
	"context"
	"errors"
	"strings"
	"testing"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
)

// fakeEvidenceReader 是 `FrozenEvidenceReader` 的测试替身：node == nil 表示
// 该策略没有活跃冻结节；err 用来验证「读不到 ≠ 没证据」必须 fail-closed。
type fakeEvidenceReader struct {
	node  *FrozenEvidence
	err   error
	calls int
}

func (f *fakeEvidenceReader) PromotionEvidence(context.Context, string) (FrozenEvidence, bool, error) {
	f.calls++
	if f.err != nil {
		return FrozenEvidence{}, false, f.err
	}
	if f.node == nil {
		return FrozenEvidence{}, false, nil
	}
	return *f.node, true, nil
}

func frozenEvidenceFor(versionHash, artifactHash string) *FrozenEvidence {
	return &FrozenEvidence{
		FreezeID:       strings.Repeat("f", 32),
		SetHash:        strings.Repeat("e", 64),
		DefinitionHash: strings.Repeat("d", 64),
		VersionHash:    versionHash,
		ArtifactHash:   artifactHash,
		ProtocolRef:    "orchestration.research/protocol/p1d/v1",
		EvidenceID:     strings.Repeat("b", 32),
		EvidenceHash:   strings.Repeat("a", 64),
		ReviewRefs:     []string{"report://analytics/p1/investment#1", "report://analytics/p1/technical#1"},
		ApprovedBy:     "dave.approver",
		ApprovedAt:     "2026-12-15T12:00:00Z",
	}
}

// TestEvaluatePromotionEvidence 钉住三态语义：只有 passed 允许「证据已核」推进；
// not_evaluated 不得冒充通过；缺证据 / 不匹配是两个不同的拒绝码。
func TestEvaluatePromotionEvidence(t *testing.T) {
	version := strings.Repeat("1", 64)
	artifact := strings.Repeat("2", 64)

	t.Run("无活跃冻结节 = not_evaluated，不冒充通过", func(t *testing.T) {
		result := EvaluatePromotionEvidence(version, artifact, nil)
		if result.Decision != EvidenceNotEvaluated {
			t.Fatalf("decision = %s, want not_evaluated", result.Decision)
		}
		if result.Promote() {
			t.Fatal("not_evaluated must not report as a pass")
		}
		if result.Err != nil {
			t.Fatalf("not_evaluated must not carry a rejection sentinel: %v", result.Err)
		}
	})

	t.Run("证据缺失 = rejected / evidence_missing", func(t *testing.T) {
		node := frozenEvidenceFor(version, artifact)
		node.EvidenceID = ""
		node.ReviewRefs = node.ReviewRefs[:1]
		result := EvaluatePromotionEvidence(version, artifact, node)
		if result.Decision != EvidenceRejected || !errors.Is(result.Err, ErrEvidenceMissing) {
			t.Fatalf("result = %+v, want rejected/evidence_missing", result)
		}
		if result.Promote() {
			t.Fatal("rejected must not report as a pass")
		}
		joined := strings.Join(result.Reasons, ";")
		for _, field := range []string{"evidence_id", "review_refs"} {
			if !strings.Contains(joined, field) {
				t.Fatalf("reasons %q must name the missing field %q", joined, field)
			}
		}
	})

	t.Run("证据与目标不一致 = rejected / evidence_mismatch", func(t *testing.T) {
		node := frozenEvidenceFor(version, artifact)
		result := EvaluatePromotionEvidence(strings.Repeat("3", 64), artifact, node)
		if result.Decision != EvidenceRejected || !errors.Is(result.Err, ErrEvidenceMismatch) {
			t.Fatalf("result = %+v, want rejected/evidence_mismatch", result)
		}
		if result.Promote() {
			t.Fatal("mismatched evidence must not report as a pass")
		}
		if !strings.Contains(result.Reasons[0], node.VersionHash) {
			t.Fatalf("reason must name the frozen version, got %q", result.Reasons[0])
		}
	})

	t.Run("证据与目标一致 = passed", func(t *testing.T) {
		result := EvaluatePromotionEvidence(version, artifact, frozenEvidenceFor(version, artifact))
		if result.Decision != EvidencePassed {
			t.Fatalf("decision = %s, want passed", result.Decision)
		}
		if !result.Promote() {
			t.Fatal("passed must report as a pass")
		}
		if result.FreezeID == "" || result.EvidenceID == "" {
			t.Fatalf("passed result must echo the freeze coordinates: %+v", result)
		}
	})
}

// TestPromoteReadsFrozenEvidence 在服务层验证接线：缺证据 / 不匹配必须拒绝且
// 不写 active 指针；没有冻结节时 not_evaluated 但不阻断既有 V1 路径。
func TestPromoteReadsFrozenEvidence(t *testing.T) {
	ctx := context.Background()

	t.Run("缺证据拒绝且不推进", func(t *testing.T) {
		svc, store, def := validatedWasmHarness(t)
		reader := &fakeEvidenceReader{node: frozenEvidenceFor("", "")}
		reader.node.EvidenceHash = ""
		svc.WithFrozenEvidence(reader)

		version, _ := validatedWasmVersion(t, svc, def.ID, "package strategy v3")
		result, err := promoteWithEvidence(svc, def.ID, version.VersionHash)
		if !errors.Is(err, ErrEvidenceMissing) {
			t.Fatalf("err = %v, want ErrEvidenceMissing", err)
		}
		if result.Decision != EvidenceRejected || result.Promote() {
			t.Fatalf("result = %+v, want rejected", result)
		}
		stored, err := store.GetDefinition(ctx, def.ID)
		if err != nil {
			t.Fatal(err)
		}
		if stored.ActiveVersionHash != "" || stored.ActiveArtifactHash != "" {
			t.Fatalf("rejected promote must not move the active pointer: %+v", stored)
		}
	})

	t.Run("证据不匹配拒绝", func(t *testing.T) {
		svc, _, def := validatedWasmHarness(t)
		svc.WithFrozenEvidence(&fakeEvidenceReader{node: frozenEvidenceFor(strings.Repeat("9", 64), strings.Repeat("8", 64))})
		version, _ := validatedWasmVersion(t, svc, def.ID, "package strategy v3")

		result, err := promoteWithEvidence(svc, def.ID, version.VersionHash)
		if !errors.Is(err, ErrEvidenceMismatch) {
			t.Fatalf("err = %v, want ErrEvidenceMismatch", err)
		}
		if result.Decision != EvidenceRejected {
			t.Fatalf("decision = %s, want rejected", result.Decision)
		}
	})

	t.Run("证据匹配通过", func(t *testing.T) {
		svc, _, def := validatedWasmHarness(t)
		version, hash := validatedWasmVersion(t, svc, def.ID, "package strategy v3")
		svc.WithFrozenEvidence(&fakeEvidenceReader{node: frozenEvidenceFor(version.VersionHash, hash)})

		result, err := promoteWithEvidence(svc, def.ID, version.VersionHash)
		if err != nil {
			t.Fatalf("PromoteWithEvidence: %v", err)
		}
		if result.Decision != EvidencePassed || !result.Promote() {
			t.Fatalf("result = %+v, want passed", result)
		}
	})

	t.Run("无冻结节 not_evaluated 但按既有逻辑推进", func(t *testing.T) {
		svc, store, def := validatedWasmHarness(t)
		svc.WithFrozenEvidence(&fakeEvidenceReader{})
		version, _ := validatedWasmVersion(t, svc, def.ID, "package strategy v3")

		result, err := promoteWithEvidence(svc, def.ID, version.VersionHash)
		if err != nil {
			t.Fatalf("not_evaluated must not block the V1 path: %v", err)
		}
		if result.Decision != EvidenceNotEvaluated || result.Promote() {
			t.Fatalf("result = %+v, want not_evaluated", result)
		}
		stored, err := store.GetDefinition(ctx, def.ID)
		if err != nil {
			t.Fatal(err)
		}
		if stored.ActiveVersionHash != version.VersionHash {
			t.Fatalf("active version = %q, want %q", stored.ActiveVersionHash, version.VersionHash)
		}
	})

	t.Run("读面报错 fail-closed", func(t *testing.T) {
		svc, _, def := validatedWasmHarness(t)
		boom := errors.New("frozen store is down")
		svc.WithFrozenEvidence(&fakeEvidenceReader{err: boom})
		version, _ := validatedWasmVersion(t, svc, def.ID, "package strategy v3")

		if _, err := promoteWithEvidence(svc, def.ID, version.VersionHash); !errors.Is(err, boom) {
			t.Fatalf("err = %v, want the reader error (读不到 ≠ 没证据)", err)
		}
	})

	t.Run("builtin 不被锁死", func(t *testing.T) {
		svc, _ := newHarness(t, nil)
		if _, err := svc.RegisterBuiltins(ctx); err != nil {
			t.Fatal(err)
		}
		// builtin 不可能有冻结节（契约要求 artifact_hash 是 64 hex，builtin 的
		// active_artifact_hash 恒为空），所以读面只可能回「没有活跃冻结节」。
		// 此时结论必须是 not_evaluated，且 V1 builtin 晋升按既有逻辑成功。
		svc.WithFrozenEvidence(&fakeEvidenceReader{})
		human, err := svc.PutSource(ctx, "momentum", "momentum@builtin (p1d)")
		if err != nil {
			t.Fatal(err)
		}
		def, err := svc.store.GetDefinition(ctx, "momentum")
		if err != nil {
			t.Fatal(err)
		}
		if _, result, err := svc.PromoteWithEvidence(ctx, "momentum", human.VersionHash, "",
			comparison("momentum", def.ActiveVersionHash, "", human.VersionHash, "")); err != nil {
			t.Fatalf("builtin promotion must stay available: %v", err)
		} else if result.Decision != EvidenceNotEvaluated {
			t.Fatalf("decision = %s, want not_evaluated", result.Decision)
		}
	})
}

// validatedWasmHarness 造一个 wasm 定义（尚未上传版本），供证据门禁用例使用。
func validatedWasmHarness(t *testing.T) (*Service, *Memory, Definition) {
	t.Helper()
	svc, store := newHarness(t, nil)
	def := mustCreateWasm(t, svc, "on_bar/2", contracts.ScopeMarket)
	return svc, store, def
}

// promoteWithEvidence 调 PromoteWithEvidence 并只回传门禁结论（错误原样回）。
func promoteWithEvidence(svc *Service, id, versionHash string) (EvidenceGateResult, error) {
	_, result, err := svc.PromoteWithEvidence(context.Background(), id, versionHash, "", nil)
	return result, err
}
