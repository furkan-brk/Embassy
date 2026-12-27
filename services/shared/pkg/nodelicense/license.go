// Package nodelicense compiles and verifies offline, Node-bound entitlements.
package nodelicense

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"
)

const MaxFileSize = 1 << 20
const signingDomain = "agent-tale/node-license/v1\x00"

// Mode says how much of a module is available.
type Mode string

const (
	Disabled Mode = "disabled"
	Internal Mode = "internal"
	ReadOnly Mode = "read_only"
	Full     Mode = "full"
)

// Module is a part of a product that can be licensed.
type Module struct {
	Code     string   `json:"code"`
	Product  string   `json:"product"`
	Requires []string `json:"requires,omitempty"`
}

// Grant gives one module for a time, with limits.
type Grant struct {
	Module          string           `json:"module"`
	Mode            Mode             `json:"mode"`
	InternalProduct string           `json:"internal_product,omitempty"`
	StartsAt        time.Time        `json:"starts_at"`
	EndsAt          *time.Time       `json:"ends_at,omitempty"`
	Limits          map[string]int64 `json:"limits,omitempty"`
}

// Package is a fixed revision of a set of grants.
type Package struct {
	ID       string  `json:"id"`
	Revision uint64  `json:"revision"`
	Grants   []Grant `json:"grants"`
}

// Identity names the organisation and node a licence belongs to.
type Identity struct {
	OrganizationID string `json:"organization_id"`
	NodeID         string `json:"node_id"`
}

// Subscription says until when updates and support are included.
type Subscription struct {
	PurchasedVersion string     `json:"purchased_version"`
	UpdatesUntil     *time.Time `json:"updates_until,omitempty"`
	SupportUntil     *time.Time `json:"support_until,omitempty"`
}

// Contract is what a customer bought: a package and the changes to it.
type Contract struct {
	Identity
	LicenseID       string       `json:"license_id"`
	Revision        uint64       `json:"revision"`
	PackageID       string       `json:"package_id"`
	PackageRevision uint64       `json:"package_revision"`
	Platform        Subscription `json:"platform"`
	Overrides       []Grant      `json:"overrides,omitempty"`
}

// Entitlement is a grant together with the module it was issued for.
type Entitlement struct {
	Grant
	Definition Module `json:"definition"`
}

// License is the signed file a node reads.
type License struct {
	Contract
	SchemaVersion int           `json:"schema_version"`
	KeyID         string        `json:"key_id"`
	Modules       []Entitlement `json:"modules"`
}

type envelope struct {
	Payload   []byte `json:"payload"`
	Signature []byte `json:"signature"`
}

var (
	ErrSignature = errors.New("invalid license signature")
	ErrIdentity  = errors.New("license belongs to another organization or Node")
)

// Issue selects an exact package revision and snapshots the granted module definitions.
func Issue(catalog []Module, packages []Package, contract Contract, keyID string, key ed25519.PrivateKey) ([]byte, error) {
	if len(key) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid signing key")
	}
	definitions := make(map[string]Module, len(catalog))
	for _, module := range catalog {
		if blank(module.Code) || blank(module.Product) || definitions[module.Code].Code != "" {
			return nil, fmt.Errorf("invalid or duplicate module %q", module.Code)
		}
		definitions[module.Code] = module
	}
	var selected *Package
	for _, p := range packages {
		if p.ID == contract.PackageID && p.Revision == contract.PackageRevision {
			if selected != nil {
				return nil, errors.New("duplicate package revision")
			}
			selected = &p
		}
	}
	if selected == nil {
		return nil, errors.New("contract package revision is unavailable")
	}
	grants := map[string]Grant{}
	for _, set := range [][]Grant{selected.Grants, contract.Overrides} {
		seen := map[string]bool{}
		for _, grant := range set {
			if seen[grant.Module] || definitions[grant.Module].Code == "" {
				return nil, fmt.Errorf("unknown or duplicate grant %q", grant.Module)
			}
			seen[grant.Module] = true
			if grant.Mode == Disabled {
				delete(grants, grant.Module)
			} else {
				grants[grant.Module] = grant
			}
		}
	}
	contract.Overrides = nil
	l := License{Contract: contract, SchemaVersion: 1, KeyID: keyID}
	for _, code := range slices.Sorted(maps.Keys(grants)) {
		l.Modules = append(l.Modules, Entitlement{Grant: grants[code], Definition: definitions[code]})
	}
	if err := l.validate(); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(l)
	if err != nil {
		return nil, err
	}
	signed, err := json.MarshalIndent(envelope{Payload: payload, Signature: ed25519.Sign(key, signable(payload))}, "", "  ")
	if len(signed) > MaxFileSize {
		return nil, errors.New("license file too large")
	}
	return signed, err
}

