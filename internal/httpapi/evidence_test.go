package httpapi

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/frozen"
	"github.com/ruoxizhnya/tellurion-kit/auth"
	"github.com/stretchr/testify/require"

	"tellurion-strategy/internal/asset"
	"tellurion-strategy/internal/registry"
)

// newEvidenceServer 装配 P1D 的完整链路：asset.Service + registry（冻结节）
// + 证据门禁接线（promote 读冻结节）。返回 server、token 服务与 registry 存储
// （用例需要直接种一条缺证据的冻结节来验证 fail-closed）。
func newEvidenceServer(t *testing.T) (*httptest.Server, *auth.TokenService, *registry.Memory) {
	t.Helper()
	assets, err := asset.New(asset.Options{Store: asset.NewMemory()})
	require.NoError(t, err)
	regStore := registry.NewMemory()
	reg, err := registry.NewService(regStore, assets)
	require.NoError(t, err)
	assets.WithFrozenEvidence(reg)

	tokens := auth.NewTokenService(auth.Config{JWTSecret: []byte("p1d-test-secret")})
	api, err := New(assets,
		WithAuthorizer(NewAuthorizer(tokens)),
		WithPromotionLog(asset.NewMemoryPromotionLog()),
		WithDefinitionRegistry(reg),
	)
	require.NoError(t, err)
	srv := httptest.NewServer(api.Handler())
	t.Cleanup(srv.Close)
	return srv, tokens, regStore
}

// promoteHeaders 是 promote 需要的两件套：service token + 受信 X-Actor。
func promoteHeaders(t *testing.T, tokens *auth.TokenService) map[string]string {
	t.Helper()
	return map[string]string{
		"Authorization": "Bearer " + serviceToken(t, tokens),
		"X-Actor":       "alice",
	}
}

// TestHTTP_EvidenceRegistrationRequiresInternalCredential 钉住写入面的鉴权姿态：
// 无凭证 401、非 service 角色 403、service token 才进业务层（这里因未登记定义
// 回 409 definition_not_registered，证明请求确实过了闸）。
func TestHTTP_EvidenceRegistrationRequiresInternalCredential(t *testing.T) {
	srv, tokens, _ := newEvidenceServer(t)
	body := freezeBody(strings.Repeat("d", 64), strings.Repeat("e", 64), strings.Repeat("1", 64))
	path := "/internal/strategies/st_x/evidence"

	wantErrorCode(t, call(t, srv, http.MethodPost, path, body, nil),
		http.StatusUnauthorized, "unauthenticated")
	wantErrorCode(t, call(t, srv, http.MethodPost, path, body, bearer(adminToken(t, tokens))),
		http.StatusForbidden, "forbidden")
	wantErrorCode(t, call(t, srv, http.MethodPost, path, body, bearer(serviceToken(t, tokens))),
		http.StatusConflict, "definition_not_registered")
}

// TestHTTP_PromoteBodyCannotSelfAttestEvidence 钉住裁决 A：public 的 promote
// body 不接受任何证据字段（严格解码 ⇒ 400），证据只能从内部端点登记。
func TestHTTP_PromoteBodyCannotSelfAttestEvidence(t *testing.T) {
	srv, tokens, _ := newEvidenceServer(t)
	h := promoteHeaders(t, tokens)
	path := "/api/strategies/st_x/versions/" + strings.Repeat("a", 64) + "/promote"

	for _, body := range []map[string]any{
		{"evidence": map[string]any{"verdict_id": strings.Repeat("b", 32), "decision": "pass"}},
		{"verdict_id": strings.Repeat("b", 32)},
		{"evidence_id": strings.Repeat("b", 32), "evidence_hash": strings.Repeat("a", 64)},
	} {
		wantErrorCode(t, call(t, srv, http.MethodPost, path, body, h),
			http.StatusBadRequest, "invalid_request")
	}
}

