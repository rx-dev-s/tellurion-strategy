package asset

import (
	"context"
	"fmt"
	"strings"
)

// DraftCompileRequest 是 draft 编译的输入：一份源码 + 载体元数据，**没有**定义 id。
//
// 它存在的理由：生成循环需要「先拿到编译反馈，再决定要不要落定义」。走 build
// 端点必须先 create/source/promote 那条链，反馈慢且会留下垃圾定义。
type DraftCompileRequest struct {
	Carrier    Carrier
	ABIVersion string
	Entry      string
	Source     string
	Toolchain  string
}

// DraftCompileResult 是 draft 的成功结果（不登记、不落库）。
type DraftCompileResult struct {
	ArtifactHash string
	SizeBytes    int64
	Imports      []string
	Exports      []string
	Log          string
	Toolchain    string
}

// CompileDiagnostic 是 draft 失败时带回的机器可读归因（wire `error_code`）。
//
// 它不是「服务内部错误」：entry_export_missing / imports_not_allowed /
// source_compile_failed 都是调用方输入的问题，HTTP 层据此映射 400。
type CompileDiagnostic struct {
	Code    string
	Message string
}

func (e *CompileDiagnostic) Error() string {
	if e.Code == "" {
		return e.Message
	}
	return e.Code + ": " + e.Message
}

// DraftCompiler 是编译端口的**可选**能力：同步编译并返回形状结论。
//
// 未实现它的 Compiler（例如纯派发实现）下，DraftBuild 返回 ErrCompileUnavailable，
// 与 build 端点同一 fail-closed 口径。
type DraftCompiler interface {
	CompileDraft(ctx context.Context, req DraftCompileRequest) (DraftCompileResult, error)
}

// DraftBuild 是 draft 编译端点的服务语义：校验形状 → 找到出口 → 交给端口。
//
// 与 build 的区别只有一条：不写 strategy_build_jobs、不登记 artifact。
func (s *Service) DraftBuild(ctx context.Context, req DraftCompileRequest) (DraftCompileResult, error) {
	if req.Carrier != CarrierWASM && req.Carrier != CarrierSO {
		return DraftCompileResult{}, fmt.Errorf("%w: carrier %q produces no artifact", ErrUnsupportedCarrier, req.Carrier)
	}
	if strings.TrimSpace(req.Entry) == "" {
		return DraftCompileResult{}, fmt.Errorf("%w: entry is required", ErrInvalidParameter)
	}
	if strings.TrimSpace(req.Source) == "" {
		return DraftCompileResult{}, ErrSourceMissing
	}
	if int64(len(req.Source)) > MaxSourceBytes {
		return DraftCompileResult{}, fmt.Errorf("%w: %d bytes > %d", ErrSourceTooLarge, len(req.Source), MaxSourceBytes)
	}
	if s.compiler == nil {
		return DraftCompileResult{}, ErrCompileUnavailable
	}
	if toolchain := strings.TrimSpace(req.Toolchain); toolchain != "" && toolchain != s.compiler.ToolchainID() {
		return DraftCompileResult{}, fmt.Errorf("%w: configured %q", ErrUnsupportedToolchain, s.compiler.ToolchainID())
	}
	draft, ok := s.compiler.(DraftCompiler)
	if !ok {
		return DraftCompileResult{}, ErrCompileUnavailable
	}
	return draft.CompileDraft(ctx, req)
}
