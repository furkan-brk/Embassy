// Opens the audit log, anchors its head on-chain and serves integrity
// checks and exports.

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Node audit log (F-STO-06..09, F-GW-05, F-GW-09):
//
//	EMBASSY_DB_DSN               Postgres DSN (ADR-K13). Set: every audit event
//	                             goes to the hash-chained log in embassydb
//	                             (dashboard, SSE replay, embassyctl verify/export).
//	                             Empty: in-memory recorder, refused in production.
//	EMBASSY_AGREEMENTS_ADDRESS   with MONAD_RPC_URL: the audit head is anchored
//	                             on EmbassyAgreements (every 100 entries / 24 h,
//	                             signed by the vault wallet) and verify compares
//	                             the newest anchor with lastAuditHead (finalized).
//	EMBASSY_AUDIT_ANCHOR_EVERY   entries between anchors (default 100)
//	EMBASSY_AUDIT_VERIFY_INTERVAL full chain check period (default 24h, min 1m)

// anchorTick is how often the anchorer checks whether an anchor is due.
var anchorTick = time.Minute

// openAuditLog connects the persistent audit log; nil when not configured.
func (n *nodeAPI) openAuditLog(ctx context.Context) error {
	dsn := strings.TrimSpace(os.Getenv("EMBASSY_DB_DSN"))
	if dsn == "" {
		if productionEnv() {
			return errors.New("EMBASSY_DB_DSN is required in production: the audit trail must be persistent and hash-chained (F-STO-06)")
		}
		log.Printf("embassy: EMBASSY_DB_DSN is empty — audit events stay in memory (dev only; no verify/export)")
		return nil
	}
	// An empty chain is normal: not-found is not a warning.
	quiet := logger.New(log.Default(), logger.Config{SlowThreshold: time.Second, LogLevel: logger.Warn, IgnoreRecordNotFoundError: true})
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: quiet})
	if err != nil {
		return fmt.Errorf("audit database: %w", err)
	}
	return n.useAuditDB(ctx, db)
}

// useAuditDB migrates db and switches the node's recorder to the chained log.
func (n *nodeAPI) useAuditDB(ctx context.Context, db *gorm.DB) error {
	if _, err := embassydb.Migrate(ctx, db); err != nil {
		return fmt.Errorf("audit database: %w", err)
	}
	n.db = db
	n.auditLog = embassydb.NewAuditLog(db)
	n.audit.UseBackend(n.auditLog)
	head, hash, err := n.auditLog.Head(ctx)
	if err != nil {
		return err
	}
	log.Printf("embassy: audit log is hash-chained in the database (head %d, %.12s…)", head, hash)
	return nil
}

// agreementsClient builds the vault-signed EmbassyAgreements client; nil
// when the chain is not configured. The vault must be unlocked when used.
func (n *nodeAPI) agreementsClient() (*chainpkg.EmbassyAgreementsClient, common.Address, error) {
	addr := strings.TrimSpace(os.Getenv("EMBASSY_AGREEMENTS_ADDRESS"))
	cs, err := chainSetupFromEnv()
	if err != nil || cs == nil || addr == "" || n.wizard == nil {
		return nil, common.Address{}, err
	}
	v := n.wizard.Vault()
	if v == nil || !v.Unlocked() {
		return nil, common.Address{}, errors.New("keyring vault is locked")
	}
	a, err := v.Address()
	if err != nil {
		return nil, common.Address{}, err
	}
	node := common.HexToAddress(a)
	c, err := chainpkg.NewEmbassyAgreementsClientWithSigner(cs.rpcURL, addr, node, v.SignTransaction, cs.chainID)
	return c, node, err
}

func chainAuditConfigured() bool {
	cs, err := chainSetupFromEnv()
	return err == nil && cs != nil && strings.TrimSpace(os.Getenv("EMBASSY_AGREEMENTS_ADDRESS")) != ""
}

// startAnchoring runs the audit head anchorer (F-STO-08) when the log and
// the chain are configured. While the vault is locked the tick fails and is
// retried; nothing is anchored without the node's own signature.
func (n *nodeAPI) startAnchoring(ctx context.Context) {
	if n.auditLog == nil || !chainAuditConfigured() {
		return
	}
	every := int64(embassydb.DefaultAnchorEvery)
	if v := strings.TrimSpace(os.Getenv("EMBASSY_AUDIT_ANCHOR_EVERY")); v != "" {
		var e int64
		if _, err := fmt.Sscan(v, &e); err == nil && e > 0 {
			every = e
		}
	}
	an := &embassydb.AuditAnchorer{Log: n.auditLog, Every: every,
		Anchor: func(ctx context.Context, idx uint64, head [32]byte) (string, error) {
			c, _, err := n.agreementsClient()
			if err != nil {
				return "", err
			}
			if c == nil {
				return "", errors.New("chain not configured")
			}
			return c.AnchorAuditHead(ctx, idx, head)
		}}
	go an.Run(ctx, anchorTick)
	log.Printf("embassy: audit head anchoring every %d entries / %s", every, embassydb.DefaultAnchorMaxAge)
}

