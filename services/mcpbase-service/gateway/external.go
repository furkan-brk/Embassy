package gateway

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/walletauth"
	"gorm.io/gorm"
)

const externalPanel = "/api/v1/external-mcp"
const remember = 30 * 24 * 3600
const access = 8 * 3600

// ExternalMCP is mounted on the private MCP listener. Only the wallet-backed
// dashboard can authorize devices, modify scopes or consume review requests.
type ExternalMCP struct {
	DB     *gorm.DB
	Router *DashboardRouter
	Gate   *toolgate.Gate
}
type device struct {
	ID             string
	Node           string
	Client         string
	Wallet         string
	SecretHash     string `json:"-"`
	Challenge      string `json:"-"`
	ChallengeUntil int64
	RememberUntil  int64
	AccessUntil    int64
	LastUsed       int64
	Grants         string
}

func (device) TableName() string { return "embassy_mcp_devices" }

type operation struct {
	ID, Device, Wallet, Action, State string
	Expires                           int64
}

func (operation) TableName() string { return "embassy_mcp_operations" }

func randomID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func deviceHash(token string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(token))) }
func (d device) message(wallet string, grants string) string {
	return fmt.Sprintf("Embassy MCP access for up to 8 hours\nNode: %s\nWallet: %s\nClient: %s\nDevice: %s\nPermissions: %s\nChallenge: %s\nValid until: %d", d.Node, wallet, d.Client, d.ID, grants, d.Challenge, d.ChallengeUntil)
}
func (d device) active(now int64) bool {
	return d.Wallet != "" && d.AccessUntil > now && d.RememberUntil > now
}
func (d device) allows(key string) bool {
	var list []string
	return json.Unmarshal([]byte(d.Grants), &list) == nil && slices.Contains(list, key)
}

func (e *ExternalMCP) audit(r *http.Request, d device, event, name string) {
	e.Router.audit.RecordAudit(r.Context(), AuditEvent{EventType: "EXTERNAL_MCP_" + event, Actor: d.Wallet, PayloadRefs: map[string]string{"device": d.ID, "client": d.Client, "tool": name}})
}

func (e *ExternalMCP) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	client := r.Header.Get("X-Embassy-Client")
	if !ok || len(token) != 64 || !slices.Contains([]string{"codex", "claude-code", "claude-desktop"}, client) || r.Header.Get("Origin") != "" || r.TLS == nil {
		http.Error(w, "invalid device", 401)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}
	node := e.Router.auth.NodeAddr()
	if node == "" {
		http.Error(w, "node not initialized", 503)
		return
	}
	db := e.DB.WithContext(r.Context())
	d := device{Client: client, Node: node, SecretHash: deviceHash(token)}
	if err := db.Where("secret_hash = ? AND node = ? AND client = ?", d.SecretHash, node, client).Find(&d).Error; err != nil {
		w.WriteHeader(503)
		return
	}
	s := &externalSession{ExternalMCP: e, device: d, r: r}
	// SDK constructs a fresh tool list for every request, including tools/call.
	toolgate.NewMCPHandler(s, 1<<20).ServeHTTP(w, r)
}

func (e *ExternalMCP) choices(roles []Role) map[string]string {
	out := map[string]string{"read": "Embassy • read", "write": "Embassy • manage"}
	if slices.Contains(roles, RoleOfficer) {
		out["reports"] = "Report contents"
	}
	if e.Gate != nil && slices.Contains(roles, RoleOperator) && e.Router.checkModule("POST", "/api/v1/mcp/tools/x/test") == nil {
		for _, t := range e.Gate.AgentTools() {
			if entry, ok := e.Gate.Catalog.Get(t.Name); ok {
				out[toolGrant(entry)] = entry.Service + " / " + t.Name + " (" + string(entry.DataClass) + ")"
			}
		}
	}
	return out
}

// toolInfo describes the organization tools among the choices, by grant.
func (e *ExternalMCP) toolInfo(choices map[string]string) map[string]any {
	out := map[string]any{}
	if e.Gate == nil {
		return out
	}
	for _, t := range e.Gate.AgentTools() {
		if entry, ok := e.Gate.Catalog.Get(t.Name); ok {
			if _, offered := choices[toolGrant(entry)]; offered {
				out[toolGrant(entry)] = map[string]string{"name": t.Name, "service": entry.Service, "class": string(entry.DataClass), "description": entry.Def.Description}
			}
		}
	}
	return out
}
func toolGrant(t toolgate.Entry) string {
	return "tool:" + t.Service + ":" + t.Name + ":" + t.SchemaHash + ":" + string(t.DataClass)
}