// TestHTTP_PromoteReadsFrozenEvidence 覆盖四条验收：无冻结节 not_evaluated
// （不冒充通过、但按既有逻辑推进）、证据登记后 passed、缺证据拒绝、目标不匹配
// 拒绝；并顺带钉住证据登记的同身份幂等（200）。
func TestHTTP_PromoteReadsFrozenEvidence(t *testing.T) {
	t.Run("无冻结节 not_evaluated 不冒充通过", func(t *testing.T) {
		srv, tokens, _ := newEvidenceServer(t)
		h := bearer(serviceToken(t, tokens))
		id, version, _, _ := setupRegistered(t, srv, h)
		resp := call(t, srv, http.MethodPost, "/api/strategies/"+id+"/versions/"+version+"/validate", nil, h)
		require.Equal(t, http.StatusOK, resp.Status, resp.Body)

		resp = call(t, srv, http.MethodPost, "/api/strategies/"+id+"/versions/"+version+"/promote", nil,
			promoteHeaders(t, tokens))
		require.Equal(t, http.StatusOK, resp.Status, resp.Body)
		evidence := decodeObject(t, resp.Body)["evidence"].(map[string]any)
		require.Equal(t, "not_evaluated", evidence["decision"], "判不了不得冒充通过")
		require.NotEqual(t, "passed", evidence["decision"])
	})

	t.Run("证据登记后 passed 且同身份幂等", func(t *testing.T) {
		srv, tokens, _ := newEvidenceServer(t)
		h := bearer(serviceToken(t, tokens))
		id, version, definitionHash, artifactHash := setupRegistered(t, srv, h)
		resp := call(t, srv, http.MethodPost, "/api/strategies/"+id+"/versions/"+version+"/validate", nil, h)
		require.Equal(t, http.StatusOK, resp.Status, resp.Body)

		evidenceBody := freezeBody(definitionHash, artifactHash, version)
		resp = call(t, srv, http.MethodPost, "/internal/strategies/"+id+"/evidence", evidenceBody, h)
		require.Equal(t, http.StatusCreated, resp.Status, resp.Body)
		// 同身份（set_hash）重登记 ⇒ 幂等 200，不写第二行。
		resp = call(t, srv, http.MethodPost, "/internal/strategies/"+id+"/evidence", evidenceBody, h)
		require.Equal(t, http.StatusOK, resp.Status, resp.Body)

		resp = call(t, srv, http.MethodPost, "/api/strategies/"+id+"/versions/"+version+"/promote", nil,
			promoteHeaders(t, tokens))
		require.Equal(t, http.StatusOK, resp.Status, resp.Body)
		evidence := decodeObject(t, resp.Body)["evidence"].(map[string]any)
		require.Equal(t, "passed", evidence["decision"])
		require.Equal(t, evidenceBody["evidence_id"], evidence["evidence_id"])
	})

	t.Run("缺证据拒绝", func(t *testing.T) {
		srv, tokens, regStore := newEvidenceServer(t)
		h := bearer(serviceToken(t, tokens))
		id, version, _, artifactHash := setupRegistered(t, srv, h)
		resp := call(t, srv, http.MethodPost, "/api/strategies/"+id+"/versions/"+version+"/validate", nil, h)
		require.Equal(t, http.StatusOK, resp.Status, resp.Body)

		// 直接种一条「有冻结节、无证据」的行（历史 / 损坏形态）：有冻结节就必须
		// 有证据，缺了是 fail-closed 的拒绝，不是 not_evaluated。
		require.NoError(t, regStore.SaveFreeze(context.Background(), registry.Freeze{
			StrategyID: id,
			Champion: frozen.Champion{
				FreezeID:       strings.Repeat("c", 32),
				DefinitionHash: strings.Repeat("d", 64),
				VersionHash:    version,
				ArtifactHash:   artifactHash,
			},
		}))

		wantErrorCode(t, call(t, srv, http.MethodPost, "/api/strategies/"+id+"/versions/"+version+"/promote", nil,
			promoteHeaders(t, tokens)), http.StatusConflict, "evidence_missing")
	})

	t.Run("证据与目标不匹配拒绝", func(t *testing.T) {
		srv, tokens, _ := newEvidenceServer(t)
		h := bearer(serviceToken(t, tokens))
		id, version, definitionHash, artifactHash := setupRegistered(t, srv, h)

		// 先给 v1 登记证据（冻结点指向 v1）。
		resp := call(t, srv, http.MethodPost, "/internal/strategies/"+id+"/evidence",
			freezeBody(definitionHash, artifactHash, version), h)
		require.Equal(t, http.StatusCreated, resp.Status, resp.Body)

		// 再造一个 v2 并 validate（不同字节 ⇒ 不同 artifact hash），promote v2：
		// 冻结点证据指向 v1，必须拒绝。
		version2 := putSource(t, srv, h, id, "package strategy v2")
		wasm := wasmWithImports("env.get_bar2", "env.emit_target2")
		registered := call(t, srv, http.MethodPost, "/internal/strategies/"+id+"/artifacts", map[string]any{
			"strategy_id":        id,
			"version_hash":       version2,
			"artifact_hash":      asset.ArtifactHash(wasm),
			"carrier":            "wasm",
			"abi_version":        "on_bar/2",
			"toolchain":          "test-toolchain",
			"size_bytes":         len(wasm),
			"memory_limit_bytes": asset.MaxMemoryLimitBytes,
			"imports":            []string{"env.get_bar2", "env.emit_target2"},
			"bytes_base64":       base64.StdEncoding.EncodeToString(wasm),
		}, h)
		require.Equal(t, http.StatusCreated, registered.Status, registered.Body)
		resp = call(t, srv, http.MethodPost, "/api/strategies/"+id+"/versions/"+version2+"/validate", nil, h)
		require.Equal(t, http.StatusOK, resp.Status, resp.Body)

		wantErrorCode(t, call(t, srv, http.MethodPost, "/api/strategies/"+id+"/versions/"+version2+"/promote", nil,
			promoteHeaders(t, tokens)), http.StatusConflict, "evidence_mismatch")
	})
}
