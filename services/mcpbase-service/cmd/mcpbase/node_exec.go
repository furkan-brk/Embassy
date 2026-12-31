// Connects the agent runner to the vault, the model and the agreements.

package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/keyring"
	"github.com/agenttale/shared/pkg/llm"
)

// Runner wiring of EPIC 6 (F-EXE-01..09): report sealing with a vault key,
// the agreement gate, the cloud-LLM rule, run audit events and agreement
// binding.

// reportSealLabel derives the report-at-rest key from the vault's HMAC key,
// domain-separated from the JWT key (see gateway.VaultJWTSecret).
const reportSealLabel = "embassy/report-seal/v1"

var errVaultLocked = errors.New("vault locked: reports cannot be sealed until the vault is unlocked")

// vaultReportKey is the AES-256 key that seals report content (F-EXE-03).
func vaultReportKey(v *keyring.Vault) ([]byte, error) {
	if v == nil || !v.Unlocked() {
		return nil, errVaultLocked
	}
	return v.MAC(embassyports.PurposeSession, []byte(reportSealLabel))
}

// cloudProvider: a cloud model needs terms with cloudLlm=true and the Admin
// opt-in on every run (F-EXE-01, ADR-K09).
func cloudProvider(p llm.Provider, baseURL string) bool {
	if p == nil {
		return false
	}
	return p.Name() == "anthropic" || (baseURL != "" && llm.IsCloudLLMEndpoint(baseURL))
}

func cloudOptIn() bool {
	return envTrue("LLM_CLOUD_ENABLED") || envTrue("EMBASSY_LLM_CLOUD_ENABLED")
}

// documentSandbox reads EMBASSY_SANDBOX_URL and EMBASSY_SANDBOX_TOKEN, the
// service that writes report documents in a throw-away container. No URL
// means the node keeps the checked draft as the document.
func documentSandbox() (embassy.DocumentRenderer, error) {
	base := strings.TrimSpace(os.Getenv("EMBASSY_SANDBOX_URL"))
	if base == "" {
		log.Printf("embassy: EMBASSY_SANDBOX_URL is empty — report documents are not written in a sandbox")
		return nil, nil
	}
	token := os.Getenv("EMBASSY_SANDBOX_TOKEN")
	if productionEnv() && token == devSandboxToken {
		return nil, errors.New("EMBASSY_SANDBOX_TOKEN must be changed in production")
	}
	s, err := embassy.NewSandboxRenderer(base, token)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// devSandboxToken is the default of the sandbox service (cmd/foreignrunner).
const devSandboxToken = "dev_internal_token_change_me"

// wireRunner attaches the node's policies to the runner and its store.
func (n *nodeAPI) wireRunner(store embassy.Store, r *embassy.Runner, cloud bool) {
	if s, ok := store.(interface{ SetSealer(embassy.Sealer) }); ok && n.wizard != nil {
		vault := func() *keyring.Vault { return n.wizard.Vault() }
		s.SetSealer(embassy.KeySealer{Key: func() ([]byte, error) { return vaultReportKey(vault()) }})
		r.Preflight = func(context.Context) error {
			if v := vault(); v == nil || !v.Unlocked() {
				return errVaultLocked
			}
			return nil
		}
	}
	r.Cloud = cloud
	r.CloudOptIn = cloudOptIn
	r.Audit = func(ctx context.Context, ev string, refs map[string]string) {
		if n.audit != nil {
			n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: ev, Actor: "runner", PayloadRefs: refs})
		}
	}
	r.Gate = func(ctx context.Context, a embassy.Assignment, now time.Time) error {
		if n.fed == nil {
			return errors.New("federation is off on this node")
		}
		return n.fed.CheckRunAllowed(ctx, a.AgreementID, now)
	}
	n.binder = r
}

// nodeBindSource reads the agreement, its template and the tool catalogue.
type nodeBindSource struct {
	fed  *embassyfed.Service
	gate *toolgate.Gate
}

func (n *nodeAPI) bindSource() embassy.BindSource {
	if n.fed == nil {
		return nil
	}
	return nodeBindSource{fed: n.fed, gate: n.gate}
}

// BindContext returns what an agent needs to know about an agreement.
func (s nodeBindSource) BindContext(ctx context.Context, agreementID string) (embassy.BindContext, error) {
	v, err := s.fed.Agreement(ctx, agreementID)
	if err != nil {
		return embassy.BindContext{}, err
	}
	t, err := s.fed.TemplateByHash(ctx, v.TemplateHash)
	if err != nil {
		return embassy.BindContext{}, err
	}
	maxBytes := t.MaxBytes
	if v.Conditions.MaxBytes > 0 && (maxBytes == 0 || v.Conditions.MaxBytes < maxBytes) {
		maxBytes = v.Conditions.MaxBytes
	}
	return embassy.BindContext{
		AgreementID:  v.AgreementID,
		Provider:     strings.EqualFold(v.LocalRole, "provider"),
		Purpose:      t.Purpose,
		Format:       t.Format,
		Schema:       t.Schema,
		CSV:          t.CSV,
		Schedule:     v.Schedule,
		TemplateHash: v.TemplateHash,
		CloudLLM:     v.Conditions.CloudLLM,
		Egress: embassy.EgressRules{ForbiddenFields: v.Conditions.ForbiddenFields,
			MinGroupSize: v.Conditions.MinGroupSize, MaxBytes: maxBytes},
	}, nil
}

// ToolClass returns a tool's data class and whether agents may use it.
func (s nodeBindSource) ToolClass(name string) (string, bool, bool) {
	if s.gate == nil || s.gate.Catalog == nil {
		return "", false, false
	}
	e, ok := s.gate.Catalog.Get(name)
	if !ok {
		return "", false, false
	}
	return string(e.DataClass), e.AgentEnabled && e.DataClass != toolgate.ClassConfidential, true
}
