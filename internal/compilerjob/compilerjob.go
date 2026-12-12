// Package compilerjob 把「编译 → 校验 → 登记」串成 QT-41b 的一条管线。
//
// 它不直连 DB、不 promote：编译产物通过资产服务的内部端点登记（D 裁决：
// cmd/compiler 是独立进程 / 容器，只经 HTTP 与资产服务交互）。
package compilerjob

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tellurion-strategy/internal/asset"
)

// Job 是一次编译任务（由调用方从文件 / CI 提供）。
type Job struct {
	// JobID 是资产服务 strategy_build_jobs 里的作业 id（可空）。
	//
	// 非空时队列用它作记录主键，终态就能按同一个 id 检索；空则由队列自己生成。
	// 编译进程仍不直连 DB——这里只借用标识，不写那张表。
	JobID       string `json:"job_id,omitempty"`
	StrategyID  string `json:"strategy_id"`
	VersionHash string `json:"version_hash"`
	Carrier     string `json:"carrier"`
	ABIVersion  string `json:"abi_version"`
	Entry       string `json:"entry"`
	Source      string `json:"source"`
	BuiltBy     string `json:"built_by"`
}

// Validate 校验任务形状。
func (j Job) Validate() error {
	if strings.TrimSpace(j.StrategyID) == "" {
		return fmt.Errorf("%w: strategy_id is required", asset.ErrInvalidParameter)
	}
	if strings.TrimSpace(j.VersionHash) == "" {
		return fmt.Errorf("%w: version_hash is required", asset.ErrInvalidParameter)
	}
	carrier := asset.Carrier(j.Carrier)
	if carrier != asset.CarrierWASM && carrier != asset.CarrierSO {
		return fmt.Errorf("%w: carrier %q produces no artifact", asset.ErrUnsupportedCarrier, j.Carrier)
	}
	if strings.TrimSpace(j.Entry) == "" {
		return fmt.Errorf("%w: entry is required", asset.ErrInvalidParameter)
	}
	if strings.TrimSpace(j.Source) == "" {
		return asset.ErrSourceMissing
	}
	return nil
}

// Config 是管线装配。
type Config struct {
	AssetURL         string
	Runner           asset.Compiler
	MemoryLimitBytes int64
	BuiltBy          string
	HTTPClient       *http.Client
	// Reporter 是作业状态回写面（可选）：nil 时队列只在进程内记录状态。
	Reporter BuildReporter
	// Token 是资产服务写端点的 service token（`/internal/*` 在全鉴权部署下
	// 只认 role=service）。**登记与回写两条内部调用都要带**：漏了登记，
	// 编译成功也会在登记时 401 被收口成 failed（2026-12-12 真容器实测）。
	// 空 token 不是错误：无 secret 部署不校验。
	Token string
}

