// Encrypts report content before it is written to disk.

package embassy

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/agenttale/shared/pkg/cryptox"
)

// Sealer encrypts report content at rest (F-EXE-03). The node derives the
// key from its vault, so a copied state directory without the passphrase
// holds no report data.
type Sealer interface {
	Seal(plain []byte) ([]byte, error)
	Open(sealed []byte) ([]byte, error)
}

// ErrSealed: a sealed report could not be opened (locked vault, wrong key).
var ErrSealed = errors.New("embassy: report content is sealed and cannot be opened")

var reportAAD = []byte("embassy-report-content/v1")

// KeySealer is AES-256-GCM with a key fetched per call, so a locked vault
// fails closed instead of a key living in memory.
type KeySealer struct {
	Key func() ([]byte, error)
}

func (k KeySealer) Seal(plain []byte) ([]byte, error) {
	key, err := k.Key()
	if err != nil {
		return nil, err
	}
	return cryptox.SealWithKey(key, plain, reportAAD)
}

func (k KeySealer) Open(sealed []byte) ([]byte, error) {
	key, err := k.Key()
	if err != nil {
		return nil, err
	}
	return cryptox.OpenWithKey(key, sealed, reportAAD)
}

type sealedContent struct {
	Summary    string `json:"summary"`
	OutputJSON string `json:"output_json"`
	RerunNote  string `json:"rerun_note,omitempty"`
}

// sealReport moves the content fields into Sealed.
func sealReport(s Sealer, r *Report) error {
	if s == nil || (r.Sealed == "" && r.Summary == "" && r.OutputJSON == "" && r.RerunNote == "") {
		return nil
	}
	plain, err := json.Marshal(sealedContent{Summary: r.Summary, OutputJSON: r.OutputJSON, RerunNote: r.RerunNote})
	if err != nil {
		return err
	}
	ct, err := s.Seal(plain)
	if err != nil {
		return fmt.Errorf("embassy: seal report: %w", err)
	}
	r.Sealed = base64.StdEncoding.EncodeToString(ct)
	r.Summary, r.OutputJSON, r.RerunNote = "", "", ""
	return nil
}

// openReport fills the content fields back in from Sealed.
func openReport(s Sealer, r *Report) error {
	if r.Sealed == "" {
		return nil
	}
	if s == nil {
		return ErrSealed
	}
	ct, err := base64.StdEncoding.DecodeString(r.Sealed)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSealed, err)
	}
	plain, err := s.Open(ct)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSealed, err)
	}
	var c sealedContent
	if err := json.Unmarshal(plain, &c); err != nil {
		return fmt.Errorf("%w: %v", ErrSealed, err)
	}
	r.Summary, r.OutputJSON, r.RerunNote, r.Sealed = c.Summary, c.OutputJSON, c.RerunNote, ""
	return nil
}