// Verify checks the signature and that the licence belongs to identity.
func Verify(data []byte, identity Identity, trusted map[string]ed25519.PublicKey) (License, error) {
	var l License
	var file envelope
	if err := Decode(data, &file); err != nil {
		return l, err
	}
	if err := Decode(file.Payload, &l); err != nil {
		return License{}, err
	}
	key := trusted[l.KeyID]
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, signable(file.Payload), file.Signature) {
		return License{}, ErrSignature
	}
	if l.Identity != identity {
		return License{}, ErrIdentity
	}
	if err := l.validate(); err != nil {
		return License{}, err
	}
	return l, nil
}

func (l License) validate() error {
	if l.SchemaVersion != 1 || blank(l.LicenseID) || blank(l.NodeID) || blank(l.OrganizationID) ||
		blank(l.PackageID) || l.PackageRevision == 0 || l.Revision == 0 || blank(l.KeyID) ||
		blank(l.Platform.PurchasedVersion) || len(l.Overrides) != 0 {
		return errors.New("invalid license metadata")
	}
	grants := make(map[string]Entitlement, len(l.Modules))
	for _, grant := range l.Modules {
		if blank(grant.Module) || grant.Definition.Code != grant.Module || blank(grant.Definition.Product) ||
			grants[grant.Module].Module != "" || grant.StartsAt.IsZero() ||
			(grant.EndsAt != nil && !grant.EndsAt.After(grant.StartsAt)) {
			return fmt.Errorf("invalid module grant %q", grant.Module)
		}
		switch grant.Mode {
		case Full, ReadOnly:
			if grant.InternalProduct != "" {
				return fmt.Errorf("unexpected internal product for %q", grant.Module)
			}
		case Internal:
			if blank(grant.InternalProduct) {
				return fmt.Errorf("missing internal product for %q", grant.Module)
			}
		default:
			return fmt.Errorf("invalid mode for %q", grant.Module)
		}
		for name, value := range grant.Limits {
			if blank(name) || value < 0 {
				return fmt.Errorf("invalid limit %q for %q", name, grant.Module)
			}
		}
		grants[grant.Module] = grant
	}
	for _, grant := range l.Modules {
		product := grant.Definition.Product
		if grant.Mode == Internal {
			product = grant.InternalProduct
		}
		for _, code := range grant.Definition.Requires {
			required := grants[code]
			wrongMode := (required.Mode == Internal && required.InternalProduct != product) ||
				(required.Mode == ReadOnly && grant.Mode != ReadOnly)
			shorter := required.EndsAt != nil && (grant.EndsAt == nil || required.EndsAt.Before(*grant.EndsAt))
			if required.Module == "" || code == grant.Module || wrongMode || required.StartsAt.After(grant.StartsAt) || shorter {
				return fmt.Errorf("module %q requires compatible %q", grant.Module, code)
			}
		}
	}
	return nil
}

// Decode rejects oversized files, unknown fields and trailing JSON values.
func Decode(data []byte, dest any) error {
	if len(data) > MaxFileSize {
		return errors.New("license input too large")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(dest); err != nil {
		return err
	}
	if err := d.Decode(new(json.RawMessage)); err != io.EOF {
		return errors.New("license input must contain one JSON value")
	}
	return nil
}

func signable(payload []byte) []byte { return append([]byte(signingDomain), payload...) }
func blank(value string) bool        { return strings.TrimSpace(value) == "" }
