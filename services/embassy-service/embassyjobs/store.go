// Database stores for job keys, encrypted blobs and job lookups.

package embassyjobs

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/agenttale/shared/pkg/embassydb"
	"math/big"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ── Keyring persistence ────────────────────────────────────────────────────

// KeyringStore persists an embassycrypto.Keyring in embassy_node_keys. Private
// keys are sealed with the KEK (EMBASSY_KEY_ENCRYPTION_KEY), which never sits
// in the database (ADR §6.3): a DB dump alone yields no key.
type KeyringStore struct {
	DB  *gorm.DB
	KEK string
}

// Load restores a keyring with the given retention (grace, blobTTL).
func (s *KeyringStore) Load(ctx context.Context, grace, blobTTL time.Duration) (*embassycrypto.Keyring, error) {
	if s.KEK == "" {
		return nil, ErrNoKEK
	}
	var rows []models.EmbassyNodeKey
	if err := s.DB.WithContext(ctx).Order("version").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("embassyjobs: load node keys: %w", err)
	}
	var recs []embassycrypto.KeyRecord
	var compromised []uint32
	for _, r := range rows {
		if r.Compromised {
			compromised = append(compromised, r.Version)
		}
		if r.SealedPriv == "" {
			continue
		}
		priv, err := embassycrypto.OpenPrivateKey(r.SealedPriv, r.Version, s.KEK)
		if err != nil {
			return nil, fmt.Errorf("embassyjobs: open node key v%d: %w", r.Version, err)
		}
		rec := embassycrypto.KeyRecord{Version: r.Version, Priv: priv}
		if r.RotatedAt != nil {
			rec.RotatedOutAt = *r.RotatedAt
		}
		recs = append(recs, rec)
	}
	kr := embassycrypto.NewKeyring(grace, blobTTL)
	kr.Restore(recs, compromised)
	return kr, nil
}

// Save writes the keyring's current view. Versions the keyring no longer
// holds are either kept as compromised tombstones (SealedPriv emptied, so the
// reject(6) rule survives restarts) or deleted (pruned after retention).
func (s *KeyringStore) Save(ctx context.Context, kr *embassycrypto.Keyring) error {
	if s.KEK == "" {
		return ErrNoKEK
	}
	held := map[uint32]bool{}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, r := range kr.Snapshot() {
			held[r.Version] = true
			sealed, err := embassycrypto.SealPrivateKey(r.Priv, r.Version, s.KEK)
			if err != nil {
				return err
			}
			pub, err := r.Priv.Public()
			if err != nil {
				return err
			}
			row := models.EmbassyNodeKey{Version: r.Version, EncPubKey: pub.Hex(), SealedPriv: sealed, State: models.EmbassyKeyCurrent}
			if !r.RotatedOutAt.IsZero() {
				at := r.RotatedOutAt
				row.RotatedAt, row.State = &at, models.EmbassyKeyRetired
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "version"}},
				DoUpdates: clause.AssignmentColumns([]string{"enc_pub_key", "sealed_priv", "state", "rotated_at", "updated_at"}),
			}).Create(&row).Error; err != nil {
				return err
			}
		}
		var rows []models.EmbassyNodeKey
		if err := tx.Find(&rows).Error; err != nil {
			return err
		}
		for _, r := range rows {
			switch {
			case held[r.Version]:
			case kr.IsCompromised(r.Version):
				if err := tx.Model(&models.EmbassyNodeKey{}).Where("version = ?", r.Version).
					Updates(map[string]any{"sealed_priv": "", "compromised": true, "state": models.EmbassyKeyRetired}).Error; err != nil {
					return err
				}
			default:
				if err := tx.Delete(&models.EmbassyNodeKey{}, "version = ?", r.Version).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Rotate generates a new X25519 key under version (the keyVersion the
// registry will report after rotateKey/register — #20 performs that write),
// installs it and persists the keyring. Returns the new public key.
func (s *KeyringStore) Rotate(ctx context.Context, kr *embassycrypto.Keyring, version uint32, compromised bool, now time.Time) (embassycrypto.PublicKey, error) {
	priv, err := embassycrypto.GenerateKey(nil)
	if err != nil {
		return embassycrypto.PublicKey{}, err
	}
	pub, err := priv.Public()
	if err != nil {
		return embassycrypto.PublicKey{}, err
	}
	if err := kr.Rotate(version, priv, compromised, now); err != nil {
		return embassycrypto.PublicKey{}, err
	}
	return pub, s.Save(ctx, kr)
}

// ── Blob catalog (embassyblob.Catalog over embassy_blobs) ──────────────────

// DBCatalog is the GORM-backed embassyblob.Catalog.
type DBCatalog struct{ DB *gorm.DB }

func blobHex(id [32]byte) string { return hex.EncodeToString(id[:]) }

func (c *DBCatalog) Insert(ctx context.Context, r embassyblob.Record) error {
	row := models.EmbassyBlob{BlobID: blobHex(r.BlobID), Kind: uint8(r.Kind), Hash: blobHex(r.Hash),
		Size: r.Size, CreatedAt: r.CreatedAt.UTC()}
	if r.JobID != nil {
		s := r.JobID.String()
		row.JobID = &s
	}
	res := c.DB.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&row)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return embassyblob.ErrDuplicate
	}
	return nil
}

func (c *DBCatalog) Get(ctx context.Context, id [32]byte) (embassyblob.Record, error) {
	var row models.EmbassyBlob
	err := c.DB.WithContext(ctx).Where("blob_id = ?", blobHex(id)).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return embassyblob.Record{}, embassyblob.ErrNotFound
	}
	if err != nil {
		return embassyblob.Record{}, err
	}
	return recordFromRow(row)
}

