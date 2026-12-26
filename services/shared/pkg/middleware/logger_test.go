package middleware_test

import (
	"testing"

	"github.com/agenttale/shared/pkg/middleware"
	"github.com/stretchr/testify/assert"
)

func TestRedactAuthLogPath_RedactsNonceWallet(t *testing.T) {
	got := middleware.RedactAuthLogPath("/api/v1/auth/nonce/0x1234567890abcdef1234567890abcdef12345678")

	assert.Equal(t, "/api/v1/auth/nonce/:wallet", got)
	assert.NotContains(t, got, "1234567890abcdef")
}

func TestRedactAuthLogPath_RedactsSensitiveQueryValues(t *testing.T) {
	got := middleware.RedactAuthLogPath("/api/v1/auth/google?id_token=abc&email=a%40b.com&next=/store")

	assert.Contains(t, got, "id_token=%5Bredacted%5D")
	assert.Contains(t, got, "email=%5Bredacted%5D")
	assert.Contains(t, got, "next=%2Fstore")
	assert.NotContains(t, got, "abc")
	assert.NotContains(t, got, "a%40b.com")
}
