package asset

// I-V43.P4 的阶段登记面（2026-12-16，STRATEGY-V2-W5-V43-STAGE-GATE）：
// 阶段状态住 strategy_definitions.stage，Promote 可选带 target，服务端从存储的
// 当前阶段推导 from，读改写事务内只允许单调前进。
//
// 五条判据：单调前进 / 同阶段重复幂等 / 回退拒绝 / 跳级拒绝 / 并发写。
// 真库腿（TestStageAdvance_PG / TestStageAdvanceConcurrent_PG）在无
// STRATEGY_TEST_DSN 时按仓内约定 SKIP 并点名——skip ≠ 通过。

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
)

// stageHarness 造一个 wasm 定义 + 已 validate 的 artifact（阶段仍是 draft）。
func stageHarness(t *testing.T) (*Service, *Memory, Definition, Version, Artifact) {
	t.Helper()
	ctx := context.Background()
	svc, store := newHarness(t, nil)
	def := mustCreateWasm(t, svc, "on_bar/2", contracts.ScopeMarket)
	v := mustPutSource(t, svc, def.ID, "package strategy // stage")
	raw := wasmWithImports("env.get_bar2")
	a, err := svc.RegisterArtifact(ctx, Artifact{
		StrategyID: def.ID, VersionHash: v.VersionHash, ArtifactHash: ArtifactHash(raw),
		Carrier: CarrierWASM, ABIVersion: "on_bar/2", Toolchain: "tc",
		SizeBytes: int64(len(raw)), MemoryLimitBytes: 64 << 20, Status: StatusBuilt,
		Storage: StorageInline, Bytes: raw,
	})
	if err != nil {
		t.Fatalf("RegisterArtifact: %v", err)
	}
	if _, err := svc.ValidateVersion(ctx, def.ID, v.VersionHash, ""); err != nil {
		t.Fatalf("ValidateVersion: %v", err)
	}
	return svc, store, def, v, a
}

