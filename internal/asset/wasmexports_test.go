package asset

import (
	"errors"
	"strings"
	"testing"
)

// C3：入口是否导出必须看字节。这几个用例把解析器的边界钉住。
func TestWasmExports_ParsesExportSection(t *testing.T) {
	b := appendExportSection(wasmWithImportsOnly("env.get_bar"), "on_bar", "initialize")
	exports, err := WasmExports(b)
	if err != nil {
		t.Fatalf("WasmExports: %v", err)
	}
	want := "initialize,on_bar"
	if strings.Join(exports, ",") != want {
		t.Fatalf("exports = %v, want %s", exports, want)
	}
}

func TestWasmExports_NoExportSection(t *testing.T) {
	exports, err := WasmExports(wasmWithImportsOnly("env.get_bar"))
	if err != nil {
		t.Fatalf("WasmExports: %v", err)
	}
	if len(exports) != 0 {
		t.Fatalf("exports = %v, want empty", exports)
	}
}

func TestWasmExports_FailsClosedOnMalformedBytes(t *testing.T) {
	cases := map[string][]byte{
		"empty":       nil,
		"bad magic":   []byte("NOPE\x01\x00\x00\x00"),
		"bad version": append(append([]byte(nil), wasmWithImportsOnly()...)[:4], 9, 0, 0, 0, 7, 0),
		"truncated":   []byte("\x00asm\x01\x00\x00\x00\x07\xff"),
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := WasmExports(b); !errors.Is(err, ErrInvalidArtifact) {
				t.Fatalf("got %v, want ErrInvalidArtifact", err)
			}
		})
	}
}

// C3：编译成功但入口名不在导出表里 ⇒ 独立哨兵，不是 artifact_invalid。
func TestVerify_EntryExportMissing(t *testing.T) {
	bytes := wasmWithImports("env.get_bar") // 默认只导出 OnBar
	a := Artifact{
		StrategyID: "s1", VersionHash: strings.Repeat("a", 64), ArtifactHash: ArtifactHash(bytes),
		Carrier: CarrierWASM, ABIVersion: "on_bar/1", Toolchain: "tinygo 0.34",
		SizeBytes: int64(len(bytes)), MemoryLimitBytes: MaxMemoryLimitBytes,
		Imports: []string{"env.get_bar"}, Status: StatusBuilt, Storage: StorageInline, Bytes: bytes,
	}
	err := Verify(a, "on_bar")
	if !errors.Is(err, ErrEntryExportMissing) {
		t.Fatalf("got %v, want ErrEntryExportMissing", err)
	}
	if !strings.Contains(err.Error(), "OnBar") {
		t.Fatalf("err %q must list the actual exports for diagnosis", err)
	}
}

// 没有 export section 的模块同样按「入口缺失」拒绝，而不是放过。
func TestVerify_EntryExportMissingWhenNoExports(t *testing.T) {
	bytes := wasmWithImportsOnly("env.get_bar")
	a := Artifact{
		StrategyID: "s1", VersionHash: strings.Repeat("a", 64), ArtifactHash: ArtifactHash(bytes),
		Carrier: CarrierWASM, ABIVersion: "on_bar/1", Toolchain: "tinygo 0.34",
		SizeBytes: int64(len(bytes)), MemoryLimitBytes: MaxMemoryLimitBytes,
		Imports: []string{"env.get_bar"}, Status: StatusBuilt, Storage: StorageInline, Bytes: bytes,
	}
	if err := Verify(a, "on_bar"); !errors.Is(err, ErrEntryExportMissing) {
		t.Fatalf("got %v, want ErrEntryExportMissing", err)
	}
}
