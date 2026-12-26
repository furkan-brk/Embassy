package modelusage_test

import (
	"errors"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/aiconfig"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/modelusage"
	"github.com/agenttale/shared/testutil"
	"github.com/stretchr/testify/require"
)

func TestModelWorkExpenseAndCreditUseSeparateAccounts(t *testing.T) {
	db := testutil.NewTestDB(t)
	require.NoError(t, db.Create(&models.CreditLedgerEntry{
		UserWallet: "wallet", ActionType: "marketplace", Delta: -8, BalanceAfter: 92,
	}).Error)
	request := aiconfig.ModelRequest{
		Workspace: "one", Product: "agent-tale", Purpose: "sigil-image", Capability: aiconfig.CapabilityImage,
	}
	started := time.Now().Add(-time.Second)
	local := aiconfig.ModelRegistration{ID: "local", Version: "2", Location: aiconfig.ModelLocal}
	price := int64(3600)
	hosted := aiconfig.ModelRegistration{
		ID: "hosted", Location: aiconfig.ModelCloud, ProviderMicrosPerRequest: &price, ProviderCurrency: "USD",
	}
	modelusage.Record(t.Context(), db, request, 0, local, started, nil)
	modelusage.Record(t.Context(), db, request, 0, hosted, started, nil)
	modelusage.Record(t.Context(), db, request, 0, hosted, started, errors.New("provider failed"))
	hosted.ProviderMicrosPerRequest = nil
	modelusage.Record(t.Context(), db, request, 0, hosted, started, nil)

	var rows []models.ModelUsage
	require.NoError(t, db.Order("id").Find(&rows).Error)
	require.Len(t, rows, 4)
	require.NotNil(t, rows[0].LocalResourceMillis)
	require.Positive(t, *rows[0].LocalResourceMillis)
	require.Nil(t, rows[0].ProviderCostMicros)
	require.Nil(t, rows[1].LocalResourceMillis)
	require.NotNil(t, rows[1].ProviderCostMicros)
	require.Equal(t, price, *rows[1].ProviderCostMicros)
	require.Equal(t, "USD", rows[1].Currency)
	require.True(t, rows[1].CostEstimated)
	require.Equal(t, "failed", rows[2].Outcome)
	require.Nil(t, rows[2].ProviderCostMicros)
	require.Nil(t, rows[3].ProviderCostMicros)
	require.False(t, rows[3].CostEstimated)

	var credits []models.CreditLedgerEntry
	require.NoError(t, db.Find(&credits).Error)
	require.Len(t, credits, 1)
	require.EqualValues(t, -8, credits[0].Delta)
	require.EqualValues(t, 92, credits[0].BalanceAfter)
}
