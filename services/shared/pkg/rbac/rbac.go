// Package rbac resolves platform roles (admin, operator) for a wallet.
//
// Two sources, unioned: the ADMIN_WALLETS env list (bootstrap admins, always
// admin, cannot be revoked at runtime) and the user_roles table (granted and
// revoked by an admin). Every role change is written to user_role_events in
// the same transaction.
//
// Lookups are cached per wallet for CacheTTL, so a revoke takes effect on
// other replicas within that window. A database error never grants a role:
// the wallet then has its env roles only.
package rbac

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CacheTTL bounds how stale a cached role set may be.
const CacheTTL = 30 * time.Second

// Known roles; Grant rejects anything else.
var Known = []string{models.RoleAdmin, models.RoleOperator}

var (
	ErrUnknownRole = errors.New("rbac: unknown role")
	ErrBadWallet   = errors.New("rbac: wallet must be a 0x address")
	// ErrEnvRole: the role comes from ADMIN_WALLETS and cannot be revoked here.
	ErrEnvRole = errors.New("rbac: role is set by ADMIN_WALLETS")
)

// Resolver answers role questions. Safe for concurrent use.
type Resolver struct {
	db        func() *gorm.DB
	envAdmins map[string]bool
	now       func() time.Time

	mu    sync.Mutex
	cache map[string]cached
}

type cached struct {
	roles []string
	at    time.Time
}

// New returns a resolver. db is called per lookup so a service can pass
// func() *gorm.DB { return database.DB } before the pool is up; nil (or a
// nil result) means env roles only.
func New(db func() *gorm.DB, envAdmins []string) *Resolver {
	r := &Resolver{db: db, envAdmins: map[string]bool{}, now: time.Now, cache: map[string]cached{}}
	for _, w := range envAdmins {
		if w = normalize(w); w != "" {
			r.envAdmins[w] = true
		}
	}
	return r
}

func normalize(w string) string { return strings.ToLower(strings.TrimSpace(w)) }

func validWallet(w string) bool {
	return len(w) == 42 && strings.HasPrefix(w, "0x")
}

// IsEnvAdmin reports whether wallet is in ADMIN_WALLETS.
func (r *Resolver) IsEnvAdmin(wallet string) bool { return r.envAdmins[normalize(wallet)] }

// Roles returns wallet's roles, sorted (admin first when present).
func (r *Resolver) Roles(wallet string) []string {
	w := normalize(wallet)
	if w == "" {
		return nil
	}
	r.mu.Lock()
	if c, ok := r.cache[w]; ok && r.now().Sub(c.at) < CacheTTL {
		r.mu.Unlock()
		return slices.Clone(c.roles)
	}
	r.mu.Unlock()

	set := map[string]bool{}
	if r.envAdmins[w] {
		set[models.RoleAdmin] = true
	}
	if db := r.handle(); db != nil {
		var rows []string
		if err := db.Model(&models.UserRole{}).Where("wallet = ?", w).Pluck("role", &rows).Error; err == nil {
			for _, role := range rows {
				set[role] = true
			}
		}
	}
	roles := make([]string, 0, len(set))
	for _, k := range Known {
		if set[k] {
			roles = append(roles, k)
		}
	}
	r.mu.Lock()
	r.cache[w] = cached{roles: roles, at: r.now()}
	r.mu.Unlock()
	return slices.Clone(roles)
}

// Has reports whether wallet holds role.
func (r *Resolver) Has(wallet, role string) bool { return slices.Contains(r.Roles(wallet), role) }

// IsAdmin is the predicate middleware.AdminOnly takes.
func (r *Resolver) IsAdmin(wallet string) bool { return r.Has(wallet, models.RoleAdmin) }

// IsOperator: operators and admins.
func (r *Resolver) IsOperator(wallet string) bool {
	roles := r.Roles(wallet)
	return slices.Contains(roles, models.RoleOperator) || slices.Contains(roles, models.RoleAdmin)
}

func (r *Resolver) handle() *gorm.DB {
	if r.db == nil {
		return nil
	}
	return r.db()
}

func (r *Resolver) forget(wallet string) {
	r.mu.Lock()
	delete(r.cache, wallet)
	r.mu.Unlock()
}

// Grant gives wallet a role. Granting a role it already has is a no-op
// (no audit row).
func (r *Resolver) Grant(ctx context.Context, actor, wallet, role string) error {
	w, a := normalize(wallet), normalize(actor)
	if err := check(w, role); err != nil {
		return err
	}
	db := r.handle()
	if db == nil {
		return errors.New("rbac: no database")
	}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).
			Create(&models.UserRole{Wallet: w, Role: role, GrantedBy: a})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		return tx.Create(&models.UserRoleEvent{Wallet: w, Role: role, Action: "grant", Actor: a}).Error
	})
	r.forget(w)
	return err
}

// Revoke removes a granted role. Env admins cannot be revoked here.
func (r *Resolver) Revoke(ctx context.Context, actor, wallet, role string) error {
	w, a := normalize(wallet), normalize(actor)
	if err := check(w, role); err != nil {
		return err
	}
	if role == models.RoleAdmin && r.envAdmins[w] {
		return ErrEnvRole
	}
	db := r.handle()
	if db == nil {
		return errors.New("rbac: no database")
	}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Where("wallet = ? AND role = ?", w, role).Delete(&models.UserRole{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		return tx.Create(&models.UserRoleEvent{Wallet: w, Role: role, Action: "revoke", Actor: a}).Error
	})
	r.forget(w)
	return err
}

func check(wallet, role string) error {
	if !validWallet(wallet) {
		return ErrBadWallet
	}
	if !slices.Contains(Known, role) {
		return fmt.Errorf("%w: %q", ErrUnknownRole, role)
	}
	return nil
}

// Member is one row of the role list: a wallet and where its role comes from.
type Member struct {
	Wallet    string     `json:"wallet"`
	Role      string     `json:"role"`
	Source    string     `json:"source"` // "env" | "granted"
	GrantedBy string     `json:"granted_by,omitempty"`
	GrantedAt *time.Time `json:"granted_at,omitempty"`
}

// List returns every role holder: env admins first, then granted rows.
func (r *Resolver) List(ctx context.Context) ([]Member, error) {
	out := make([]Member, 0, len(r.envAdmins))
	envs := make([]string, 0, len(r.envAdmins))
	for w := range r.envAdmins {
		envs = append(envs, w)
	}
	slices.Sort(envs)
	for _, w := range envs {
		out = append(out, Member{Wallet: w, Role: models.RoleAdmin, Source: "env"})
	}
	db := r.handle()
	if db == nil {
		return out, nil
	}
	var rows []models.UserRole
	if err := db.WithContext(ctx).Order("role, wallet").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.Role == models.RoleAdmin && r.envAdmins[row.Wallet] {
			continue // already listed as env
		}
		at := row.CreatedAt
		out = append(out, Member{Wallet: row.Wallet, Role: row.Role, Source: "granted", GrantedBy: row.GrantedBy, GrantedAt: &at})
	}
	return out, nil
}

// Events returns the newest role changes first.
func (r *Resolver) Events(ctx context.Context, limit int) ([]models.UserRoleEvent, error) {
	db := r.handle()
	if db == nil {
		return nil, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows []models.UserRoleEvent
	err := db.WithContext(ctx).Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}
