// Protects the blob endpoint against replayed signatures and too many
// requests.

package embassyjobs

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/redisx"
	"github.com/ethereum/go-ethereum/common"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Shared (multi-replica) implementations of the blob endpoint's replay guard
// and per-wallet rate limiter (E9 #19, ADR §6.2). The in-memory ones in
// embassyblob stay the default (EMBASSY_BLOB_GUARD=memory); "db" uses the
// node database, "redis" uses REDIS_URL.
//
// Failure policy: a replay guard that cannot reach its store answers "used"
// (fail closed — the fetch gets the same 404 and the client retries with a
// fresh signature); a rate limiter falls back to an in-process window (fail
// open to per-replica limiting, like middleware.RateLimiter).

const guardTimeout = 250 * time.Millisecond

func sigKey(sig [32]byte) string { return hex.EncodeToString(sig[:]) }

// ── DB ─────────────────────────────────────────────────────────────────────

// DBReplayGuard records consumed signature hashes in embassy_blob_sig_used.
type DBReplayGuard struct{ DB *gorm.DB }

func (g *DBReplayGuard) Use(sig [32]byte, expiresAt, now time.Time) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*guardTimeout)
	defer cancel()
	db := g.DB.WithContext(ctx)
	_ = db.Where("expires_at < ?", now.UTC()).Delete(&models.EmbassyBlobSigUsed{}).Error
	res := db.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.EmbassyBlobSigUsed{SigHash: sigKey(sig), ExpiresAt: expiresAt.UTC()})
	if res.Error != nil {
		log.Printf("[embassyjobs] blob replay guard (db): %v — refusing", res.Error)
		return false
	}
	return res.RowsAffected == 1
}

// DBRateLimiter is a fixed-window per-wallet counter in embassy_rate_buckets.
type DBRateLimiter struct {
	DB       *gorm.DB
	Limit    int
	Window   time.Duration
	Fallback *embassyblob.MemRateLimiter
}

// NewDBRateLimiter allows limit fetches per wallet per window across replicas.
func NewDBRateLimiter(db *gorm.DB, limit int, window time.Duration) *DBRateLimiter {
	return &DBRateLimiter{DB: db, Limit: limit, Window: window, Fallback: embassyblob.NewMemRateLimiter(limit, window)}
}

func (l *DBRateLimiter) Allow(wallet common.Address, now time.Time) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*guardTimeout)
	defer cancel()
	db := l.DB.WithContext(ctx)
	slot := now.UTC().UnixNano() / int64(l.Window)
	key := fmt.Sprintf("blob:%s:%d", strings.ToLower(wallet.Hex()), slot)
	exp := time.Unix(0, (slot+1)*int64(l.Window)).UTC()
	_ = db.Where("expires_at < ?", now.UTC()).Delete(&models.EmbassyRateBucket{}).Error
	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.Assignments(map[string]any{"count": gorm.Expr("embassy_rate_buckets.count + 1")}),
	}).Create(&models.EmbassyRateBucket{Key: key, Count: 1, ExpiresAt: exp}).Error
	var row models.EmbassyRateBucket
	if err == nil {
		err = db.Where("key = ?", key).Take(&row).Error
	}
	if err != nil {
		log.Printf("[embassyjobs] blob rate limit (db): %v — in-process fallback", err)
		return l.Fallback.Allow(wallet, now)
	}
	return row.Count <= l.Limit
}

// ── Redis ──────────────────────────────────────────────────────────────────

// RedisReplayGuard: SET NX with the signature's remaining validity as TTL.
type RedisReplayGuard struct{ Client *redis.Client }

func (g *RedisReplayGuard) Use(sig [32]byte, expiresAt, now time.Time) bool {
	ttl := expiresAt.Sub(now)
	if ttl <= 0 {
		ttl = time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), guardTimeout)
	defer cancel()
	ok, err := g.Client.SetNX(ctx, "embassy:blobsig:"+sigKey(sig), 1, ttl).Result()
	if err != nil {
		log.Printf("[embassyjobs] blob replay guard (redis): %v — refusing", err)
		return false
	}
	return ok
}

var blobWindowScript = redis.NewScript(`
local count = redis.call('INCR', KEYS[1])
if redis.call('PTTL', KEYS[1]) == -1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return count
`)

// RedisRateLimiter: fixed window per wallet under the shared ratelimit: prefix.
type RedisRateLimiter struct {
	Client   *redis.Client
	Limit    int
	Window   time.Duration
	Fallback *embassyblob.MemRateLimiter
}

// NewRedisRateLimiter allows limit fetches per wallet in each window,
// counted in Redis.
func NewRedisRateLimiter(c *redis.Client, limit int, window time.Duration) *RedisRateLimiter {
	return &RedisRateLimiter{Client: c, Limit: limit, Window: window, Fallback: embassyblob.NewMemRateLimiter(limit, window)}
}

func (l *RedisRateLimiter) Allow(wallet common.Address, now time.Time) bool {
	ctx, cancel := context.WithTimeout(context.Background(), guardTimeout)
	defer cancel()
	key := redisx.RateLimitKey("embassy-blob", strings.ToLower(wallet.Hex()))
	n, err := blobWindowScript.Run(ctx, l.Client, []string{key}, l.Window.Milliseconds()).Int64()
	if err != nil {
		log.Printf("[embassyjobs] blob rate limit (redis): %v — in-process fallback", err)
		return l.Fallback.Allow(wallet, now)
	}
	return n <= int64(l.Limit)
}

// BlobGuards picks the replay guard + rate limiter for mode
// (memory | db | redis). redisURL is only read for "redis".
func BlobGuards(mode string, db *gorm.DB, redisURL string, rpm int) (embassyblob.ReplayGuard, embassyblob.RateLimiter, error) {
	if rpm <= 0 {
		rpm = 120
	}
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "memory":
		return embassyblob.NewMemReplayGuard(), embassyblob.NewMemRateLimiter(rpm, time.Minute), nil
	case "db":
		return &DBReplayGuard{DB: db}, NewDBRateLimiter(db, rpm, time.Minute), nil
	case "redis":
		c, err := redisx.NewClient(redisURL, nil)
		if err != nil {
			return nil, nil, err
		}
		if c == nil {
			return nil, nil, fmt.Errorf("EMBASSY_BLOB_GUARD=redis needs REDIS_URL")
		}
		return &RedisReplayGuard{Client: c}, NewRedisRateLimiter(c, rpm, time.Minute), nil
	}
	return nil, nil, fmt.Errorf("EMBASSY_BLOB_GUARD must be memory, db or redis (got %q)", mode)
}
