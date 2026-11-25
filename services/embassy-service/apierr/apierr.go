// Package apierr writes embassy-service error responses in the Embassy error
// catalogue format (F-GW-07, z8tj1j3ra9): code, localized message and
// next_step, request_id — plus the existing "error" text, so clients that
// read it keep working. 500 details are logged, never returned.
package apierr

import (
	"encoding/json"

	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/gin-gonic/gin"
)

// JSON writes status with the generic catalogue code for it.
func JSON(c *gin.Context, status int, detail string) {
	c.JSON(status, gateway.DetailedErrorBody(c.Writer, c.Request, status, "", detail))
}

// Abort is JSON + c.Abort (middleware).
func Abort(c *gin.Context, status int, detail string) {
	c.AbortWithStatusJSON(status, gateway.DetailedErrorBody(c.Writer, c.Request, status, "", detail))
}

// Coded writes status with a domain code (e.g. "scope_mismatch") that
// clients already switch on, plus optional extra fields (tx hashes).
func Coded(c *gin.Context, status int, code, detail string, extra map[string]any) {
	body := gateway.DetailedErrorBody(c.Writer, c.Request, status, code, detail)
	if len(extra) == 0 {
		c.JSON(status, body)
		return
	}
	out := map[string]any{}
	raw, _ := json.Marshal(body)
	_ = json.Unmarshal(raw, &out)
	for k, v := range extra {
		out[k] = v
	}
	c.JSON(status, out)
}
