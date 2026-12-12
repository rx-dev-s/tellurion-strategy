package compilerjob

import (
	"context"
	"encoding/binary"
	"errors"
	"testing"

	"tellurion-strategy/internal/asset"
)

// draftWasm 造一个只有 export section 的最小 wasm。
func draftWasm(exports ...string) []byte {
	out := []byte("\x00asm")
	var version [4]byte
	binary.LittleEndian.PutUint32(version[:], 1)
	out = append(out, version[:]...)
	if len(exports) == 0 {
		return out
	}
	var payload []byte
	payload = appendULEB(payload, uint64(len(exports)))
	for _, name := range exports {
		payload = appendName(payload, name)
		payload = append(payload, 0x00)
		payload = appendULEB(payload, 0)
	}
	out = append(out, 7)
	out = appendULEB(out, uint64(len(payload)))
	return append(out, payload...)
}

// draft 成功：不登记（fakeRunner 无 HTTP），返回 hash / 体积 / 导出表。
func TestRunDraft_ReturnsShape(t *testing.T) {
	runner := &fakeRunner{bytes: draftWasm("on_bar", "initialize"), log: "ok"}
	out := RunDraft(context.Background(), Config{Runner: runner, MemoryLimitBytes: 4 << 20}, Job{
		Carrier: string(asset.CarrierWASM), ABIVersion: "on_bar/2", Entry: "on_bar",
		Source: "package main\nfunc on_bar() {}\n",
	})
	if out.Error != "" {
		t.Fatalf("draft failed: %s (%s)", out.Error, out.ErrorCode)
	}
	if out.ArtifactHash == "" || out.ArtifactHash != string(asset.ArtifactHash(runner.bytes)) {
		t.Fatalf("artifact_hash = %q, want the compiled bytes' hash", out.ArtifactHash)
	}
	if out.SizeBytes != int64(len(runner.bytes)) {
		t.Fatalf("size = %d, want %d", out.SizeBytes, len(runner.bytes))
	}
	if len(out.Exports) != 2 || out.Exports[0] != "initialize" || out.Exports[1] != "on_bar" {
		t.Fatalf("exports = %v", out.Exports)
	}
	if runner.lastOK.StrategyID != "" || runner.lastOK.VersionHash != "" {
		t.Fatalf("draft must not carry definition identity: %+v", runner.lastOK)
	}
}

// draft 也要过入口门：入口名不对时给 entry_export_missing，而不是「编译成功」。
func TestRunDraft_EntryExportMissing(t *testing.T) {
	runner := &fakeRunner{bytes: draftWasm("OnBar")}
	out := RunDraft(context.Background(), Config{Runner: runner}, Job{
		Carrier: string(asset.CarrierWASM), ABIVersion: "on_bar/2", Entry: "on_bar", Source: "package main",
	})
	if out.ErrorCode != asset.ErrorCodeEntryExportMissing {
		t.Fatalf("error_code = %q, want %q (err=%s)", out.ErrorCode, asset.ErrorCodeEntryExportMissing, out.Error)
	}
	if out.ArtifactHash != "" {
		t.Fatal("a rejected draft must not report an artifact hash")
	}
}

// 工具链失败归 toolchain_failed，与形状错误分开。
func TestRunDraft_ToolchainFailure(t *testing.T) {
	runner := &fakeRunner{err: errors.New("toolchain tinygo 0.34.0: exit status 2; log: boom")}
	out := RunDraft(context.Background(), Config{Runner: runner}, Job{
		Carrier: string(asset.CarrierWASM), ABIVersion: "on_bar/2", Entry: "on_bar", Source: "package main",
	})
	if out.ErrorCode != asset.ErrorCodeCompileFailed && out.ErrorCode != asset.ErrorCodeToolchainFailed {
		t.Fatalf("error_code = %q, want a compile/toolchain failure code", out.ErrorCode)
	}
	if out.Error == "" {
		t.Fatal("failure must carry a message")
	}
}
