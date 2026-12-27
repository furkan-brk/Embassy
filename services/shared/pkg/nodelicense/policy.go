// Answers whether the licence covers a product or module now.

package nodelicense

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

const (
	AgentWorkspace   = "at.workspace"
	AgentRuntime     = "at.agents"
	AgentParty       = "at.party"
	AgentLore        = "at.lore"
	AgentLegend      = "at.legend"
	AgentMission     = "at.mission"
	AgentMarket      = "at.market"
	AgentModels      = "at.models"
	FinterBusiness   = "ft.business"
	FinterInsights   = "ft.insights"
	FinterCampaign   = "ft.campaign"
	FinterApproval   = "ft.approval"
	EmbassyNode      = "em.node"
	EmbassyTools     = "em.tools"
	EmbassyAgreement = "em.agreement"
	EmbassyDelivery  = "em.delivery"
)

// Action is what a request wants to do with a module.
type Action string

const (
	Read   Action = "read"
	Export Action = "export"
	Change Action = "change"
)

var (
	ErrDenied      = errors.New("Node module right required")
	ErrUnavailable = errors.New("Node license unavailable")
)

// Guard reads the current verified file for each operation, so expiry and
// renewal apply without restarting a service. A nil Guard is legacy mode.
type Guard struct {
	load func() (License, error)
	now  func() time.Time
}

// NewGuard returns a guard that reads the licence with load on every check.
func NewGuard(load func() (License, error), now func() time.Time) *Guard {
	if now == nil {
		now = time.Now
	}
	return &Guard{load: load, now: now}
}

// FromEnv enables the guard when any license setting is supplied. Incomplete
// configuration fails closed when a protected operation is attempted.
func FromEnv(getenv func(string) string) *Guard {
	path := getenv("NODE_LICENSE_FILE")
	trust := getenv("NODE_LICENSE_TRUST_FILE")
	org := getenv("NODE_LICENSE_ORGANIZATION")
	if path == "" && trust == "" && org == "" {
		return nil
	}
	node := Identity{OrganizationID: org, NodeID: getenv("PLATFORM_NODE_ID")}
	return NewGuard(func() (License, error) {
		if path == "" || trust == "" || blank(node.NodeID) || blank(node.OrganizationID) {
			return License{}, ErrUnavailable
		}
		f, err := os.Open(trust)
		if err != nil {
			return License{}, err
		}
		defer f.Close()
		raw, err := readLicense(f)
		if err != nil {
			return License{}, err
		}
		var keys map[string]ed25519.PublicKey
		if err := Decode(raw, &keys); err != nil {
			return License{}, err
		}
		return (Store{Path: path, Node: node, Trusted: keys}).Current()
	}, nil)
}

// Check refuses action when the licence does not cover module now.
func (g *Guard) Check(module string, action Action) error {
	return g.check(module, action, "")
}

// CheckService is for in-process calls and authenticated service entry points.
// The product is fixed by the caller's server wiring.
func (g *Guard) CheckService(module string, action Action, product string) error {
	if product == "" {
		return ErrDenied
	}
	return g.check(module, action, product)
}

func (g *Guard) check(module string, action Action, product string) error {
	if g == nil {
		return nil
	}
	l, err := g.load()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return l.check(g.now(), module, action, product)
}

func (l License) check(now time.Time, module string, action Action, product string) error {
	for _, grant := range l.Modules {
		if grant.Module != module || now.Before(grant.StartsAt) {
			continue
		}
		if grant.Mode == Internal && (product == "" || grant.InternalProduct != product) {
			break
		}
		if grant.Mode == Disabled {
			break
		}
		switch action {
		case Read, Export:
			return nil
		case Change:
			if grant.Mode != ReadOnly && (grant.EndsAt == nil || now.Before(*grant.EndsAt)) {
				return nil
			}
		}
		break
	}
	return ErrDenied
}

func productModule(product string) string {
	switch product {
	case "agent-tale":
		return AgentWorkspace
	case "finter":
		return FinterBusiness
	case "embassy":
		return EmbassyNode
	default:
		return ""
	}
}

// CheckProduct is Check for the module a product cannot run without.
func (g *Guard) CheckProduct(product string, action Action) error {
	return g.Check(productModule(product), action)
}

// VisibleProducts intersects existing Workspace rights with the public
// entry-module license. Internal grants never advertise a product in the UI.
func (g *Guard) VisibleProducts(products []string) ([]string, error) {
	if g == nil {
		return products, nil
	}
	l, err := g.load()
	if err != nil {
		return nil, ErrUnavailable
	}
	now := g.now()
	out := slices.DeleteFunc(slices.Clone(products), func(product string) bool {
		return l.check(now, productModule(product), Read, "") != nil
	})
	return out, nil
}
