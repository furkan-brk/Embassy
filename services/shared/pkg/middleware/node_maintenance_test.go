package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/agenttale/shared/pkg/nodeupgrade"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestNodeMaintenanceKeepsHealthAndBlocksIngress(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(nodeupgrade.EnvDir, dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "paused"), []byte("maintenance"), 0600))
	r := gin.New()
	r.Use(NodeMaintenance())
	r.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.POST("/api/v1/actions", func(c *gin.Context) { c.Status(http.StatusAccepted) })
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/health", http.StatusOK},
		{http.MethodPost, "/api/v1/actions", http.StatusServiceUnavailable},
	} {
		out := httptest.NewRecorder()
		r.ServeHTTP(out, httptest.NewRequest(tc.method, tc.path, nil))
		require.Equal(t, tc.status, out.Code)
	}
	require.NoError(t, os.Remove(filepath.Join(dir, "paused")))
	out := httptest.NewRecorder()
	r.ServeHTTP(out, httptest.NewRequest(http.MethodPost, "/api/v1/actions", nil))
	require.Equal(t, http.StatusAccepted, out.Code)
}