// nodeIntegrity binds verify / chain check / event cross-check / signed export to the node.
type nodeIntegrity struct{ n *nodeAPI }

var (
	_ gateway.AuditIntegrity         = nodeIntegrity{}
	_ gateway.AuditEventCrossChecker = nodeIntegrity{}
)

func (n *nodeAPI) selfNodeAddr() string {
	if a := strings.TrimSpace(os.Getenv("EMBASSY_NODE_ADDR")); a != "" {
		return a
	}
	if n.wizard != nil {
		if a := strings.TrimSpace(n.wizard.Status().OperatorAddr); a != "" {
			return a
		}
		if v := n.wizard.Vault(); v != nil && v.Unlocked() {
			if a, err := v.Address(); err == nil && strings.TrimSpace(a) != "" {
				return strings.TrimSpace(a)
			}
		}
	}
	return ""
}

// Verify recomputes the hash chain between two entries.
func (i nodeIntegrity) Verify(ctx context.Context, from, to int64) (embassyports.IntegrityReport, error) {
	return i.n.auditLog.Verify(ctx, from, to)
}

// ChainCheck compares the local audit log with the head anchored on-chain.
func (i nodeIntegrity) ChainCheck(ctx context.Context) (any, bool, bool, error) {
	if !chainAuditConfigured() {
		return nil, false, false, nil
	}
	chk, err := i.n.auditLog.VerifyAgainstChain(ctx, func(ctx context.Context) ([32]byte, error) {
		c, node, err := i.n.agreementsClient()
		if err != nil {
			return [32]byte{}, err
		}
		h, _, err := c.LastAuditHeadFinalized(ctx, node)
		return h, err
	})
	if err != nil {
		return nil, false, true, err
	}
	return chk, chk.Match, true, nil
}

// EventCrossCheck compares local audit entries against finalized on-chain
// proposal, acceptance, report anchor, receipt, and dispute events (FR-U4).
func (i nodeIntegrity) EventCrossCheck(ctx context.Context) (embassydb.EventCrossCheck, bool, error) {
	if i.n.auditLog == nil {
		return embassydb.EventCrossCheck{}, false, nil
	}
	res, err := i.n.auditLog.CrossCheckChainEvents(ctx, i.n.selfNodeAddr())
	if err != nil {
		return embassydb.EventCrossCheck{}, true, err
	}
	if !chainAuditConfigured() && res.Scope == "no_projection" {
		return res, false, nil
	}
	return res, true, nil
}

// ExportSigned returns the entries signed with the vault's key.
func (i nodeIntegrity) ExportSigned(ctx context.Context, q embassyports.AuditFilter, format string) (any, error) {
	if i.n.wizard == nil || i.n.wizard.Vault() == nil || !i.n.wizard.Vault().Unlocked() {
		return nil, gateway.NewCatalogError(gateway.ErrCodeVaultLocked, "signed export needs the unlocked vault")
	}
	return i.n.auditLog.ExportSigned(ctx, q, format, i.n.wizard.Vault())
}

// integrity returns the node's AuditIntegrity (nil without a persistent log).
func (n *nodeAPI) integrity() gateway.AuditIntegrity {
	if n.auditLog == nil {
		return nil
	}
	return nodeIntegrity{n: n}
}

// wireAdminAudit points the admin MCP audit tools (embassyctl audit
// verify/export, F-GW-09) at the real log on every listener, also when the
// dashboard edge is off.
func (n *nodeAPI) wireAdminAudit(admin *embassy.AdminHandler) {
	if admin == nil {
		return
	}
	ports := gateway.NewEmbassyPorts(gateway.EmbassyPortsConfig{Audit: n.audit, Integrity: n.integrity()})
	admin.SetAuditHandlers(
		func(ctx context.Context, args map[string]any) (any, error) {
			return ports.Audit.VerifyIntegrity(ctx, "admin-mcp", args)
		},
		func(ctx context.Context, args map[string]any) (any, error) {
			return ports.Audit.ExportSigned(ctx, "admin-mcp", args)
		},
	)
	if n.db != nil {
		admin.SetBackupHandlers(n.backupWithDB(admin), nil) // restore stays the built-in file-state restore
	}
}

