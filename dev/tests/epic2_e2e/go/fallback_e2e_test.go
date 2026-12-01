package epic2_e2e_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"github.com/stretchr/testify/require"
)

func TestT2_CHN08_04_SealedKeyringVaultRefusesChainSigningInProdMode(t *testing.T) {
	ctx := context.Background()
	t.Setenv("EMBASSY_DEV_KEYS", "false")

	vaultPath := filepath.Join(t.TempDir(), "keyring.vault")
	v := keyring.Open(vaultPath)
	require.False(t, v.Exists())
	require.False(t, v.Unlocked())

	// Create and immediately lock the vault
	require.NoError(t, v.Create(ctx, []byte("super-secret-passphrase-123")))
	require.True(t, v.Unlocked())
	v.Lock()
	require.False(t, v.Unlocked())

	// Attempting to read address or sign a tx while sealed must fail with ErrVaultLocked
	_, err := v.Address()
	require.ErrorIs(t, err, embassyports.ErrVaultLocked)

	var digest [32]byte
	digest[0] = 0x42
	_, err = v.SignTransaction(digest)
	require.ErrorIs(t, err, embassyports.ErrVaultLocked)
}
