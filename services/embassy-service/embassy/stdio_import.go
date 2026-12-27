// Previews and imports a command-line MCP server as a toolset.

package embassy

// stdio_import.go is the third way a ToolSet comes into existence (after
// OpenAPI translation in service.go and remote-MCP wrapping in mcp_import.go):
// a `.mcp.json`-style entry — command + args + env — that the platform RUNS
// itself in a sandbox. The upstream's own tools/list is canonical, exactly as
// for native_mcp; only the transport differs (a container's stdio instead of
// HTTP), and that transport lives entirely in cmd/stdiorunner.

import (
	"context"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// KindStdioMCP is a toolset whose MCP server is a process the platform starts
// (see models.ToolSet.Command / StdioPayloadEnc). Declared here beside
// KindOpenAPI/KindNativeMCP, matching the repo convention of keeping each
// kind's const next to the code that implements it.
const KindStdioMCP = "stdio_mcp"

// PreviewStdio warms a sandbox and returns the server's tool list without
// writing anything. Used by the import dry-run.
//
// The preview deliberately runs the real process: an entry whose package does
// not exist, whose env is missing a key, or whose server crashes on startup
// must fail HERE, where the admin sees it, rather than at the first tool call.
// The sandbox it leaves behind is reused by the subsequent commit, and reaped
// by the idle timeout if the admin abandons the import.
func (s *Service) PreviewStdio(ctx context.Context, sessionKey, command string, args []string, env map[string]string) (*StdioSessionResult, error) {
	if s.stdio == nil {
		return nil, errNoStdioRunner
	}
	if strings.TrimSpace(command) == "" {
		return nil, fmt.Errorf("command is required")
	}
	// Only a catalog-approved package ever reaches the runner, and what runs is
	// the catalog's argv — see stdio_catalog.go.
	res := s.ResolveStdio(command, args)
	if res.Status != StdioResolveApproved {
		return nil, stdioNotApproved(res)
	}
	return s.stdio.EnsureSession(ctx, sessionKey, command, res.Args, env)
}

// ImportFromStdio creates a stdio_mcp ToolSet: it starts the server in a
// sandbox, takes its tools/list verbatim, and persists the row plus one
// ToolDef per tool. args and env are stored as a single AES-GCM blob
// (StdioPayloadEnc) because env routinely carries API keys.
//
// Note the ordering problem this solves: the runner keys sessions by ToolSet
// id, which does not exist until the row is written. So the import warms the
// session under a temporary "import:<slug>" key to validate the entry, then
// re-warms under the real id after the row exists — and drops the temporary
// one so no sandbox is left behind.
func (s *Service) ImportFromStdio(ctx context.Context, ownerWallet, name, description, command string, args []string, env map[string]string, enabledTools []string) (*models.ToolSet, error) {
	if s.stdio == nil {
		return nil, errNoStdioRunner
	}
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("name is required")
	}
	// Wallet-scoped: the runner reuses a live session per key, so a name-only
	// key would let two wallets importing the same name share one sandbox.
	tmpKey := "import:" + ownerWallet + ":" + slugify(name)
	res, err := s.PreviewStdio(ctx, tmpKey, command, args, env)
	if err != nil {
		return nil, err
	}
	// Persist the resolved argv (catalog-pinned version), not the user's input.
	if r := s.ResolveStdio(command, args); r.Status == StdioResolveApproved {
		args = r.Args
	}
	if len(res.Tools) == 0 {
		return nil, fmt.Errorf("stdio MCP server exposes no tools")
	}
	// The validation sandbox has served its purpose; the real one comes up
	// under the toolset's id below.
	defer func() { _ = s.stdio.DropSession(context.WithoutCancel(ctx), tmpKey) }()

	payloadEnc, err := s.encodeStdioPayload(args, env)
	if err != nil {
		return nil, err
	}
	enabledJSON, err := marshalEnabledTools(enabledTools)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(description) == "" {
		description = strings.TrimSpace(res.ServerName)
	}

	ts := &models.ToolSet{
		Name:        name,
		Description: description,
		OwnerWallet: ownerWallet,
		// BaseURL has no URL meaning for a stdio toolset; it carries the
		// human-readable invocation so listings and logs stay legible. It is
		// never dialled — the executor branches on Kind before touching it.
		BaseURL:         "stdio://" + command,
		Kind:            KindStdioMCP,
		Command:         command,
		StdioPayloadEnc: payloadEnc,
		EnabledTools:    enabledJSON,
		AuthType:        "none",
		AuthLocation:    "header",
		Visibility:      "private",
		SpendCost:       1,
		Status:          "active",
		RevisionID:      1,
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		base := slugify(name)
		ts.Slug = base
		for i := 2; ; i++ {
			var count int64
			if err := tx.Model(&models.ToolSet{}).Where("slug = ?", ts.Slug).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
			ts.Slug = fmt.Sprintf("%s-%d", base, i)
		}
		if err := tx.Create(ts).Error; err != nil {
			return err
		}
		defs := make([]models.ToolDef, 0, len(res.Tools))
		for _, t := range res.Tools {
			schema := strings.TrimSpace(string(t.InputSchema))
			if schema == "" || schema == "null" {
				schema = emptyInputSchema
			}
			defs = append(defs, models.ToolDef{
				ToolSetID:   ts.ID,
				Name:        t.Name,
				Description: t.Description,
				InputSchema: schema,
				Status:      "active",
			})
		}
		return tx.Create(&defs).Error
	})
	if err != nil {
		return nil, err
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return ts, nil
}

// DropStdioSession tears down a toolset's sandbox. Called on delete so a
// container does not linger until its idle timeout after its toolset is gone.
// Best effort: the toolset row is already deleted, and the runner's idle sweep
// plus its startup sweep are the backstops.
func (s *Service) DropStdioSession(ctx context.Context, ts *models.ToolSet) {
	if s.stdio == nil || ts == nil || ts.Kind != KindStdioMCP {
		return
	}
	_ = s.stdio.DropSession(ctx, stdioSessionKey(ts))
}
