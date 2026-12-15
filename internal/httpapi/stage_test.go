package httpapi

import (
	"net/http"
	"testing"
)

// TestPromoteStageRegistrationHTTP 钉住阶段登记面的 wire 形状（I-V43.P4 接线）：
// 服务端只收 target stage、from 由存储推导；前进 200、同阶段幂等 200、回退 / 跳级
// 409、未知阶段 400；详情（resolve）与列表（versions）都回 stage。
func TestPromoteStageRegistrationHTTP(t *testing.T) {
	compiler := &fakeCompiler{
		id:      "tinygo-test",
		bytes:   wasmWithImports("env.get_bar2"),
		imports: []string{"env.get_bar2"},
	}
	srv, _, tokens, _ := newAuthServer(t, compiler)
	headers := bearer(serviceToken(t, tokens))
	headers["X-Actor"] = "alice"

	id := createWasm(t, srv, headers, "on_bar/2", "market")
	version := putSource(t, srv, headers, id, "package strategy // stage")
	resp := call(t, srv, http.MethodPost, "/internal/strategies/"+id+"/artifacts",
		registerBody(id, version, wasmWithImports("env.get_bar2"), []string{"env.get_bar2"}, "tc"), headers)
	wantStatus(t, resp, http.StatusCreated)
	wantStatus(t, call(t, srv, http.MethodPost,
		"/api/strategies/"+id+"/versions/"+version+"/validate", nil, headers), http.StatusOK)

	promote := func(stage string) response {
		t.Helper()
		return call(t, srv, http.MethodPost,
			"/api/strategies/"+id+"/versions/"+version+"/promote", map[string]any{"stage": stage}, headers)
	}
	stageOf := func(resp response) string {
		t.Helper()
		stage, _ := decodeObject(t, resp.Body)["stage"].(string)
		return stage
	}

	// 跳级：draft → production 一律 409 skip_level。
	wantErrorCode(t, promote("production"), http.StatusConflict, "skip_level")
	// 未知阶段：400 invalid_stage（先于任何写入/证据判定）。
	wantErrorCode(t, promote("staging"), http.StatusBadRequest, "invalid_stage")

	// 逐级前进 + 同阶段重复幂等。
	resp = promote("shadow")
	wantStatus(t, resp, http.StatusOK)
	if got := stageOf(resp); got != "shadow" {
		t.Fatalf("promote stage = %q, want shadow", got)
	}
	resp = promote("shadow")
	wantStatus(t, resp, http.StatusOK)
	if got := stageOf(resp); got != "shadow" {
		t.Fatalf("同阶段重复后 stage = %q, want shadow", got)
	}

	// 回退：409 demotion_rejected（本仓没有回退证据面）。
	wantErrorCode(t, promote("draft"), http.StatusConflict, "demotion_rejected")

	// 再前进一级。
	resp = promote("production")
	wantStatus(t, resp, http.StatusOK)
	if got := stageOf(resp); got != "production" {
		t.Fatalf("promote stage = %q, want production", got)
	}

	// 详情读面（resolve latest）回 stage。
	resp = call(t, srv, http.MethodGet, "/api/strategies/"+id+"/resolve?ref=latest", nil, nil)
	wantStatus(t, resp, http.StatusOK)
	if got, _ := decodeObject(t, resp.Body)["stage"].(string); got != "production" {
		t.Fatalf("resolve stage = %q, want production", got)
	}

	// 列表读面（versions）逐行回 stage。
	resp = call(t, srv, http.MethodGet, "/api/strategies/"+id+"/versions", nil, nil)
	wantStatus(t, resp, http.StatusOK)
	rows := decodeList(t, resp.Body)
	if len(rows) == 0 {
		t.Fatal("versions 列表为空")
	}
	for _, row := range rows {
		if got, _ := row["stage"].(string); got != "production" {
			t.Fatalf("versions 行 stage = %q, want production (row: %v)", got, row)
		}
	}
}