func (e *ExternalMCP) panel(w http.ResponseWriter, r *http.Request, wallet string) {
	w.Header().Set("Cache-Control", "no-store")
	var in struct {
		Op, ID, Code, Signature, State string
		Grants                         []string
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		w.WriteHeader(400)
		return
	}
	db := e.DB.WithContext(r.Context())
	node := e.Router.auth.NodeAddr()
	roles, _ := r.Context().Value(chatRolesKey{}).([]Role)
	now := time.Now().Unix()
	if in.Op == "list" {
		var rows []device
		if db.Where("wallet = ? AND node = ? AND remember_until > ?", wallet, node, now).Find(&rows).Error != nil {
			w.WriteHeader(503)
			return
		}
		setup := e.Router.externalSetup
		writeJSON(w, 200, map[string]any{"enabled": true, "devices": rows, "node": setup.Node, "download": setup.canDownload(), "now": now})
		return
	}
	if in.Op == "installer" {
		file, ok := e.Router.externalSetup.installer()
		if !ok {
			w.WriteHeader(404)
			return
		}
		writeJSON(w, 200, map[string]any{"file": file})
		return
	}
	if in.Op == "review" || in.Op == "claim" || in.Op == "finish" || in.Op == "reject" {
		var op operation
		var d device
		if db.Where("id = ? AND wallet = ? AND expires > ?", in.ID, wallet, now).Take(&op).Error != nil ||
			db.Where("id = ? AND node = ? AND wallet = ?", op.Device, node, wallet).Take(&d).Error != nil || !d.active(now) || !d.allows("write") {
			w.WriteHeader(403)
			return
		}
		var a chatAction
		if json.Unmarshal([]byte(op.Action), &a) != nil {
			w.WriteHeader(409)
			return
		}
		if _, ok := e.Router.chatTools(roles)[a.Name]; !ok {
			w.WriteHeader(403)
			return
		}
		before, after := "pending", ""
		switch in.Op {
		case "claim":
			after = "processing"
		case "reject":
			after = "rejected"
		case "finish":
			if !slices.Contains([]string{"completed", "failed", "cancelled", "submitted"}, in.State) {
				w.WriteHeader(400)
				return
			}
			before, after = "processing", in.State
		}
		if after != "" {
			if db.Model(&op).Where("state = ? AND expires > ?", before, now).Updates(map[string]any{"state": after}).RowsAffected != 1 {
				w.WriteHeader(409)
				return
			}
			op.State = after
			e.audit(r, d, "REVIEW_"+strings.ToUpper(after), a.Name)
		}
		writeJSON(w, 200, map[string]any{"action": a, "state": op.State, "client": d.Client, "expires": op.Expires})
		return
	}
	var d device
	if in.ID == "" || db.Where("id = ? AND node = ?", in.ID, node).Take(&d).Error != nil || (d.Wallet != "" && d.Wallet != wallet) {
		w.WriteHeader(404)
		return
	}
	if in.Op == "revoke" && d.Wallet == wallet {
		if err := db.Transaction(func(tx *gorm.DB) error {
			if tx.Delete(&d).RowsAffected != 1 {
				return gorm.ErrRecordNotFound
			}
			return tx.Where("device = ?", d.ID).Delete(&operation{}).Error
		}); err != nil {
			w.WriteHeader(409)
			return
		}
		e.audit(r, d, "REVOKED", "")
		writeJSON(w, 200, map[string]bool{"ok": true})
		return
	}
	if in.Op == "edit" && d.Wallet == wallet && d.RememberUntil > now {
		d.Challenge = randomID()
		d.ChallengeUntil = now + 600
		if db.Model(&d).Updates(map[string]any{"challenge": d.Challenge, "challenge_until": d.ChallengeUntil}).RowsAffected != 1 {
			w.WriteHeader(409)
			return
		}
	} else if d.ChallengeUntil <= now || len(d.Challenge) < 8 || d.Challenge[:8] != in.Code {
		w.WriteHeader(403)
		return
	}
	if in.Op == "deny" {
		// The link stops working; permissions given earlier stay as they were.
		if db.Model(&d).Where("challenge = ?", d.Challenge).Updates(map[string]any{"challenge": "", "challenge_until": 0}).RowsAffected != 1 {
			w.WriteHeader(409)
			return
		}
		d.Wallet = wallet
		e.audit(r, d, "DENIED", "")
		writeJSON(w, 200, map[string]bool{"ok": true})
		return
	}
	options := e.choices(roles)
	if in.Op == "view" || in.Op == "edit" {
		writeJSON(w, 200, map[string]any{"device": d, "choices": options, "tools": e.toolInfo(options), "code": d.Challenge[:8], "now": now})
		return
	}
	if (in.Op != "message" && in.Op != "authorize") || len(in.Grants) == 0 {
		w.WriteHeader(400)
		return
	}
	for _, g := range in.Grants {
		if _, ok := options[g]; !ok {
			w.WriteHeader(403)
			return
		}
	}
	slices.Sort(in.Grants)
	b, _ := json.Marshal(slices.Compact(in.Grants))
	message := d.message(wallet, string(b))
	if in.Op == "message" {
		writeJSON(w, 200, map[string]string{"message": message})
		return
	}
	match, err := walletauth.VerifyPersonalSign(message, in.Signature, wallet)
	if err != nil || !match {
		w.WriteHeader(403)
		return
	}
	end := d.RememberUntil
	if end <= now {
		end = now + remember
	}
	if db.Model(&d).Where("challenge = ? AND challenge_until > ?", d.Challenge, now).Updates(map[string]any{
		"wallet": wallet, "grants": string(b), "remember_until": end, "access_until": min(end, now+access), "challenge": "", "challenge_until": 0,
	}).RowsAffected != 1 {
		w.WriteHeader(409)
		return
	}
	d.Wallet = wallet
	e.audit(r, d, "AUTHORIZED", "")
	writeJSON(w, 200, map[string]bool{"ok": true})
}
