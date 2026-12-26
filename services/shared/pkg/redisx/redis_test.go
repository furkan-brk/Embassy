package redisx

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewClientPreservesURLDBUnlessOverridden(t *testing.T) {
	client, err := NewClient("redis://localhost:6379/4", nil)
	require.NoError(t, err)
	require.NotNil(t, client)
	require.Equal(t, 4, client.Options().DB)
	_ = client.Close()

	db := 1
	client, err = NewClient("redis://localhost:6379/4", &db)
	require.NoError(t, err)
	require.Equal(t, 1, client.Options().DB)
	_ = client.Close()
}

func TestRedisKeyspacesDoNotOverlap(t *testing.T) {
	rateKey := RateLimitKey("agent-create", "wallet")
	cacheKey := CacheKey("agents", "wallet")

	require.True(t, len(rateKey) > len(RateLimitPrefix))
	require.True(t, len(cacheKey) > len(CachePrefix))
	require.NotEqual(t, rateKey, cacheKey)
	require.NotEqual(t, rateKey[:len(CachePrefix)], CachePrefix)
	require.NotEqual(t, cacheKey[:len(RateLimitPrefix)], RateLimitPrefix)
}

// A CRLF env file or a mounted secret leaves trailing whitespace on the URL;
// that must not make ParseURL fail and silently disable Redis.
func TestNewClientTrimsWhitespace(t *testing.T) {
	client, err := NewClient("redis://localhost:6379/2\r\n", nil)
	require.NoError(t, err)
	require.NotNil(t, client)
	require.Equal(t, 2, client.Options().DB)
	_ = client.Close()

	client, err = NewClient(" \r\n", nil)
	require.NoError(t, err)
	require.Nil(t, client)
}

func TestNewClientRejectsNegativeDB(t *testing.T) {
	db := -1
	client, err := NewClient("redis://localhost:6379", &db)
	require.Error(t, err)
	require.Nil(t, client)
}
