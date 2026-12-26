package rbac

import (
	"context"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const (
	envAdmin = "0x00000000000000000000000000000000000000e1"
	alice    = "0x00000000000000000000000000000000000000a1"
	bob      = "0x00000000000000000000000000000000000000b1"
)

func newResolver(t *testing.T) *Resolver {
	t.Helper()
	testutil.NewTestDB(t)
	return New(func() *gorm.DB { return database.DB }, []string{" 0x00000000000000000000000000000000000000E1 "})
}

func TestEnvAdminAlwaysAdmin(t *testing.T) {
	r := newResolver(t)
	assert.True(t, r.IsAdmin(envAdmin))
	assert.True(t, r.IsOperator(envAdmin))
	assert.False(t, r.IsAdmin(alice))
	assert.ErrorIs(t, r.Revoke(context.Background(), envAdmin, envAdmin, models.RoleAdmin), ErrEnvRole)
}

func TestGrantRevokeAudited(t *testing.T) {
	r := newResolver(t)
	ctx := context.Background()

	require.NoError(t, r.Grant(ctx, envAdmin, alice, models.RoleOperator))
	require.NoError(t, r.Grant(ctx, envAdmin, alice, models.RoleOperator), "idempotent")
	assert.True(t, r.IsOperator(alice))
	assert.False(t, r.IsAdmin(alice))

	require.NoError(t, r.Grant(ctx, envAdmin, bob, models.RoleAdmin))
	assert.True(t, r.IsAdmin(bob), "grant clears the cache")

	require.NoError(t, r.Revoke(ctx, envAdmin, bob, models.RoleAdmin))
	assert.False(t, r.IsAdmin(bob))

	events, err := r.Events(ctx, 10)
	require.NoError(t, err)
	require.Len(t, events, 3, "the duplicate grant is not audited")
	assert.Equal(t, "revoke", events[0].Action)
	assert.Equal(t, bob, events[0].Wallet)
	assert.Equal(t, envAdmin, events[0].Actor)

	list, err := r.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, Member{Wallet: envAdmin, Role: models.RoleAdmin, Source: "env"}, list[0])
	assert.Equal(t, alice, list[1].Wallet)
	assert.Equal(t, "granted", list[1].Source)
}

func TestValidation(t *testing.T) {
	r := newResolver(t)
	ctx := context.Background()
	assert.ErrorIs(t, r.Grant(ctx, envAdmin, "nope", models.RoleAdmin), ErrBadWallet)
	assert.ErrorIs(t, r.Grant(ctx, envAdmin, alice, "root"), ErrUnknownRole)
}

// Another replica's revoke is seen once the cache entry expires.
func TestCacheExpires(t *testing.T) {
	r := newResolver(t)
	now := time.Now()
	r.now = func() time.Time { return now }
	require.NoError(t, database.DB.Create(&models.UserRole{Wallet: alice, Role: models.RoleAdmin}).Error)
	assert.True(t, r.IsAdmin(alice))

	require.NoError(t, database.DB.Where("wallet = ?", alice).Delete(&models.UserRole{}).Error)
	assert.True(t, r.IsAdmin(alice), "cached")
	now = now.Add(CacheTTL + time.Second)
	assert.False(t, r.IsAdmin(alice))
}

func TestNoDatabaseMeansEnvOnly(t *testing.T) {
	r := New(nil, []string{envAdmin})
	assert.True(t, r.IsAdmin(envAdmin))
	assert.False(t, r.IsAdmin(alice))
	assert.Error(t, r.Grant(context.Background(), envAdmin, alice, models.RoleAdmin))
}