// Run 执行一次编译并登记，返回服务端落库后的 artifact 行。
func Run(ctx context.Context, cfg Config, job Job) (asset.Artifact, error) {
	if err := job.Validate(); err != nil {
		return asset.Artifact{}, err
	}
	if cfg.Runner == nil {
		return asset.Artifact{}, asset.ErrCompileUnavailable
	}
	base, err := url.Parse(cfg.AssetURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return asset.Artifact{}, fmt.Errorf("%w: asset url %q", asset.ErrInvalidParameter, cfg.AssetURL)
	}
	limit := cfg.MemoryLimitBytes
	if limit == 0 {
		limit = asset.MaxMemoryLimitBytes
	}
	builtBy := cfg.BuiltBy
	if builtBy == "" {
		builtBy = "compiler:" + cfg.Runner.ToolchainID()
	}

	res, err := cfg.Runner.Compile(ctx, asset.CompileRequest{
		StrategyID:       job.StrategyID,
		VersionHash:      job.VersionHash,
		Carrier:          asset.Carrier(job.Carrier),
		ABIVersion:       job.ABIVersion,
		Entry:            job.Entry,
		Source:           job.Source,
		MemoryLimitBytes: limit,
	})
	if err != nil {
		return asset.Artifact{}, err
	}

	body := registerRequest{
		StrategyID:       job.StrategyID,
		VersionHash:      job.VersionHash,
		ArtifactHash:     asset.ArtifactHash(res.Bytes),
		Carrier:          job.Carrier,
		ABIVersion:       job.ABIVersion,
		Toolchain:        cfg.Runner.ToolchainID(),
		SizeBytes:        int64(len(res.Bytes)),
		MemoryLimitBytes: limit,
		Imports:          res.Imports,
		CompileLog:       res.Log,
		BuiltBy:          builtBy,
		BytesBase64:      base64.StdEncoding.EncodeToString(res.Bytes),
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return asset.Artifact{}, fmt.Errorf("compiler: encode registration: %w", err)
	}

	endpoint := strings.TrimRight(cfg.AssetURL, "/") + "/internal/strategies/" +
		url.PathEscape(job.StrategyID) + "/artifacts"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return asset.Artifact{}, fmt.Errorf("compiler: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token := strings.TrimSpace(cfg.Token); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return asset.Artifact{}, fmt.Errorf("%w: register artifact: %v", asset.ErrArtifactFetchFailed, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return asset.Artifact{}, fmt.Errorf("%w: read registration response: %v", asset.ErrArtifactFetchFailed, err)
	}
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return asset.Artifact{}, parseServiceRejection(resp.StatusCode, raw)
	}

	var registered artifactResponse
	if err := json.Unmarshal(raw, &registered); err != nil {
		return asset.Artifact{}, fmt.Errorf("%w: decode registration response: %v", asset.ErrInvalidParameter, err)
	}
	if registered.ArtifactHash == "" {
		return asset.Artifact{}, ErrEmptyServiceResponse
	}
	if registered.ArtifactHash != body.ArtifactHash {
		return asset.Artifact{}, fmt.Errorf("%w: service registered %s, compiled %s",
			asset.ErrArtifactHashMismatch, registered.ArtifactHash, body.ArtifactHash)
	}
	return asset.Artifact{
		StrategyID:       registered.StrategyID,
		VersionHash:      registered.VersionHash,
		ArtifactHash:     registered.ArtifactHash,
		Carrier:          asset.Carrier(registered.Carrier),
		ABIVersion:       registered.ABIVersion,
		Toolchain:        registered.Toolchain,
		SizeBytes:        registered.SizeBytes,
		MemoryLimitBytes: registered.MemoryLimitBytes,
		Imports:          registered.Imports,
		Status:           asset.Status(registered.Status),
	}, nil
}

// ServiceRejection 是资产服务以非 2xx 拒绝登记时带回的 wire 归因码。
//
// C3：校验的真相源在资产服务（它跑 Verify），编译器不重复判断，只把服务端
// 的 code 原样透传成作业终态的 error_code。Unwrap 到 ErrArtifactFetchFailed
// 保留既有调用方语义（`errors.Is(err, asset.ErrArtifactFetchFailed)` 仍成立）。
type ServiceRejection struct {
	Status  int
	Code    string
	Message string
	Raw     string
}

func (e *ServiceRejection) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("register artifact: HTTP %d: %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("register artifact: HTTP %d: %s", e.Status, e.Raw)
}

// Unwrap 让拒绝仍是一个「取件 / 登记失败」。
func (e *ServiceRejection) Unwrap() error { return asset.ErrArtifactFetchFailed }

