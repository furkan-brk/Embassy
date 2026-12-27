// Signed audit export, and the check of one.

package embassydb

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Signed audit export (F-STO-09, plan §7): the entries as JSON or CSV plus a
// manifest signed with the node's Ed25519 peer key from the keyring vault.
// Anyone holding the node's public key can check the bundle offline with
// VerifySignedExport: signature, content hash, and the hash chain of the
// exported entries themselves.

// ExportSigner is the keyring capability the export needs (keyring.Vault).
type ExportSigner interface {
	Sign(p embassyports.KeyPurpose, msg []byte) ([]byte, error)
	PublicKey(p embassyports.KeyPurpose) ([]byte, error)
}

// ExportManifest is what the signature covers (as JCS bytes).
type ExportManifest struct {
	Format        string `json:"format"` // json | jsonl | csv
	Count         int    `json:"count"`
	FirstIdx      int64  `json:"first_idx"`
	LastIdx       int64  `json:"last_idx"`
	HeadHash      string `json:"head_hash"`      // entry_hash of LastIdx
	ContentSHA256 string `json:"content_sha256"` // of Content
	ExportedAt    int64  `json:"exported_at"`    // unix ms
	FormatVersion int    `json:"format_version"`
}

// SignedExport is the evidence bundle.
type SignedExport struct {
	Manifest  ExportManifest `json:"manifest"`
	Content   string         `json:"content"`    // JSON array, JSONL lines, or CSV text
	PublicKey string         `json:"public_key"` // Ed25519, base64
	Signature string         `json:"signature"`  // over JCS(manifest), base64
}

// ErrExportFormat: format is not json, jsonl, or csv.
var ErrExportFormat = errors.New("embassydb: export format must be json, jsonl, or csv")

func encodeJSONL(entries []embassyports.AuditEntry) (string, error) {
	var b bytes.Buffer
	for i, e := range entries {
		raw, err := json.Marshal(e)
		if err != nil {
			return "", err
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		b.Write(raw)
	}
	return b.String(), nil
}

func decodeJSONL(s string) ([]embassyports.AuditEntry, error) {
	if len(bytes.TrimSpace([]byte(s))) == 0 {
		return nil, nil
	}
	lines := bytes.Split([]byte(s), []byte("\n"))
	out := make([]embassyports.AuditEntry, 0, len(lines))
	for _, line := range lines {
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			continue
		}
		var e embassyports.AuditEntry
		if err := json.Unmarshal(trimmed, &e); err != nil {
			return nil, fmt.Errorf("embassydb: export JSONL: %w", err)
		}
		out = append(out, e)
	}
	return out, nil
}

var csvHeader = []string{"idx", "ts", "event_type", "actor", "payload_refs", "prev_hash", "entry_hash"}

func encodeCSV(entries []embassyports.AuditEntry) (string, error) {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	_ = w.Write(csvHeader)
	for _, e := range entries {
		refs, err := json.Marshal(refsOf(e.PayloadRefs))
		if err != nil {
			return "", err
		}
		_ = w.Write([]string{strconv.FormatInt(e.Idx, 10), strconv.FormatInt(e.Ts, 10), e.EventType, e.Actor,
			string(refs), e.PrevHash, e.EntryHash})
	}
	w.Flush()
	return b.String(), w.Error()
}

func decodeCSV(s string) ([]embassyports.AuditEntry, error) {
	recs, err := csv.NewReader(bytes.NewReader([]byte(s))).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 || len(recs[0]) != len(csvHeader) {
		return nil, errors.New("embassydb: export CSV has no header")
	}
	out := make([]embassyports.AuditEntry, 0, len(recs)-1)
	for _, r := range recs[1:] {
		if len(r) != len(csvHeader) {
			return nil, errors.New("embassydb: export CSV row has the wrong width")
		}
		idx, err1 := strconv.ParseInt(r[0], 10, 64)
		ts, err2 := strconv.ParseInt(r[1], 10, 64)
		refs := map[string]string{}
		err3 := json.Unmarshal([]byte(r[4]), &refs)
		if err := errors.Join(err1, err2, err3); err != nil {
			return nil, fmt.Errorf("embassydb: export CSV row: %w", err)
		}
		out = append(out, embassyports.AuditEntry{Idx: idx, Ts: ts, EventType: r[2], Actor: r[3],
			PayloadRefs: refs, PrevHash: r[5], EntryHash: r[6]})
	}
	return out, nil
}

