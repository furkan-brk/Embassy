package embassyjobs

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

type testDecisionRegistry struct {
	officer common.Address
	allowed bool
}

func (r *testDecisionRegistry) IsOfficerFinalized(_ context.Context, node, actor common.Address) (bool, error) {
	return r.allowed && node == selfA && actor == r.officer, nil
}

func testOfficerDecisions(registry *testDecisionRegistry) *OfficerDecisions {
	return &OfficerDecisions{Registry: registry, Recipient: selfA, Domain: eip712.BlobDomain(big.NewInt(10143), peerB)}
}

func TestOfficerDecisionBindsJobVerdictAndDeadline(t *testing.T) {
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	officer := crypto.PubkeyToAddress(key.PublicKey)
	decisions := testOfficerDecisions(&testDecisionRegistry{officer: officer, allowed: true})
	id := "81009098288125238491242178121447401626714862633572551391464771093192869435860"
	row := &models.EmbassyJob{JobID: &id, Direction: models.EmbassyJobIn, State: models.EmbassyJobWaitingApproval}
	req := OfficerDecisionRequest{Note: "approved"}
	challenge, err := decisions.Verify(ctx, officer.Hex(), row, true, req)
	require.NoError(t, err)
	signature, err := crypto.Sign(common.HexToHash(challenge.Digest).Bytes(), key)
	require.NoError(t, err)
	req.Deadline = challenge.Deadline
	req.Signature = common.Bytes2Hex(signature)
	_, err = decisions.Verify(ctx, officer.Hex(), row, false, req)
	require.ErrorIs(t, err, ErrOfficerRequired)
	otherID := "77"
	row.JobID = &otherID
	_, err = decisions.Verify(ctx, officer.Hex(), row, true, req)
	require.ErrorIs(t, err, ErrOfficerRequired)
	row.JobID = &id
	_, err = decisions.Verify(ctx, officer.Hex(), row, true, req)
	require.NoError(t, err)
	req.Deadline = time.Now().Add(-time.Second).Unix()
	_, err = decisions.Verify(ctx, officer.Hex(), row, true, req)
	require.ErrorIs(t, err, ErrOfficerRequired)
}
