package compilerclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"testing"

	"tellurion-strategy/internal/asset"
)

// draftProcess 模拟 cmd/compiler：读 -report 路径并写入预置报告。
type draftProcess struct {
	startErr error
	waitErr  error
	report   string

	args []string
	job  map[string]any
}

func (f *draftProcess) run(_ context.Context, _ string, args []string, _ []string) (func() error, error) {
	f.args = append([]string(nil), args...)
	for i := 0; i < len(args); i++ {
		if args[i] == "-job" && i+1 < len(args) {
			raw, err := os.ReadFile(args[i+1])
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(raw, &f.job); err != nil {
				return nil, err
			}
			i++
		}
	}
	if f.startErr != nil {
		return nil, f.startErr
	}
	// 在 wait 之前写报告：真实进程是退出前写，客户端在 wait 之后读。
	for i := 0; i < len(args); i++ {
		if args[i] == "-report" && i+1 < len(args) {
			if err := os.WriteFile(args[i+1], []byte(f.report), 0o600); err != nil {
				return nil, err
			}
			i++
		}
	}
	return func() error { return f.waitErr }, nil
}

func newDraftCompiler(t *testing.T, proc ProcessRunner) *Compiler {
	t.Helper()
	srv := httptest.NewServer(nil)
	t.Cleanup(srv.Close)
	compiler, err := New(validConfig(srv, proc))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return compiler
}

func TestCompileDraft_ReturnsShapeReport(t *testing.T) {
	proc := &draftProcess{report: `{"results":[{"carrier":"wasm","entry":"on_bar",` +
		`"toolchain":"tinygo 0.34.0","artifact_hash":"aa","size_bytes":7,` +
		`"imports":["env.get_bar"],"exports":["on_bar"],"log":"ok"}]}`}
	compiler := newDraftCompiler(t, proc.run)

	res, err := compiler.CompileDraft(context.Background(), asset.DraftCompileRequest{
		Carrier: asset.CarrierWASM, ABIVersion: "on_bar/2", Entry: "on_bar", Source: "package main",
	})
	if err != nil {
		t.Fatalf("CompileDraft: %v", err)
	}
	if res.ArtifactHash != "aa" || res.SizeBytes != 7 || len(res.Exports) != 1 {
		t.Fatalf("result = %+v", res)
	}
	if !hasArg(proc.args, "-draft") || !hasArg(proc.args, "-report") {
		t.Fatalf("args = %v, want -draft and -report", proc.args)
	}
	if proc.job["strategy_id"] != "" || proc.job["version_hash"] != "" {
		t.Fatalf("draft job must not carry definition identity: %v", proc.job)
	}
}

func TestCompileDraft_DiagnosticIsTyped(t *testing.T) {
	proc := &draftProcess{
		report:  `{"results":[{"entry":"on_bar","error_code":"entry_export_missing","error":"entry on_bar missing"}]}`,
		waitErr: errors.New("1 of 1 draft builds failed"),
	}
	compiler := newDraftCompiler(t, proc.run)

	_, err := compiler.CompileDraft(context.Background(), asset.DraftCompileRequest{
		Carrier: asset.CarrierWASM, Entry: "on_bar", Source: "package main",
	})
	var diag *asset.CompileDiagnostic
	if !errors.As(err, &diag) || diag.Code != asset.ErrorCodeEntryExportMissing {
		t.Fatalf("err = %v, want a CompileDiagnostic with entry_export_missing", err)
	}
}

func TestCompileDraft_StartFailureIsCompileUnavailable(t *testing.T) {
	proc := &draftProcess{startErr: errors.New("exec: file not found")}
	compiler := newDraftCompiler(t, proc.run)
	_, err := compiler.CompileDraft(context.Background(), asset.DraftCompileRequest{
		Carrier: asset.CarrierWASM, Entry: "on_bar", Source: "package main",
	})
	if !errors.Is(err, asset.ErrCompileUnavailable) {
		t.Fatalf("err = %v, want ErrCompileUnavailable", err)
	}
}

func hasArg(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
