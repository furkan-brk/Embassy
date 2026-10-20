package mcpbridge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// ambiguousSpendGate is the shape of an on-chain gate whose send outcome is
// unknown: the tx may still mine, the chain client already started a reconcile.
type ambiguousSpendGate struct{ tx common.Hash }

func (ambiguousSpendGate) HasEnough(context.Context, string, int64) (bool, error) { return true, nil }

func (g ambiguousSpendGate) Spend(context.Context, string, int64, string) (string, error) {
	return g.tx.Hex(), &chain.ErrSendAmbiguous{TxHash: g.tx, Err: context.DeadlineExceeded}
}

// An ambiguous send is a PENDING success, like a receipt timeout: the tool call
// already ran, the hash is kept on the audit row, and the call counts against
// the budget until the reconciliation proves otherwise.
func TestAmbiguousSpendIsPendingNotFailed(t *testing.T) {
	svc, db := newTestService(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`ok`))
	}))
	defer upstream.Close()

	ts, defs := importTestToolSet(t, svc, upstream.URL)
	db.Create(&models.User{WalletAddress: "0xcaller", Credits: 50})
	tx := common.HexToHash("0xab")
	exec := NewExecutor(svc, ambiguousSpendGate{tx: tx})

	_, err := exec.Call(context.Background(), ts, defs, "0xcaller", "mcp", "getItem", map[string]any{"id": 1}, 0)
	require.NoError(t, err)

	var row models.ToolCallLog
	require.NoError(t, db.Where("tool_set_id = ?", ts.ID).First(&row).Error)
	require.Equal(t, tx.Hex(), row.SpendTxRef, "the hash is what the reconciliation repairs by")
	require.Equal(t, ts.SpendCost, row.CreditCost)
	require.Empty(t, row.Error)

	day, _, err := quotaUsed(context.Background(), db, ts.ID, time.Now())
	require.NoError(t, err)
	require.EqualValues(t, 1, day)
}