func parseServiceRejection(status int, raw []byte) *ServiceRejection {
	rej := &ServiceRejection{Status: status, Raw: strings.TrimSpace(string(raw))}
	var body struct {
		Code  string `json:"code"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(raw, &body); err == nil {
		rej.Code = strings.TrimSpace(body.Code)
		rej.Message = strings.TrimSpace(body.Error)
	}
	return rej
}

type registerRequest struct {
	StrategyID       string   `json:"strategy_id"`
	VersionHash      string   `json:"version_hash"`
	ArtifactHash     string   `json:"artifact_hash"`
	Carrier          string   `json:"carrier"`
	ABIVersion       string   `json:"abi_version"`
	Toolchain        string   `json:"toolchain"`
	SizeBytes        int64    `json:"size_bytes"`
	MemoryLimitBytes int64    `json:"memory_limit_bytes"`
	Imports          []string `json:"imports"`
	CompileLog       string   `json:"compile_log"`
	BuiltBy          string   `json:"built_by"`
	BytesBase64      string   `json:"bytes_base64"`
}

type artifactResponse struct {
	StrategyID       string   `json:"strategy_id"`
	VersionHash      string   `json:"version_hash"`
	ArtifactHash     string   `json:"artifact_hash"`
	Carrier          string   `json:"carrier"`
	ABIVersion       string   `json:"abi_version"`
	Toolchain        string   `json:"toolchain"`
	SizeBytes        int64    `json:"size_bytes"`
	MemoryLimitBytes int64    `json:"memory_limit_bytes"`
	Imports          []string `json:"imports"`
	Status           string   `json:"status"`
}

// ErrEmptyServiceResponse 是服务端 2xx 但响应里没有 artifact_hash——契约说谎。
var ErrEmptyServiceResponse = errors.New("compiler: service returned an empty artifact_hash")

// DraftOutcome 是 draft 编译的结果：编译 + 形状校验，**不登记、不落定义**。
//
// 生成循环靠它自我修正：拿到 artifact_hash 说明形状可编译，拿到
// entry_export_missing / imports_not_allowed 就知道该改哪里，而不必先创建定义
// 再轮询 build（C3 的可选子项，2026-12-12）。
type DraftOutcome struct {
	Carrier      string   `json:"carrier"`
	ABIVersion   string   `json:"abi_version"`
	Entry        string   `json:"entry"`
	Toolchain    string   `json:"toolchain"`
	ArtifactHash string   `json:"artifact_hash,omitempty"`
	SizeBytes    int64    `json:"size_bytes,omitempty"`
	Imports      []string `json:"imports,omitempty"`
	Exports      []string `json:"exports,omitempty"`
	Log          string   `json:"log,omitempty"`
	ErrorCode    string   `json:"error_code,omitempty"`
	Error        string   `json:"error,omitempty"`
}

// validateDraft 只校验 draft 需要的形状：没有 strategy_id / version_hash 也能跑。
func (j Job) validateDraft() error {
	carrier := asset.Carrier(j.Carrier)
	if carrier != asset.CarrierWASM && carrier != asset.CarrierSO {
		return fmt.Errorf("%w: carrier %q produces no artifact", asset.ErrUnsupportedCarrier, j.Carrier)
	}
	if strings.TrimSpace(j.Entry) == "" {
		return fmt.Errorf("%w: entry is required", asset.ErrInvalidParameter)
	}
	if strings.TrimSpace(j.Source) == "" {
		return asset.ErrSourceMissing
	}
	if int64(len(j.Source)) > asset.MaxSourceBytes {
		return fmt.Errorf("%w: %d bytes > %d", asset.ErrSourceTooLarge, len(j.Source), asset.MaxSourceBytes)
	}
	return nil
}

// RunDraft 编译一次并做形状校验，失败按 error_code 归因返回（不返回 error：
// 调用方要把归因写进报告，而不是把整个批次判死）。
func RunDraft(ctx context.Context, cfg Config, job Job) DraftOutcome {
	out := DraftOutcome{
		Carrier:    job.Carrier,
		ABIVersion: job.ABIVersion,
		Entry:      job.Entry,
	}
	if cfg.Runner != nil {
		out.Toolchain = cfg.Runner.ToolchainID()
	}
	fail := func(err error) DraftOutcome {
		out.ErrorCode, out.Error = ErrorCodeFor(err), err.Error()
		return out
	}
	if err := job.validateDraft(); err != nil {
		return fail(err)
	}
	if cfg.Runner == nil {
		return fail(asset.ErrCompileUnavailable)
	}
	limit := cfg.MemoryLimitBytes
	if limit == 0 {
		limit = asset.MaxMemoryLimitBytes
	}

	res, err := cfg.Runner.Compile(ctx, asset.CompileRequest{
		Carrier:          asset.Carrier(job.Carrier),
		ABIVersion:       job.ABIVersion,
		Entry:            job.Entry,
		Source:           job.Source,
		MemoryLimitBytes: limit,
	})
	if err != nil {
		return fail(err)
	}

	// 与资产服务登记时同一条 Verify：入口导出 / import 白名单 / 体积。
	candidate := asset.Artifact{
		ArtifactHash:     asset.ArtifactHash(res.Bytes),
		Carrier:          asset.Carrier(job.Carrier),
		ABIVersion:       job.ABIVersion,
		Toolchain:        out.Toolchain,
		SizeBytes:        int64(len(res.Bytes)),
		MemoryLimitBytes: limit,
		Imports:          res.Imports,
		Bytes:            res.Bytes,
	}
	if err := asset.Verify(candidate, job.Entry); err != nil {
		return fail(err)
	}
	exports, err := asset.WasmExports(res.Bytes)
	if err != nil {
		return fail(err)
	}

	out.ArtifactHash = string(candidate.ArtifactHash)
	out.SizeBytes = candidate.SizeBytes
	out.Imports = res.Imports
	out.Exports = exports
	out.Log = res.Log
	return out
}
