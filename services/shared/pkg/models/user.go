// Users.

package models

import "time"

// User is an account, with a wallet or an e-mail address.
type User struct {
	WalletAddress string `gorm:"primaryKey;column:wallet_address" json:"wallet_address"`
	// Nonce is auth material: never serialized to clients (a leaked in-flight
	// nonce is signable). NonceIssuedAt bounds its lifetime — see
	// auth-service's nonceExpiry.
	Nonce         string    `gorm:"column:nonce" json:"-"`
	NonceIssuedAt time.Time `gorm:"column:nonce_issued_at" json:"-"`
	// Credits defaults to 0: the welcome bonus is granted explicitly in code
	// only after real authentication (see WelcomeBonusGranted). A non-zero DB
	// default would hand credits to any row created before a signature is
	// verified, and GORM's zero-value handling makes `Credits: 0` on Create
	// fall back to that default.
	Credits int64 `gorm:"column:credits;default:0" json:"credits"`
	// WelcomeBonusGranted makes the one-time signup bonus idempotent across
	// every auth path (wallet, Google, email/password).
	WelcomeBonusGranted bool      `gorm:"column:welcome_bonus_granted;default:false" json:"-"`
	Username            string    `gorm:"column:username;default:''" json:"username"`
	Bio                 string    `gorm:"column:bio;default:''" json:"bio"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`

	// Circle Developer-Controlled Wallets — auto-provisioned identity wallet
	// for Google-only accounts (see services/shared/pkg/circle). Address is
	// address/identity only, unrelated to the on-chain credit economy.
	// CircleIdempotencyKey is generated once and persisted BEFORE the create
	// call so a retried provisioning attempt reuses the same Circle
	// idempotency key instead of risking a duplicate wallet.
	CircleIdempotencyKey string `gorm:"column:circle_idempotency_key;default:''" json:"-"`
	CircleWalletID       string `gorm:"column:circle_wallet_id;default:''" json:"-"`
	CircleWalletAddress  string `gorm:"column:circle_wallet_address;default:''" json:"circle_wallet_address,omitempty"`

	// EmbassyWallet* is a second Circle wallet, an EOA, that signs in to
	// Embassy nodes and signs their approvals (auth-service/embassy_wallet.go).
	// The wallet above is a smart account, whose signatures nodes reject.
	EmbassyIdempotencyKey string `gorm:"column:embassy_idempotency_key;default:''" json:"-"`
	EmbassyWalletID       string `gorm:"column:embassy_wallet_id;default:''" json:"-"`
	EmbassyWalletAddress  string `gorm:"column:embassy_wallet_address;default:''" json:"embassy_wallet_address,omitempty"`

	// Email/password accounts (no on-chain wallet) — same synthetic
	// wallet_address convention as Google-only accounts (see
	// auth-service/auth/service.go emailWalletPrefix). PasswordHash is bcrypt
	// and never serialized.
	Email        string `gorm:"column:email;default:''" json:"email,omitempty"`
	PasswordHash string `gorm:"column:password_hash;default:''" json:"-"`
}

// EmbassySignature records one signature made with a user's Embassy wallet.
type EmbassySignature struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	WalletAddress string    `gorm:"column:wallet_address;index" json:"wallet_address"`
	Signer        string    `gorm:"column:signer" json:"signer"`
	Kind          string    `gorm:"column:kind" json:"kind"` // "Login" or the EIP-712 type
	Digest        string    `gorm:"column:digest" json:"digest"`
	Origin        string    `gorm:"column:origin" json:"origin"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"created_at"`
}