// backupWithDB is the online backup with a database (F-STO-11): the file
// state goes to dest as before and the database to dest + ".db.json"
// (embassydb.Backup, one consistent snapshot). The database is restored
// offline into an empty database: embassyrestore -src <dest>.db.json.
func (n *nodeAPI) backupWithDB(admin *embassy.AdminHandler) func(context.Context, string) (any, error) {
	return func(ctx context.Context, dest string) (any, error) {
		state, err := admin.BackupStateFile(dest)
		if err != nil {
			return nil, err
		}
		dbPath := dest + ".db.json"
		m, err := embassydb.BackupFile(ctx, n.db, dbPath)
		if err != nil {
			return nil, fmt.Errorf("database backup: %w", err)
		}
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: "BACKUP_CREATED", Actor: "admin-mcp",
			PayloadRefs: map[string]string{"audit_head_idx": fmt.Sprint(m.AuditHeadIdx), "tables_sha256": m.TablesSHA256}})
		return map[string]any{"state": state, "database": map[string]any{
			"dest": dbPath, "schema_version": m.SchemaVersion, "audit_head_idx": m.AuditHeadIdx,
			"audit_head_hash": m.AuditHeadHash, "last_anchor_idx": m.LastAnchorIdx, "tables": m.Tables,
			"tables_sha256": m.TablesSHA256}}, nil
	}
}

// withDBProbe reports the audit database in /health (F-GW-06): down when the
// chain head cannot be read, disabled without a database.
func (n *nodeAPI) withDBProbe(p gateway.HealthProbes) gateway.HealthProbes {
	if n.auditLog == nil {
		return p
	}
	p.DB = func(ctx context.Context) gateway.HealthStatus {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if _, _, err := n.auditLog.Head(ctx); err != nil {
			return gateway.HealthStatusDown
		}
		return gateway.HealthStatusOK
	}
	return p
}

// Nightly integrity check (F-STO-07): the whole chain is recomputed at start
// and every EMBASSY_AUDIT_VERIFY_INTERVAL (default 24h), and the newest
// anchor is compared with the finalized chain head. A failure is audited
// (INTEGRITY_FAILURE + HEALTH_ALERT) and holds report delivery until a
// later check passes; the node keeps running. An unreadable chain head
// (RPC down) is not a failure here — that is the RPC health alarm's job.
func (n *nodeAPI) checkIntegrity(ctx context.Context) {
	if n.auditLog == nil {
		return
	}
	res, err := n.auditLog.Verify(ctx, 0, 0)
	if err != nil {
		log.Printf("embassy: nightly audit verify failed to run: %v", err)
		return
	}
	reason := ""
	if !res.Valid {
		reason = fmt.Sprintf("audit chain broken at entry %d", *res.FirstBrokenIdx)
	} else if _, match, ok, err := (nodeIntegrity{n: n}).ChainCheck(ctx); err == nil && ok && !match {
		reason = "audit log does not match the anchored chain head"
	}
	n.holdMu.Lock()
	n.hold = reason
	n.holdMu.Unlock()
	refs := map[string]string{"checked": fmt.Sprint(res.CheckedCount), "trigger": "scheduled"}
	if reason == "" {
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: gateway.AuditEventIntegrityVerified, Actor: "system", PayloadRefs: refs})
		return
	}
	refs["reason"] = reason
	n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: gateway.AuditEventIntegrityFailure, Actor: "system", PayloadRefs: refs})
	n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: gateway.AuditEventHealthAlert, Actor: "system",
		PayloadRefs: map[string]string{"component": "audit", "status": "down", "reason": reason}})
	log.Printf("embassy: ALERT %s — report delivery is on hold", reason)
}

// deliveryHold is the Deliverer's Hold hook.
func (n *nodeAPI) deliveryHold() string {
	n.holdMu.Lock()
	defer n.holdMu.Unlock()
	return n.hold
}

// startIntegrityMonitor runs checkIntegrity now and on the interval.
func (n *nodeAPI) startIntegrityMonitor(ctx context.Context) {
	if n.auditLog == nil {
		return
	}
	every := 24 * time.Hour
	if v := strings.TrimSpace(os.Getenv("EMBASSY_AUDIT_VERIFY_INTERVAL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d >= time.Minute {
			every = d
		}
	}
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			n.checkIntegrity(ctx)
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}