func TestStageAdvanceIsMonotonic(t *testing.T) {
	ctx := context.Background()
	svc, store, def, v, a := stageHarness(t)

	stage, err := store.Stage(ctx, def.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stage != StageDraft {
		t.Fatalf("新定义阶段 = %q，期望初始阶段 %q", stage, StageDraft)
	}
	if _, err := svc.Promote(ctx, def.ID, v.VersionHash, "", nil); err != nil {
		t.Fatalf("不带 stage 的 promote（既有语义）: %v", err)
	}
	stage, err = store.Stage(ctx, def.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stage != StageDraft {
		t.Fatalf("不带 stage 的 promote 推进了阶段：%q", stage)
	}

	promoted, _, stage, err := svc.PromoteWithStage(ctx, def.ID, v.VersionHash, "", nil, StageShadow)
	if err != nil {
		t.Fatalf("draft → shadow: %v", err)
	}
	if stage != StageShadow {
		t.Fatalf("draft → shadow 后阶段 = %q", stage)
	}
	if promoted.Status != StatusPromoted {
		t.Fatalf("promote 视图 status = %q", promoted.Status)
	}

	// 详情读面（resolve latest）与列表读面都回当前阶段。
	resolved, err := svc.Resolve(ctx, def.ID, "latest")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Stage != StageShadow || resolved.Status != StatusPromoted {
		t.Fatalf("resolve = %+v，期望 stage=shadow status=promoted", resolved)
	}
	views, err := svc.ListVersions(ctx, def.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(views) == 0 || views[0].Stage != StageShadow {
		t.Fatalf("版本列表 stage = %+v，期望 shadow", views)
	}

	// 同一已生效字节只推进阶段：不要求重造 artifact，也不重复写 compile_log。
	if _, _, stage, err = svc.PromoteWithStage(ctx, def.ID, v.VersionHash, "", nil, StageProduction); err != nil {
		t.Fatalf("shadow → production: %v", err)
	}
	if stage != StageProduction {
		t.Fatalf("shadow → production 后阶段 = %q", stage)
	}
	got, err := store.GetArtifact(ctx, def.ID, a.ArtifactHash)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != StatusPromoted || strings.Count(got.CompileLog, "promoted") != 1 {
		t.Fatalf("阶段推进不应重复写 artifact：status=%q log=%q", got.Status, got.CompileLog)
	}
}

func TestStageAdvanceSameStageIsIdempotent(t *testing.T) {
	ctx := context.Background()
	svc, store, def, v, _ := stageHarness(t)

	if _, _, stage, err := svc.PromoteWithStage(ctx, def.ID, v.VersionHash, "", nil, StageShadow); err != nil || stage != StageShadow {
		t.Fatalf("首次 shadow: stage=%q err=%v", stage, err)
	}
	for i := 0; i < 2; i++ {
		if _, _, stage, err := svc.PromoteWithStage(ctx, def.ID, v.VersionHash, "", nil, StageShadow); err != nil {
			t.Fatalf("第 %d 次重复同阶段应幂等，得到 %v", i+2, err)
		} else if stage != StageShadow {
			t.Fatalf("幂等重复后阶段 = %q", stage)
		}
	}
	if stage, _ := store.Stage(ctx, def.ID); stage != StageShadow {
		t.Fatalf("幂等重复改动了阶段：%q", stage)
	}
}

func TestStageAdvanceRejectsDemotion(t *testing.T) {
	ctx := context.Background()
	svc, store, def, v, a := stageHarness(t)

	if _, _, _, err := svc.PromoteWithStage(ctx, def.ID, v.VersionHash, "", nil, StageShadow); err != nil {
		t.Fatal(err)
	}
	_, _, _, err := svc.PromoteWithStage(ctx, def.ID, v.VersionHash, "", nil, StageDraft)
	if !errors.Is(err, ErrStageDemotion) {
		t.Fatalf("shadow → draft 应拒绝回退，得到 %v", err)
	}
	if stage, _ := store.Stage(ctx, def.ID); stage != StageShadow {
		t.Fatalf("拒绝的回退改动了阶段：%q", stage)
	}
	got, _ := store.GetArtifact(ctx, def.ID, a.ArtifactHash)
	if got.Status != StatusPromoted {
		t.Fatalf("拒绝的回退改动了 artifact：%q", got.Status)
	}
}

func TestStageAdvanceRejectsSkipLevel(t *testing.T) {
	ctx := context.Background()
	svc, store, def, v, a := stageHarness(t)

	_, _, _, err := svc.PromoteWithStage(ctx, def.ID, v.VersionHash, "", nil, StageProduction)
	if !errors.Is(err, ErrStageSkipLevel) {
		t.Fatalf("draft → production 应拒绝跳级，得到 %v", err)
	}
	if stage, _ := store.Stage(ctx, def.ID); stage != StageDraft {
		t.Fatalf("拒绝的跳级改动了阶段：%q", stage)
	}
	// 跳级必须发生在任何写入之前：artifact 仍是 validated，active 指针仍为空。
	got, _ := store.GetArtifact(ctx, def.ID, a.ArtifactHash)
	if got.Status != StatusValidated {
		t.Fatalf("拒绝的跳级把 artifact 写成了 %q", got.Status)
	}
	after, _ := store.GetDefinition(ctx, def.ID)
	if after.ActiveVersionHash != "" || after.ActiveArtifactHash != "" {
		t.Fatalf("拒绝的跳级写了 active 指针：%+v", after)
	}
}

func TestStageAdvanceRejectsUnknownStage(t *testing.T) {
	ctx := context.Background()
	svc, store, def, v, _ := stageHarness(t)

	_, _, _, err := svc.PromoteWithStage(ctx, def.ID, v.VersionHash, "", nil, Stage("staging"))
	if !errors.Is(err, ErrInvalidStage) {
		t.Fatalf("未知阶段应 400，得到 %v", err)
	}
	if stage, _ := store.Stage(ctx, def.ID); stage != StageDraft {
		t.Fatalf("未知阶段请求改动了阶段：%q", stage)
	}
}

func TestStageAdvanceConcurrent(t *testing.T) {
	ctx := context.Background()
	svc, store, def, v, a := stageHarness(t)

	const goroutines = 8
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _, err := svc.PromoteWithStage(ctx, def.ID, v.VersionHash, "", nil, StageShadow)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("并发推进到同一阶段应幂等，得到 %v", err)
		}
	}
	if stage, _ := store.Stage(ctx, def.ID); stage != StageShadow {
		t.Fatalf("并发后阶段 = %q，期望 shadow（只前进一次）", stage)
	}
	got, _ := store.GetArtifact(ctx, def.ID, a.ArtifactHash)
	if got.Status != StatusPromoted || strings.Count(got.CompileLog, "promoted") != 1 {
		t.Fatalf("并发写重复落了 artifact：status=%q log=%q", got.Status, got.CompileLog)
	}
}

// TestStageAdvance_PG 是真库腿：阶段列随迁移落地、单调推进与拒绝都在 PG 上成立。
// 无 STRATEGY_TEST_DSN ⇒ SKIP（openTestPG 点名环境变量；skip ≠ 通过）。
func TestStageAdvance_PG(t *testing.T) {
	pg := openTestPG(t)
	ctx := context.Background()

	if err := pg.CreateDefinition(ctx, pgDefinition("s1")); err != nil {
		t.Fatal(err)
	}
	versionHash := strings.Repeat("a", 64)
	if _, err := pg.SaveVersion(ctx, pgVersion("s1", versionHash, "src")); err != nil {
		t.Fatal(err)
	}
	a := pgArtifact("s1", versionHash, "tc", wasmWithImports("env.get_bar2"))
	if _, err := pg.SaveArtifact(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := pg.UpdateStatus(ctx, "s1", a.ArtifactHash, StatusBuilt, StatusValidated, "validated"); err != nil {
		t.Fatal(err)
	}

	if stage, err := pg.Stage(ctx, "s1"); err != nil || stage != StageDraft {
		t.Fatalf("迁移后的默认阶段 = %q err=%v，期望 draft", stage, err)
	}
	if _, err := pg.PromoteOnStage(ctx, "s1", versionHash, a.ArtifactHash, "promoted", StageProduction); !errors.Is(err, ErrStageSkipLevel) {
		t.Fatalf("draft → production 应拒绝跳级，得到 %v", err)
	}
	if stage, _ := pg.Stage(ctx, "s1"); stage != StageDraft {
		t.Fatalf("跳级被拒后阶段 = %q", stage)
	}

	if stage, err := pg.PromoteOnStage(ctx, "s1", versionHash, a.ArtifactHash, "promoted", StageShadow); err != nil || stage != StageShadow {
		t.Fatalf("draft → shadow: stage=%q err=%v", stage, err)
	}
	// 同一目标重复 ⇒ 幂等；同一已生效字节推进下一级 ⇒ 只写阶段。
	if stage, err := pg.PromoteOnStage(ctx, "s1", versionHash, a.ArtifactHash, "promoted", StageShadow); err != nil || stage != StageShadow {
		t.Fatalf("同阶段重复应幂等: stage=%q err=%v", stage, err)
	}
	if stage, err := pg.PromoteOnStage(ctx, "s1", versionHash, a.ArtifactHash, "promoted", StageProduction); err != nil || stage != StageProduction {
		t.Fatalf("shadow → production: stage=%q err=%v", stage, err)
	}
	if _, err := pg.PromoteOnStage(ctx, "s1", versionHash, a.ArtifactHash, "promoted", StageShadow); !errors.Is(err, ErrStageDemotion) {
		t.Fatalf("production → shadow 应拒绝回退，得到 %v", err)
	}
	if stage, _ := pg.Stage(ctx, "s1"); stage != StageProduction {
		t.Fatalf("回退被拒后阶段 = %q", stage)
	}

	// 事务性：跳级请求不得留下「artifact 已 promoted、阶段没动」的半截状态。
	def, _ := pg.GetDefinition(ctx, "s1")
	if def.ActiveVersionHash != versionHash {
		t.Fatalf("active 指针 = %+v", def)
	}
}

// TestStageAdvanceConcurrent_PG 在真库上验证定义行锁：并发推进同一阶段只前进
// 一次、不产生 fork。无 STRATEGY_TEST_DSN ⇒ SKIP（点名环境变量）。
func TestStageAdvanceConcurrent_PG(t *testing.T) {
	pg := openTestPG(t)
	ctx := context.Background()

	if err := pg.CreateDefinition(ctx, pgDefinition("s1")); err != nil {
		t.Fatal(err)
	}
	versionHash := strings.Repeat("b", 64)
	if _, err := pg.SaveVersion(ctx, pgVersion("s1", versionHash, "src")); err != nil {
		t.Fatal(err)
	}
	a := pgArtifact("s1", versionHash, "tc", wasmWithImports("env.get_bar2"))
	if _, err := pg.SaveArtifact(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := pg.UpdateStatus(ctx, "s1", a.ArtifactHash, StatusBuilt, StatusValidated, "validated"); err != nil {
		t.Fatal(err)
	}

	const goroutines = 8
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := pg.PromoteOnStage(ctx, "s1", versionHash, a.ArtifactHash, "promoted", StageShadow)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("并发推进到同一阶段应幂等，得到 %v", err)
		}
	}
	if stage, err := pg.Stage(ctx, "s1"); err != nil || stage != StageShadow {
		t.Fatalf("并发后阶段 = %q err=%v，期望 shadow", stage, err)
	}
	got, err := pg.GetArtifact(ctx, "s1", a.ArtifactHash)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(got.CompileLog, "promoted") != 1 {
		t.Fatalf("并发写重复落了 artifact log=%q", got.CompileLog)
	}
}
