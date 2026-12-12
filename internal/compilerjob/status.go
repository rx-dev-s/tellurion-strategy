package compilerjob

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"tellurion-strategy/internal/asset"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
)

// BuildReporter 把队列的 running / 终态回写到资产服务。
//
// 抽成接口只为测试注入替身：生产实现是下面的 HTTPReporter，Queue 不直连 DB。
type BuildReporter interface {
	Report(ctx context.Context, job Job, state, artifactHash, errorCode, message string) error
}

// StatusReporter 经内部端点 POST /internal/strategies/{id}/builds/{job_id}
// 回写作业状态。Job.JobID 为空时跳过——现有一批 job 文件的用法不依赖资产
// 服务签发的 job_id，不能因为没上报就不编译。
//
// Token 是资产服务写端点的 service token（`/internal/*` 在全鉴权部署下只认
// `role=service`）。空 token 不是错误：无 secret 部署不校验，全鉴权部署会在
// 回写时拿到 401，由调用方把作业收口成 failed —— 不静默。
type StatusReporter struct {
	AssetURL string
	// Token 只从环境变量注入，**不走 argv**（进程列表会暴露参数）。
	Token      string
	HTTPClient *http.Client
}

// Report 发送一次状态变更；非 2xx 视为失败（由调用方决定是否重试/记账）。
func (r *StatusReporter) Report(ctx context.Context, job Job, state, artifactHash, errorCode, message string) error {
	if strings.TrimSpace(job.JobID) == "" {
		return nil
	}
	base, err := url.Parse(r.AssetURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return fmt.Errorf("%w: asset url %q", asset.ErrInvalidParameter, r.AssetURL)
	}
	body := asset.BuildJobReport{
		State:        state,
		ArtifactHash: artifactHash,
		ErrorCode:    errorCode,
		Error:        message,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("compiler: encode build report: %w", err)
	}
	endpoint := strings.TrimRight(r.AssetURL, "/") + "/internal/strategies/" +
		url.PathEscape(job.StrategyID) + "/builds/" + url.PathEscape(job.JobID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("compiler: build report request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token := strings.TrimSpace(r.Token); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	client := r.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("compiler: report build job: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("compiler: read build report response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("compiler: report build job %s: HTTP %d: %s",
			job.JobID, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}

// ErrorCodeFor 把编译链路的错误映射成机器可读归因码（wire `error_code`）。
//
// C3（2026-12-12）：先看服务端拒绝自带的 wire code —— 资产服务是校验的真相源
// （它跑 Verify），把它的 code 原样透传比在编译器侧猜更准；工具链进程自身失败
// 则归 `toolchain_failed`，与「源码形状不对」分开。
func ErrorCodeFor(err error) string {
	if err == nil {
		return ""
	}
	var rejection *ServiceRejection
	if errors.As(err, &rejection) && rejection.Code != "" {
		return rejection.Code
	}
	switch {
	case errors.Is(err, asset.ErrCompileUnavailable):
		return asset.ErrorCodeCompileUnavailable
	case errors.Is(err, contracts.ErrImportNotWhitelisted):
		// C3：import 越界优先于「工具链失败」——它也是编译成功之后才被发现，
		// 但调用方要改的是依赖，不是工具链。
		return asset.ErrorCodeImportsNotAllowed
	case errors.Is(err, asset.ErrToolchainFailed):
		return asset.ErrorCodeToolchainFailed
	case errors.Is(err, asset.ErrSourceTooLarge), errors.Is(err, asset.ErrArtifactTooLarge):
		return asset.ErrorCodePayloadTooLarge
	case errors.Is(err, asset.ErrEntryExportMissing):
		return asset.ErrorCodeEntryExportMissing
	case errors.Is(err, asset.ErrArtifactHashMismatch), errors.Is(err, asset.ErrInvalidArtifact):
		return asset.ErrorCodeArtifactInvalid
	default:
		return asset.ErrorCodeCompileFailed
	}
}
