package registry

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRegisterEvidenceIsIdempotent 钉住 P1D 证据登记的写入语义：证据落点就是
// 冻结节；同身份（set_hash）重登记幂等，换证据即换身份 ⇒ 活跃唯一仍 409。
func TestRegisterEvidenceIsIdempotent(t *testing.T) {
	ctx := context.Background()
	svc, _, id, versionHash := newFixture(t)
	agg, _, err := svc.RegisterDefinition(ctx, id, registerInput(versionHash))
	require.NoError(t, err)

	first, reused, err := svc.RegisterEvidence(ctx, id, freezeInput(agg))
	require.NoError(t, err)
	require.False(t, reused)
	require.NoError(t, first.Validate(), "证据登记产出的冻结节必须通过契约复算")

	second, reused, err := svc.RegisterEvidence(ctx, id, freezeInput(agg))
	require.NoError(t, err)
	require.True(t, reused, "同身份重登记必须幂等")
	require.Equal(t, first.FreezeID, second.FreezeID)
	require.Equal(t, first.SetHash, second.SetHash)

	// 换证据（evidence_hash）⇒ 新 set_hash ⇒ 与活跃冻结节不同 ⇒ 409。
	other := freezeInput(agg)
	other.EvidenceHash = strings.Repeat("c", 64)
	_, _, err = svc.RegisterEvidence(ctx, id, other)
	require.ErrorIs(t, err, ErrAlreadyFrozen)
}

// TestPromotionEvidenceReadsActiveFreeze 钉住 promote 用的只读投影：
// 无活跃冻结节 ok=false（不是 error）；有则逐字段回读；解冻后回到 ok=false。
func TestPromotionEvidenceReadsActiveFreeze(t *testing.T) {
	ctx := context.Background()
	svc, _, id, versionHash := newFixture(t)

	_, ok, err := svc.PromotionEvidence(ctx, id)
	require.NoError(t, err)
	require.False(t, ok, "没有冻结节不是错误，是「没有」")

	agg, _, err := svc.RegisterDefinition(ctx, id, registerInput(versionHash))
	require.NoError(t, err)
	champion, _, err := svc.RegisterEvidence(ctx, id, freezeInput(agg))
	require.NoError(t, err)

	node, ok, err := svc.PromotionEvidence(ctx, id)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, champion.FreezeID, node.FreezeID)
	require.Equal(t, champion.SetHash, node.SetHash)
	require.Equal(t, champion.DefinitionHash, node.DefinitionHash)
	require.Equal(t, champion.VersionHash, node.VersionHash)
	require.Equal(t, champion.ArtifactHash, node.ArtifactHash)
	require.Equal(t, champion.ProtocolRef, node.ProtocolRef)
	require.Equal(t, champion.EvidenceID, node.EvidenceID)
	require.Equal(t, champion.EvidenceHash, node.EvidenceHash)
	require.Equal(t, champion.ReviewRefs, node.ReviewRefs)

	_, err = svc.Unfreeze(ctx, id, UnfreezeAudit{Actor: "alice", Reason: "rotated", Ref: "ticket://ops/p1d"})
	require.NoError(t, err)
	_, ok, err = svc.PromotionEvidence(ctx, id)
	require.NoError(t, err)
	require.False(t, ok, "解冻后不再有活跃冻结节")
}
