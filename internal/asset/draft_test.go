package asset

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeDraftCompiler struct {
	res    DraftCompileResult
	err    error
	gotReq DraftCompileRequest
}

func (f *fakeDraftCompiler) ToolchainID() string { return "tinygo 0.34.0" }

func (f *fakeDraftCompiler) Compile(context.Context, CompileRequest) (CompileResult, error) {
	return CompileResult{}, errors.New("not used")
}

func (f *fakeDraftCompiler) CompileDraft(_ context.Context, req DraftCompileRequest) (DraftCompileResult, error) {
	f.gotReq = req
	return f.res, f.err
}

// 只实现 Compiler、不实现 DraftCompiler 的端口：draft 必须 fail-closed。
type dispatchOnlyCompiler struct{}

func (dispatchOnlyCompiler) ToolchainID() string { return "tinygo 0.34.0" }
func (dispatchOnlyCompiler) Compile(context.Context, CompileRequest) (CompileResult, error) {
	return CompileResult{}, errors.New("not used")
}

func newDraftService(t *testing.T, compiler Compiler) *Service {
	t.Helper()
	svc, err := New(Options{Store: NewMemory(), Compiler: compiler})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return svc
}

func TestDraftBuild_DelegatesToDraftCompiler(t *testing.T) {
	fake := &fakeDraftCompiler{res: DraftCompileResult{
		ArtifactHash: "abc", SizeBytes: 3, Exports: []string{"on_bar"}, Toolchain: "tinygo 0.34.0",
	}}
	svc := newDraftService(t, fake)
	res, err := svc.DraftBuild(context.Background(), DraftCompileRequest{
		Carrier: CarrierWASM, Entry: "on_bar", Source: "package main", Toolchain: "tinygo 0.34.0",
	})
	if err != nil {
		t.Fatalf("DraftBuild: %v", err)
	}
	if res.ArtifactHash != "abc" || fake.gotReq.Source != "package main" {
		t.Fatalf("res=%+v req=%+v", res, fake.gotReq)
	}
}

func TestDraftBuild_FailsClosed(t *testing.T) {
	valid := DraftCompileRequest{Carrier: CarrierWASM, Entry: "on_bar", Source: "package main"}

	if _, err := newDraftService(t, nil).DraftBuild(context.Background(), valid); !errors.Is(err, ErrCompileUnavailable) {
		t.Fatalf("nil compiler: err = %v, want ErrCompileUnavailable", err)
	}
	if _, err := newDraftService(t, dispatchOnlyCompiler{}).DraftBuild(context.Background(), valid); !errors.Is(err, ErrCompileUnavailable) {
		t.Fatalf("dispatch-only compiler: err = %v, want ErrCompileUnavailable", err)
	}

	svc := newDraftService(t, &fakeDraftCompiler{})
	badCarrier := valid
	badCarrier.Carrier = Carrier("dsl")
	if _, err := svc.DraftBuild(context.Background(), badCarrier); !errors.Is(err, ErrUnsupportedCarrier) {
		t.Fatalf("carrier: err = %v, want ErrUnsupportedCarrier", err)
	}
	noEntry := valid
	noEntry.Entry = " "
	if _, err := svc.DraftBuild(context.Background(), noEntry); !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("entry: err = %v, want ErrInvalidParameter", err)
	}
	noSource := valid
	noSource.Source = ""
	if _, err := svc.DraftBuild(context.Background(), noSource); !errors.Is(err, ErrSourceMissing) {
		t.Fatalf("source: err = %v, want ErrSourceMissing", err)
	}
	big := valid
	big.Source = strings.Repeat("x", int(MaxSourceBytes)+1)
	if _, err := svc.DraftBuild(context.Background(), big); !errors.Is(err, ErrSourceTooLarge) {
		t.Fatalf("size: err = %v, want ErrSourceTooLarge", err)
	}
	wrongToolchain := valid
	wrongToolchain.Toolchain = "tinygo 9.9.9"
	if _, err := svc.DraftBuild(context.Background(), wrongToolchain); !errors.Is(err, ErrUnsupportedToolchain) {
		t.Fatalf("toolchain: err = %v, want ErrUnsupportedToolchain", err)
	}
}
