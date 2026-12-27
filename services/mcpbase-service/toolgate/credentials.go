// Encrypted credentials of the services behind the tools.

package toolgate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/atomicfs"
	"github.com/agenttale/shared/pkg/cryptox"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Upstream credentials at rest (F-MCP-04): one AES-256-GCM sealed file in the
// state directory. The 32-byte key comes from the node's KeyringVault
// (KeyringCredentialKey), so the secret is never on disk in plain text and is
// unreadable while the vault is locked.

// CredentialKeyFunc returns the 32-byte sealing key.
type CredentialKeyFunc func() ([]byte, error)

// MACer is the KeyringVault capability the key derivation needs.
type MACer interface {
	MAC(p embassyports.KeyPurpose, msg []byte) ([]byte, error)
}

// credentialKeyLabel domain-separates this derivation from JWT signing (the
// JWT HMAC key is the only symmetric key in the vault today; HMAC with a
// distinct label yields an independent key — ADR-K01 purpose separation).
const credentialKeyLabel = "agent-tale/embassy/tool-credentials/v1"

// KeyringCredentialKey derives the sealing key from the unlocked vault.
func KeyringCredentialKey(v MACer) CredentialKeyFunc {
	return func() ([]byte, error) {
		return v.MAC(embassyports.PurposeSession, []byte(credentialKeyLabel))
	}
}

// CredentialStore keeps one credential per upstream service id.
type CredentialStore struct {
	store *atomicfs.Store
	key   CredentialKeyFunc
}

const credentialFile = "tool-credentials.sealed"

var credentialAAD = []byte("embassy-tool-credentials")

// ErrNoCredentialKey: no key function (vault not wired / locked).
var ErrNoCredentialKey = errors.New("toolgate: credential store has no key (keyring locked or not configured)")

// OpenCredentialStore uses dir for the sealed file.
func OpenCredentialStore(dir string, key CredentialKeyFunc) (*CredentialStore, error) {
	st, err := atomicfs.New(dir)
	if err != nil {
		return nil, err
	}
	return &CredentialStore{store: st, key: key}, nil
}

type sealedCred struct {
	Header string `json:"h"`
	Value  string `json:"v"`
}

func (s *CredentialStore) load(ctx context.Context) (map[string]sealedCred, error) {
	raw, err := s.store.Read(ctx, credentialFile)
	if errors.Is(err, embassyports.ErrNotFound) {
		return map[string]sealedCred{}, nil
	}
	if err != nil {
		return nil, err
	}
	key, err := s.keyBytes()
	if err != nil {
		return nil, err
	}
	plain, err := cryptox.OpenWithKey(key, raw, credentialAAD)
	if err != nil {
		return nil, fmt.Errorf("toolgate: open credentials: %w", err)
	}
	out := map[string]sealedCred{}
	if err := json.Unmarshal(plain, &out); err != nil {
		return nil, fmt.Errorf("toolgate: corrupt credentials: %w", err)
	}
	return out, nil
}

func (s *CredentialStore) keyBytes() ([]byte, error) {
	if s.key == nil {
		return nil, ErrNoCredentialKey
	}
	k, err := s.key()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoCredentialKey, err)
	}
	if len(k) != 32 {
		return nil, fmt.Errorf("%w: key must be 32 bytes", ErrNoCredentialKey)
	}
	return k, nil
}

// Put seals header/value for service (value "" deletes it).
func (s *CredentialStore) Put(ctx context.Context, service string, c Credential) error {
	service = strings.TrimSpace(service)
	if service == "" {
		return errors.New("toolgate: service id is required")
	}
	all, err := s.load(ctx)
	if err != nil {
		return err
	}
	if c.Empty() {
		delete(all, service)
	} else {
		all[service] = sealedCred{Header: c.Header, Value: c.value}
	}
	plain, _ := json.Marshal(all)
	key, err := s.keyBytes()
	if err != nil {
		return err
	}
	sealed, err := cryptox.SealWithKey(key, plain, credentialAAD)
	if err != nil {
		return err
	}
	return s.store.Write(ctx, credentialFile, sealed)
}

// Source returns an Executor.Credentials function for service.
func (s *CredentialStore) Source(service string) func(ctx context.Context) (Credential, error) {
	return func(ctx context.Context) (Credential, error) { return s.Get(ctx, service) }
}

// Get returns the credential for service (Empty when none).
func (s *CredentialStore) Get(ctx context.Context, service string) (Credential, error) {
	all, err := s.load(ctx)
	if err != nil {
		return Credential{}, err
	}
	c, ok := all[service]
	if !ok {
		return Credential{}, nil
	}
	return NewCredential(c.Header, c.Value), nil
}