func recordFromRow(row models.EmbassyBlob) (embassyblob.Record, error) {
	r := embassyblob.Record{Kind: embassyblob.Kind(row.Kind), Size: row.Size, CreatedAt: row.CreatedAt}
	id, err1 := hex32(row.BlobID)
	h, err2 := hex32(row.Hash)
	if err1 != nil || err2 != nil {
		return r, errors.New("embassyjobs: corrupt blob row")
	}
	r.BlobID, r.Hash = id, h
	if row.JobID != nil {
		r.JobID, _ = new(big.Int).SetString(*row.JobID, 10)
	}
	if row.TerminalAt != nil {
		r.TerminalAt = *row.TerminalAt
	}
	return r, nil
}

func (c *DBCatalog) BindJob(ctx context.Context, id [32]byte, jobID *big.Int) error {
	return c.update(ctx, id, map[string]any{"job_id": jobID.String()})
}

func (c *DBCatalog) MarkTerminal(ctx context.Context, id [32]byte, at time.Time) error {
	return c.update(ctx, id, map[string]any{"terminal_at": at.UTC()})
}

func (c *DBCatalog) update(ctx context.Context, id [32]byte, fields map[string]any) error {
	res := c.DB.WithContext(ctx).Model(&models.EmbassyBlob{}).Where("blob_id = ?", blobHex(id)).Updates(fields)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return embassyblob.ErrNotFound
	}
	return nil
}

func (c *DBCatalog) Expired(ctx context.Context, cutoff time.Time, limit int) ([]embassyblob.Record, error) {
	var rows []models.EmbassyBlob
	cutoff = cutoff.UTC()
	err := c.DB.WithContext(ctx).
		Where("(terminal_at IS NOT NULL AND terminal_at <= ?) OR (job_id IS NULL AND terminal_at IS NULL AND created_at <= ?)", cutoff, cutoff).
		Order("created_at").Limit(limit).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]embassyblob.Record, 0, len(rows))
	for _, row := range rows {
		r, err := recordFromRow(row)
		if err != nil {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

func (c *DBCatalog) Delete(ctx context.Context, id [32]byte) error {
	return c.DB.WithContext(ctx).Delete(&models.EmbassyBlob{}, "blob_id = ?", blobHex(id)).Error
}

// ── Job lookup for the blob endpoint ───────────────────────────────────────

// DBJobLookup is the embassyblob.JobLookup over embassy_jobs: the blob
// endpoint checks state and blob ownership from this node's own job rows,
// never with a chain read per request (ADR §6.2).
type DBJobLookup struct {
	DB   *gorm.DB
	Self common.Address
}

func (l *DBJobLookup) LookupJob(ctx context.Context, jobID *big.Int) (embassyblob.JobInfo, bool, error) {
	row, err := embassydb.NewJobs(l.DB).FirstByChainID(ctx, jobID.String())
	if errors.Is(err, embassydb.ErrNotFound) {
		return embassyblob.JobInfo{}, false, nil
	}
	if err != nil {
		return embassyblob.JobInfo{}, false, err
	}
	info := embassyblob.JobInfo{State: parseChainState(row.ChainState)}
	if !common.IsHexAddress(row.Peer) {
		return embassyblob.JobInfo{}, false, nil
	}
	peer := common.HexToAddress(row.Peer)
	if row.Direction == models.EmbassyJobOut {
		info.From, info.To = l.Self, peer
	} else {
		info.From, info.To = peer, l.Self
	}
	info.PayloadBlobID, _ = hex32(row.PayloadBlobID)
	if row.ResultBlobID != "" {
		info.ResultBlobID, _ = hex32(row.ResultBlobID)
	}
	if row.TerminalAt != nil {
		info.TerminalAt = *row.TerminalAt
	}
	return info, true, nil
}

func parseChainState(s string) chain.JobState {
	for st := chain.JobStateNone; st <= chain.JobStateCompleted; st++ {
		if st.String() == s {
			return st
		}
	}
	return chain.JobStateNone
}

func hex32(s string) ([32]byte, error) {
	var out [32]byte
	b, err := hex.DecodeString(strings.TrimPrefix(s, "0x"))
	if err != nil || len(b) != 32 {
		return out, errors.New("want 32 bytes of hex")
	}
	copy(out[:], b)
	return out, nil
}