// ExportSigned exports the entries matching q (oldest first) in format and
// signs the manifest with the vault's peer-ed25519 key.
func (l *AuditLog) ExportSigned(ctx context.Context, q embassyports.AuditFilter, format string, signer ExportSigner) (SignedExport, error) {
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "jsonl" && format != "csv" {
		return SignedExport{}, ErrExportFormat
	}
	if signer == nil {
		return SignedExport{}, errors.New("embassydb: export needs a signer (keyring vault)")
	}
	q.Descending = false // Signed manifests always follow chain order.
	entries, err := l.Query(ctx, q)
	if err != nil {
		return SignedExport{}, err
	}
	var content string
	switch format {
	case "json":
		raw, err := json.Marshal(entries)
		if err != nil {
			return SignedExport{}, err
		}
		content = string(raw)
	case "jsonl":
		if content, err = encodeJSONL(entries); err != nil {
			return SignedExport{}, err
		}
	case "csv":
		if content, err = encodeCSV(entries); err != nil {
			return SignedExport{}, err
		}
	}
	sum := sha256.Sum256([]byte(content))
	m := ExportManifest{Format: format, Count: len(entries), ContentSHA256: hex.EncodeToString(sum[:]),
		ExportedAt: l.now().UTC().UnixMilli(), FormatVersion: AuditFormatVersion}
	if n := len(entries); n > 0 {
		m.FirstIdx, m.LastIdx, m.HeadHash = entries[0].Idx, entries[n-1].Idx, entries[n-1].EntryHash
	}
	msg, err := canon.Canonicalize(m)
	if err != nil {
		return SignedExport{}, err
	}
	sig, err := signer.Sign(embassyports.PurposePeerSigning, msg)
	if err != nil {
		return SignedExport{}, fmt.Errorf("embassydb: sign export: %w", err)
	}
	pub, err := signer.PublicKey(embassyports.PurposePeerSigning)
	if err != nil {
		return SignedExport{}, err
	}
	return SignedExport{Manifest: m, Content: content, PublicKey: base64.StdEncoding.EncodeToString(pub),
		Signature: base64.StdEncoding.EncodeToString(sig)}, nil
}

// VerifySignedExport checks a bundle offline. wantPub, when non-empty, pins
// the node's public key (otherwise the bundle's own key is used and the
// caller must compare it with the registry). Besides the signature and the
// content hash, each exported entry's hash is recomputed and, for a
// contiguous export, every prev_hash must link to the entry before it.
func VerifySignedExport(b SignedExport, wantPub []byte) error {
	pub, err := base64.StdEncoding.DecodeString(b.PublicKey)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("embassydb: export public key is malformed")
	}
	if len(wantPub) > 0 && !bytes.Equal(pub, wantPub) {
		return errors.New("embassydb: export is signed by another key")
	}
	sig, err := base64.StdEncoding.DecodeString(b.Signature)
	if err != nil {
		return errors.New("embassydb: export signature is malformed")
	}
	msg, err := canon.Canonicalize(b.Manifest)
	if err != nil {
		return err
	}
	if !ed25519.Verify(pub, msg, sig) {
		return errors.New("embassydb: export signature does not verify")
	}
	sum := sha256.Sum256([]byte(b.Content))
	if hex.EncodeToString(sum[:]) != b.Manifest.ContentSHA256 {
		return errors.New("embassydb: export content does not match the signed hash")
	}
	var entries []embassyports.AuditEntry
	switch b.Manifest.Format {
	case "json":
		if err := json.Unmarshal([]byte(b.Content), &entries); err != nil {
			return fmt.Errorf("embassydb: export JSON: %w", err)
		}
	case "jsonl":
		if entries, err = decodeJSONL(b.Content); err != nil {
			return err
		}
	case "csv":
		if entries, err = decodeCSV(b.Content); err != nil {
			return err
		}
	default:
		return ErrExportFormat
	}
	if len(entries) != b.Manifest.Count {
		return errors.New("embassydb: export entry count does not match the manifest")
	}
	for i, e := range entries {
		prev, err := parseHash(e.PrevHash)
		if err != nil {
			return err
		}
		_, eh, err := computeEntry(prev, e.Idx, e.Ts, e.EventType, e.Actor, e.PayloadRefs, b.Manifest.FormatVersion)
		if err != nil || hexHash(eh) != e.EntryHash {
			return fmt.Errorf("embassydb: exported entry %d does not hash to its entry_hash", e.Idx)
		}
		if i > 0 && entries[i-1].Idx+1 == e.Idx && entries[i-1].EntryHash != e.PrevHash {
			return fmt.Errorf("embassydb: exported entry %d does not link to %d", e.Idx, entries[i-1].Idx)
		}
	}
	if n := len(entries); n > 0 && entries[n-1].EntryHash != b.Manifest.HeadHash {
		return errors.New("embassydb: export head hash does not match the last entry")
	}
	return nil
}
