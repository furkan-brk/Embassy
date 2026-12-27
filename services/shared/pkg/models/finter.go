// All tables of Finter Tail.

package models

import (
	"time"

	"gorm.io/gorm"
)

// Finter Tail data model. Every table is prefixed finter_ and scoped by
// business_id. Times are UTC and money is int64 kuruş.
//
// Privacy rule: no table holds a card number, BIN, PAN suffix, cardholder name,
// customer name or e-mail. A paying card is known only by card_fp, an HMAC under
// the business's own pepper (see docs/mimari/rfc/finter-tail-ADR-K02-kart-parmak-izi.md).
//
// Columns ending in _enc hold envelope-encrypted values and never leave the API.
// Array and map columns use serializer:json so sqlite tests and PostgreSQL share
// one code path; jsonb columns are not queried with jsonb operators.

// Wallet columns here use size:320 because accounts without an on-chain wallet
// carry a synthetic "email:<address>" key, and an address can be 254 characters.
const (
	FinterRoleOwner   = "owner"
	FinterRoleManager = "manager"
	FinterRoleCashier = "cashier"

	// FinterFPKindMasked marks a fingerprint derived from BIN and PAN suffix.
	// The formula cannot be recomputed later because the inputs are not stored,
	// so a new formula needs a new kind value rather than a data migration.
	FinterFPKindMasked = "masked_v1"
	FinterFPKindPAR    = "par"

	FinterConsentProfiling    = "profiling"
	FinterConsentMarketingSMS = "marketing_sms"
	FinterConsentMarketingWA  = "marketing_wa"
)

// ---------------------------------------------------------------------------
// Tenancy
// ---------------------------------------------------------------------------

// FinterBusiness is the tenant. Deleting one is a soft delete; the row is purged
// after the retention window together with everything it owns.
type FinterBusiness struct {
	ID                 uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name               string `gorm:"column:name;not null;size:120" json:"name"`
	PepperEnc          string `gorm:"column:pepper_enc;not null;type:text" json:"-"`
	TaxNoEnc           string `gorm:"column:tax_no_enc;type:text" json:"-"`
	Timezone           string `gorm:"column:timezone;not null;size:64;default:'Europe/Istanbul'" json:"timezone"`
	BusinessDayStart   string `gorm:"column:business_day_start;not null;size:5;default:'00:00'" json:"business_day_start"`
	ConsentTextVersion string `gorm:"column:consent_text_version;size:32" json:"consent_text_version,omitempty"`
	IYSBrandCode       string `gorm:"column:iys_brand_code;size:32" json:"iys_brand_code,omitempty"`
	// ShortCode is the public part of the QR consent link (/r/<code>).
	ShortCode string `gorm:"column:short_code;size:16;index" json:"short_code,omitempty"`
	// Settings holds owner choices the agent and the campaigns read
	// (max discount, daily cap, channels, agent budget).
	Settings  map[string]any `gorm:"column:settings;type:jsonb;serializer:json" json:"settings,omitempty"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
}

func (FinterBusiness) TableName() string { return "finter_businesses" }

// FinterBranch is one location of a business.
type FinterBranch struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint      `gorm:"column:business_id;not null;index" json:"business_id"`
	Name       string    `gorm:"column:name;not null;size:120" json:"name"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FinterBranch) TableName() string { return "finter_branches" }

// FinterMember links an account to a business with a role. WalletAddress may be
// a synthetic email: or google: key, hence the size. An empty BranchIDs means
// every branch.
type FinterMember struct {
	BusinessID    uint      `gorm:"column:business_id;primaryKey;autoIncrement:false" json:"business_id"`
	WalletAddress string    `gorm:"column:wallet_address;primaryKey;size:320;index" json:"wallet_address"`
	Role          string    `gorm:"column:role;not null;size:16" json:"role"`
	BranchIDs     []uint    `gorm:"column:branch_ids;type:text;serializer:json" json:"branch_ids"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FinterMember) TableName() string { return "finter_members" }

// FinterMemberInvite is a single-use invitation. Only the token's hash is kept,
// so the link can be shown once and never recovered.
type FinterMemberInvite struct {
	ID         uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint       `gorm:"column:business_id;not null;index" json:"business_id"`
	TokenHash  string     `gorm:"column:token_hash;not null;size:64;uniqueIndex" json:"-"`
	Role       string     `gorm:"column:role;not null;size:16" json:"role"`
	BranchIDs  []uint     `gorm:"column:branch_ids;type:text;serializer:json" json:"branch_ids"`
	CreatedBy  string     `gorm:"column:created_by;not null;size:320" json:"created_by"`
	ExpiresAt  time.Time  `gorm:"column:expires_at;not null" json:"expires_at"`
	UsedAt     *time.Time `gorm:"column:used_at" json:"used_at,omitempty"`
	UsedBy     string     `gorm:"column:used_by;size:320" json:"used_by,omitempty"`
	RevokedAt  *time.Time `gorm:"column:revoked_at" json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (FinterMemberInvite) TableName() string { return "finter_member_invites" }

// FinterTerminal is one fiscal cash register (ÖKC). A register Finter first
// hears about from a sale is created with NeedsMapping set and parked on the
// business's first branch until the owner assigns it.
type FinterTerminal struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID   uint      `gorm:"column:business_id;not null;uniqueIndex:idx_finter_terminal_serial,priority:1" json:"business_id"`
	BranchID     uint      `gorm:"column:branch_id;not null;index" json:"branch_id"`
	Name         string    `gorm:"column:name;size:120" json:"name"`
	SerialNo     string    `gorm:"column:serial_no;not null;size:64;uniqueIndex:idx_finter_terminal_serial,priority:2" json:"serial_no"`
	NeedsMapping bool      `gorm:"column:needs_mapping;not null;default:false" json:"needs_mapping"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FinterTerminal) TableName() string { return "finter_terminals" }

// FinterDevice is a paired till tablet. It authenticates with a device token
// rather than a user account, and only the token's hash is stored.
type FinterDevice struct {
	ID         uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint       `gorm:"column:business_id;not null;index" json:"business_id"`
	TerminalID uint       `gorm:"column:terminal_id;not null;index" json:"terminal_id"`
	Name       string     `gorm:"column:name;size:120" json:"name,omitempty"`
	TokenHash  string     `gorm:"column:token_hash;not null;size:64;uniqueIndex" json:"-"`
	PairedAt   time.Time  `gorm:"column:paired_at;not null" json:"paired_at"`
	LastSeenAt *time.Time `gorm:"column:last_seen_at" json:"last_seen_at,omitempty"`
	RevokedAt  *time.Time `gorm:"column:revoked_at" json:"revoked_at,omitempty"`
}

func (FinterDevice) TableName() string { return "finter_devices" }

// ---------------------------------------------------------------------------
// Ingest
// ---------------------------------------------------------------------------

// FinterSourceConnection is a business's link to a sales source such as Hugin.
// For Hugin's push model Finter issues the device key (X-ApiKey): only its hash
// is kept (KeyHash), KeyPrefix lets the owner recognise it. SecretEnc holds the
// optional credentials Finter uses to pull from the source.
type FinterSourceConnection struct {
	ID             uint            `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID     uint            `gorm:"column:business_id;not null;index" json:"business_id"`
	Source         string          `gorm:"column:source;not null;size:32" json:"source"`
	SecretEnc      string          `gorm:"column:secret_enc;type:text" json:"-"`
	KeyHash        string          `gorm:"column:key_hash;size:64;index" json:"-"`
	KeyPrefix      string          `gorm:"column:key_prefix;size:16" json:"key_prefix,omitempty"`
	Status         string          `gorm:"column:status;not null;size:16" json:"status"`
	Caps           map[string]bool `gorm:"column:caps;type:jsonb;serializer:json" json:"caps"`
	AuthFailures   int             `gorm:"column:auth_failures;not null;default:0" json:"auth_failures"`
	LastError      string          `gorm:"column:last_error;size:64" json:"last_error,omitempty"`
	LastSyncAt     *time.Time      `gorm:"column:last_sync_at" json:"last_sync_at,omitempty"`
	LastReceivedAt *time.Time      `gorm:"column:last_received_at" json:"last_received_at,omitempty"`
	CreatedAt      time.Time       `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time       `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// Source connection states (plan §3.9).
const (
	FinterSourcePending     = "pending"
	FinterSourceActive      = "active"
	FinterSourceNeedsReauth = "needs_reauth"
	FinterSourceRevoked     = "revoked"
)

func (FinterSourceConnection) TableName() string { return "finter_source_connections" }

// FinterSyncRun records one ingest pass. DroppedPII counts personal fields
// removed at the boundary; the values themselves are never recorded.
type FinterSyncRun struct {
	ID           uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID   uint       `gorm:"column:business_id;not null;index" json:"business_id"`
	ConnectionID uint       `gorm:"column:connection_id;not null;index" json:"connection_id"`
	Kind         string     `gorm:"column:kind;not null;size:16" json:"kind"`
	Status       string     `gorm:"column:status;not null;size:16" json:"status"`
	ReceiptsSeen int        `gorm:"column:receipts_seen;not null;default:0" json:"receipts_seen"`
	ReceiptsNew  int        `gorm:"column:receipts_new;not null;default:0" json:"receipts_new"`
	ReceiptsDup  int        `gorm:"column:receipts_dup;not null;default:0" json:"receipts_dup"`
	Partial      int        `gorm:"column:partial;not null;default:0" json:"partial"`
	ZReports     int        `gorm:"column:z_reports;not null;default:0" json:"z_reports"`
	Mapping      string     `gorm:"column:mapping;size:32" json:"mapping,omitempty"`
	DroppedPII   int        `gorm:"column:dropped_pii;not null;default:0" json:"dropped_pii"`
	ErrorCode    string     `gorm:"column:error_code;size:64" json:"error_code,omitempty"`
	StartedAt    time.Time  `gorm:"column:started_at;not null" json:"started_at"`
	FinishedAt   *time.Time `gorm:"column:finished_at" json:"finished_at,omitempty"`
}

func (FinterSyncRun) TableName() string { return "finter_sync_runs" }

// FinterProduct is a catalog entry. UnitCostKurus is entered by the owner and
// stays nil until then. VATRate is the percentage times 100 (10% is 1000).
type FinterProduct struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID    uint      `gorm:"column:business_id;not null;uniqueIndex:idx_finter_product_plu,priority:1" json:"business_id"`
	SourcePLU     string    `gorm:"column:source_plu;not null;size:128;uniqueIndex:idx_finter_product_plu,priority:2" json:"source_plu"`
	Name          string    `gorm:"column:name;not null;size:200" json:"name"`
	NameFolded    string    `gorm:"column:name_folded;not null;size:200;default:''" json:"-"`
	Department    string    `gorm:"column:department;size:64" json:"department,omitempty"`
	VATRate       int       `gorm:"column:vat_rate;not null;default:0" json:"vat_rate"`
	UnitCostKurus *int64    `gorm:"column:unit_cost" json:"unit_cost_kurus,omitempty"`
	MergedInto    *uint     `gorm:"column:merged_into;index" json:"merged_into,omitempty"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FinterProduct) TableName() string { return "finter_products" }

// FinterReceipt is one sale or refund. The unique index makes ingest idempotent.
type FinterReceipt struct {
	ID              uint                `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID      uint                `gorm:"column:business_id;not null;uniqueIndex:idx_finter_receipt_source,priority:1;index:idx_finter_receipt_date,priority:1" json:"business_id"`
	Source          string              `gorm:"column:source;not null;size:32;uniqueIndex:idx_finter_receipt_source,priority:2" json:"source"`
	SourceReceiptID string              `gorm:"column:source_receipt_id;not null;size:128;uniqueIndex:idx_finter_receipt_source,priority:3" json:"source_receipt_id"`
	BranchID        uint                `gorm:"column:branch_id;not null;index" json:"branch_id"`
	TerminalID      uint                `gorm:"column:terminal_id;not null;index" json:"terminal_id"`
	ReceiptNo       string              `gorm:"column:receipt_no;size:32" json:"receipt_no,omitempty"`
	ZNo             string              `gorm:"column:z_no;size:32" json:"z_no,omitempty"`
	SaleType        string              `gorm:"column:sale_type;size:32" json:"sale_type,omitempty"`
	Status          string              `gorm:"column:status;not null;size:16" json:"status"`
	SoldAt          time.Time           `gorm:"column:sold_at;not null;index:idx_finter_receipt_date,priority:2" json:"sold_at"`
	TotalKurus      int64               `gorm:"column:total_kurus;not null;default:0" json:"total_kurus"`
	DiscountKurus   int64               `gorm:"column:discount_kurus;not null;default:0" json:"discount_kurus"`
	RefundOf        *uint               `gorm:"column:refund_of;index" json:"refund_of,omitempty"`
	CustomerID      *uint               `gorm:"column:customer_id;index" json:"customer_id,omitempty"`
	CouponID        *uint               `gorm:"column:coupon_id;index" json:"coupon_id,omitempty"`
	CreatedAt       time.Time           `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	Lines           []FinterReceiptLine `gorm:"foreignKey:ReceiptID" json:"lines,omitempty"`
	Payments        []FinterPayment     `gorm:"foreignKey:ReceiptID" json:"payments,omitempty"`
}

func (FinterReceipt) TableName() string { return "finter_receipts" }

// FinterReceiptLine is one item on a receipt. QuantityMilli is the quantity
// times 1000, so 0.5 kg is 500. VATRate is the percentage times 100.
type FinterReceiptLine struct {
	ID             uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID     uint   `gorm:"column:business_id;not null;index" json:"business_id"`
	ReceiptID      uint   `gorm:"column:receipt_id;not null;index" json:"receipt_id"`
	ProductID      *uint  `gorm:"column:product_id;index" json:"product_id,omitempty"`
	QuantityMilli  int64  `gorm:"column:quantity_milli;not null;default:0" json:"quantity_milli"`
	UnitPriceKurus int64  `gorm:"column:unit_price_kurus;not null;default:0" json:"unit_price_kurus"`
	AmountKurus    int64  `gorm:"column:amount_kurus;not null;default:0" json:"amount_kurus"`
	DiscountKurus  int64  `gorm:"column:discount_kurus;not null;default:0" json:"discount_kurus"`
	VATRate        int    `gorm:"column:vat_rate;not null;default:0" json:"vat_rate"`
	Department     string `gorm:"column:department;size:64" json:"department,omitempty"`
}

func (FinterReceiptLine) TableName() string { return "finter_receipt_lines" }

// FinterPayment is one tender on a receipt. CardFP is the only card-derived
// value in the schema and is nil for cash or when the card fields were missing.
type FinterPayment struct {
	ID          uint    `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID  uint    `gorm:"column:business_id;not null;index:idx_finter_payment_fp,priority:1" json:"business_id"`
	ReceiptID   uint    `gorm:"column:receipt_id;not null;index" json:"receipt_id"`
	Method      string  `gorm:"column:method;not null;size:16" json:"method"`
	AmountKurus int64   `gorm:"column:amount_kurus;not null;default:0" json:"amount_kurus"`
	CardFP      *string `gorm:"column:card_fp;size:64;index:idx_finter_payment_fp,priority:2" json:"-"`
	FPKind      string  `gorm:"column:fp_kind;size:16" json:"-"`
	// SuffixTag lets the consent page match "the card ending 4821" to this
	// payment (ADR-K07 B) without storing the digits: 16 hex of an HMAC under
	// the business pepper.
	SuffixTag        string     `gorm:"column:suffix_tag;size:16;index" json:"-"`
	InstallmentCount int        `gorm:"column:installment_count;not null;default:0" json:"installment_count"`
	PaidAt           *time.Time `gorm:"column:paid_at" json:"paid_at,omitempty"`
}

func (FinterPayment) TableName() string { return "finter_payments" }

// FinterZReport is an end-of-day fiscal report. DriftPct compares its total with
// the receipts Finter holds for the same Z number.
type FinterZReport struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID    uint      `gorm:"column:business_id;not null;uniqueIndex:idx_finter_z_no,priority:1" json:"business_id"`
	TerminalID    uint      `gorm:"column:terminal_id;not null;uniqueIndex:idx_finter_z_no,priority:2" json:"terminal_id"`
	ZNo           string    `gorm:"column:z_no;not null;size:32;uniqueIndex:idx_finter_z_no,priority:3" json:"z_no"`
	ReportDate    time.Time `gorm:"column:report_date;not null" json:"report_date"`
	TotalKurus    int64     `gorm:"column:total_kurus;not null;default:0" json:"total_kurus"`
	ComputedKurus int64     `gorm:"column:computed_kurus;not null;default:0" json:"computed_kurus"`
	DriftPct      float64   `gorm:"column:drift_pct;not null;default:0" json:"drift_pct"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (FinterZReport) TableName() string { return "finter_z_reports" }

// ---------------------------------------------------------------------------
// Customer Inside
// ---------------------------------------------------------------------------

// FinterCustomer is a pseudonymous customer, shown only by Alias (for example
// "#A7"). PhoneEnc exists only after the customer gave consent. MergedInto points
// at the surviving row after an owner-approved merge.
type FinterCustomer struct {
	ID              uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID      uint       `gorm:"column:business_id;not null;uniqueIndex:idx_finter_customer_alias,priority:1;uniqueIndex:idx_finter_customer_fp,priority:1" json:"business_id"`
	Alias           string     `gorm:"column:alias;not null;size:16;uniqueIndex:idx_finter_customer_alias,priority:2" json:"alias"`
	CardFP          *string    `gorm:"column:card_fp;size:64;uniqueIndex:idx_finter_customer_fp,priority:2" json:"-"`
	FPKind          string     `gorm:"column:fp_kind;size:16" json:"fp_kind,omitempty"`
	FirstSeenAt     *time.Time `gorm:"column:first_seen_at" json:"first_seen_at,omitempty"`
	LastSeenAt      *time.Time `gorm:"column:last_seen_at" json:"last_seen_at,omitempty"`
	VisitCount      int        `gorm:"column:visit_count;not null;default:0" json:"visit_count"`
	TotalSpendKurus int64      `gorm:"column:total_spend_kurus;not null;default:0" json:"total_spend_kurus"`
	UsualHours      []int      `gorm:"column:usual_hours;type:text;serializer:json" json:"usual_hours"`
	FavProducts     []uint     `gorm:"column:fav_products;type:text;serializer:json" json:"fav_products"`
	RFMSegment      string     `gorm:"column:rfm_segment;size:32;index" json:"rfm_segment,omitempty"`
	RFMScore        string     `gorm:"column:rfm_score;size:8" json:"rfm_score,omitempty"`
	AvgGapDays      float64    `gorm:"column:avg_gap_days;not null;default:0" json:"avg_gap_days"`
	NextVisitAt     *time.Time `gorm:"column:next_visit_at" json:"next_visit_at,omitempty"`
	AvgBasketKurus  int64      `gorm:"column:avg_basket_kurus;not null;default:0" json:"avg_basket_kurus"`
	// PhoneHash finds a consenting customer by phone (withdrawal) without
	// decrypting every row: HMAC under the business pepper.
	PhoneHash        string    `gorm:"column:phone_hash;size:64;index" json:"-"`
	Ambiguous        bool      `gorm:"column:ambiguous;not null;default:false" json:"ambiguous"`
	AmbiguityCleared bool      `gorm:"column:ambiguity_cleared;not null;default:false" json:"ambiguity_cleared"`
	PhoneEnc         string    `gorm:"column:phone_enc;type:text" json:"-"`
	MergedInto       *uint     `gorm:"column:merged_into;index" json:"merged_into,omitempty"`
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FinterCustomer) TableName() string { return "finter_customers" }

// FinterCustomerDaily is the per-day rollup for one customer. Day is the
// business day as YYYY-MM-DD in the business's own timezone.
type FinterCustomerDaily struct {
	ID         uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint   `gorm:"column:business_id;not null;uniqueIndex:idx_finter_customer_day,priority:1" json:"business_id"`
	CustomerID uint   `gorm:"column:customer_id;not null;uniqueIndex:idx_finter_customer_day,priority:2" json:"customer_id"`
	Day        string `gorm:"column:day;not null;size:10;uniqueIndex:idx_finter_customer_day,priority:3" json:"day"`
	Visits     int    `gorm:"column:visits;not null;default:0" json:"visits"`
	SpendKurus int64  `gorm:"column:spend_kurus;not null;default:0" json:"spend_kurus"`
}

func (FinterCustomerDaily) TableName() string { return "finter_customer_daily" }

// FinterActivity is a note or event on a customer's timeline.
type FinterActivity struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint      `gorm:"column:business_id;not null;index" json:"business_id"`
	CustomerID uint      `gorm:"column:customer_id;not null;index" json:"customer_id"`
	Kind       string    `gorm:"column:kind;not null;size:32" json:"kind"`
	BodyEnc    string    `gorm:"column:body_enc;type:text" json:"-"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (FinterActivity) TableName() string { return "finter_activities" }

// ---------------------------------------------------------------------------
// Consent
// ---------------------------------------------------------------------------

// FinterConsent is the current consent state per customer and purpose.
type FinterConsent struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID  uint       `gorm:"column:business_id;not null;uniqueIndex:idx_finter_consent,priority:1" json:"business_id"`
	CustomerID  uint       `gorm:"column:customer_id;not null;uniqueIndex:idx_finter_consent,priority:2" json:"customer_id"`
	Purpose     string     `gorm:"column:purpose;not null;size:16;uniqueIndex:idx_finter_consent,priority:3" json:"purpose"`
	Status      string     `gorm:"column:status;not null;size:16" json:"status"`
	TextVersion string     `gorm:"column:text_version;size:32" json:"text_version,omitempty"`
	GrantedAt   *time.Time `gorm:"column:granted_at" json:"granted_at,omitempty"`
	WithdrawnAt *time.Time `gorm:"column:withdrawn_at" json:"withdrawn_at,omitempty"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FinterConsent) TableName() string { return "finter_consents" }

// FinterConsentEvent is the append-only proof of consent changes. IP address and
// user agent are kept only as hashes.
type FinterConsentEvent struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID  uint      `gorm:"column:business_id;not null;index" json:"business_id"`
	CustomerID  uint      `gorm:"column:customer_id;not null;index" json:"customer_id"`
	Purpose     string    `gorm:"column:purpose;not null;size:16" json:"purpose"`
	Action      string    `gorm:"column:action;not null;size:16" json:"action"`
	TextVersion string    `gorm:"column:text_version;size:32" json:"text_version,omitempty"`
	IPHash      string    `gorm:"column:ip_hash;size:64" json:"-"`
	UAHash      string    `gorm:"column:ua_hash;size:64" json:"-"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (FinterConsentEvent) TableName() string { return "finter_consent_events" }

// FinterConsentToken backs one consent attempt from the QR page. CustomerID is
// nil until the page has tied the attempt to a customer. The one-time code is
// kept only as a hash; the phone is sealed until consent is granted.
type FinterConsentToken struct {
	ID         uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint       `gorm:"column:business_id;not null;index" json:"business_id"`
	CustomerID *uint      `gorm:"column:customer_id;index" json:"customer_id,omitempty"`
	TokenHash  string     `gorm:"column:token_hash;not null;size:64;uniqueIndex" json:"-"`
	Kind       string     `gorm:"column:kind;size:16;not null;default:'grant'" json:"kind"`
	OTPHash    string     `gorm:"column:otp_hash;size:64" json:"-"`
	PhoneEnc   string     `gorm:"column:phone_enc;type:text" json:"-"`
	PhoneHash  string     `gorm:"column:phone_hash;size:64;index" json:"-"`
	Purposes   []string   `gorm:"column:purposes;type:text;serializer:json" json:"purposes"`
	Attempts   int        `gorm:"column:attempts;not null;default:0" json:"-"`
	ExpiresAt  time.Time  `gorm:"column:expires_at;not null" json:"expires_at"`
	UsedAt     *time.Time `gorm:"column:used_at" json:"used_at,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (FinterConsentToken) TableName() string { return "finter_consent_tokens" }

// ---------------------------------------------------------------------------
// Campaigns
// ---------------------------------------------------------------------------

// FinterRecommendation is one proposal shown to the owner. Version guards the
// decision with optimistic concurrency, so a double click cannot mint two
// coupons. ImpactKurus is always recomputed in Go, never taken from the agent.
type FinterRecommendation struct {
	ID               uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID       uint           `gorm:"column:business_id;not null;uniqueIndex:idx_finter_reco_dedupe,priority:1" json:"business_id"`
	DedupeKey        string         `gorm:"column:dedupe_key;not null;size:128;uniqueIndex:idx_finter_reco_dedupe,priority:2" json:"dedupe_key"`
	BranchID         *uint          `gorm:"column:branch_id;index" json:"branch_id,omitempty"`
	Family           string         `gorm:"column:family;not null;size:32" json:"family"`
	Kind             string         `gorm:"column:kind;not null;size:32" json:"kind"`
	TargetCustomerID *uint          `gorm:"column:target_customer_id;index" json:"target_customer_id,omitempty"`
	Status           string         `gorm:"column:status;not null;size:16;index" json:"status"`
	Version          int            `gorm:"column:version;not null;default:1" json:"version"`
	Evidence         map[string]any `gorm:"column:evidence;type:jsonb;serializer:json" json:"evidence"`
	Payload          map[string]any `gorm:"column:payload;type:jsonb;serializer:json" json:"payload"`
	ImpactKurus      int64          `gorm:"column:impact_kurus;not null;default:0" json:"impact_kurus"`
	// Title and Body are what the card says. They name customers only by
	// alias; the rails reject a card number, phone, e-mail or name.
	Title string `gorm:"column:title;size:200" json:"title"`
	Body  string `gorm:"column:body;size:1000" json:"body"`
	// Channel is where the campaign reaches the customer: till (at the
	// register, no message), sms or wa (remote, consent only).
	Channel       string     `gorm:"column:channel;size:16;not null;default:'till'" json:"channel"`
	Source        string     `gorm:"column:source;size:16;not null;default:'rule'" json:"source"`
	RuleVersion   string     `gorm:"column:rule_version;size:32" json:"rule_version,omitempty"`
	PromptVersion string     `gorm:"column:prompt_version;size:32" json:"prompt_version,omitempty"`
	DecideReason  string     `gorm:"column:decide_reason;size:200" json:"decide_reason,omitempty"`
	CampaignID    *uint      `gorm:"column:campaign_id;index" json:"campaign_id,omitempty"`
	DecidedBy     string     `gorm:"column:decided_by;size:320" json:"decided_by,omitempty"`
	DecidedAt     *time.Time `gorm:"column:decided_at" json:"decided_at,omitempty"`
	ExpiresAt     *time.Time `gorm:"column:expires_at" json:"expires_at,omitempty"`
	CreatedAt     time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FinterRecommendation) TableName() string { return "finter_recommendations" }

// FinterCampaign is an approved campaign.
type FinterCampaign struct {
	ID               uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID       uint           `gorm:"column:business_id;not null;index" json:"business_id"`
	RecommendationID *uint          `gorm:"column:recommendation_id;index" json:"recommendation_id,omitempty"`
	Name             string         `gorm:"column:name;not null;size:120" json:"name"`
	Kind             string         `gorm:"column:kind;not null;size:32" json:"kind"`
	Status           string         `gorm:"column:status;not null;size:16;index" json:"status"`
	Params           map[string]any `gorm:"column:params;type:jsonb;serializer:json" json:"params"`
	StartsAt         *time.Time     `gorm:"column:starts_at" json:"starts_at,omitempty"`
	EndsAt           *time.Time     `gorm:"column:ends_at" json:"ends_at,omitempty"`
	CreatedAt        time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FinterCampaign) TableName() string { return "finter_campaigns" }

// FinterCoupon is a coupon. Only the code's hash is stored.
type FinterCoupon struct {
	ID         uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint   `gorm:"column:business_id;not null;index" json:"business_id"`
	CampaignID uint   `gorm:"column:campaign_id;not null;index" json:"campaign_id"`
	CustomerID *uint  `gorm:"column:customer_id;index" json:"customer_id,omitempty"`
	CodeHash   string `gorm:"column:code_hash;not null;size:64;uniqueIndex" json:"-"`
	// CodeEnc lets the send path put the code in the customer's SMS; sealed
	// under FINTER_DATA_KEY, never returned by the API.
	CodeEnc       string     `gorm:"column:code_enc;type:text" json:"-"`
	Status        string     `gorm:"column:status;not null;size:16" json:"status"`
	DiscountKurus int64      `gorm:"column:discount_kurus;not null;default:0" json:"discount_kurus"`
	ExpiresAt     *time.Time `gorm:"column:expires_at" json:"expires_at,omitempty"`
	UsedAt        *time.Time `gorm:"column:used_at" json:"used_at,omitempty"`
	UsedReceiptID *uint      `gorm:"column:used_receipt_id;index" json:"used_receipt_id,omitempty"`
	CreatedAt     time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (FinterCoupon) TableName() string { return "finter_coupons" }

// FinterMessage is one outbound message attempt. It keeps the template key
// rather than the rendered text or the phone number. Status is 32 wide: the
// blocked_* outcomes ("blocked_no_consent") do not fit in 16.
type FinterMessage struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID  uint       `gorm:"column:business_id;not null;index" json:"business_id"`
	CampaignID  uint       `gorm:"column:campaign_id;not null;index" json:"campaign_id"`
	CustomerID  uint       `gorm:"column:customer_id;not null;index" json:"customer_id"`
	Channel     string     `gorm:"column:channel;not null;size:16" json:"channel"`
	TemplateKey string     `gorm:"column:template_key;size:64" json:"template_key,omitempty"`
	Status      string     `gorm:"column:status;not null;size:32" json:"status"`
	ProviderRef string     `gorm:"column:provider_ref;size:128" json:"provider_ref,omitempty"`
	ErrorCode   string     `gorm:"column:error_code;size:64" json:"error_code,omitempty"`
	SentAt      *time.Time `gorm:"column:sent_at" json:"sent_at,omitempty"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (FinterMessage) TableName() string { return "finter_messages" }

// FinterOutcome is one measured result of a campaign. IsControl marks the
// held-out group the campaign's lift is compared against.
type FinterOutcome struct {
	BranchID     *uint     `gorm:"column:branch_id;index" json:"branch_id,omitempty"`
	Channel      string    `gorm:"column:channel;size:24" json:"channel,omitempty"`
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID   uint      `gorm:"column:business_id;not null;index" json:"business_id"`
	CampaignID   uint      `gorm:"column:campaign_id;not null;index" json:"campaign_id"`
	CustomerID   *uint     `gorm:"column:customer_id;index" json:"customer_id,omitempty"`
	Kind         string    `gorm:"column:kind;not null;size:32" json:"kind"`
	IsControl    bool      `gorm:"column:is_control;not null;default:false" json:"is_control"`
	RevenueKurus int64     `gorm:"column:revenue_kurus;not null;default:0" json:"revenue_kurus"`
	MeasuredAt   time.Time `gorm:"column:measured_at;not null" json:"measured_at"`
}

func (FinterOutcome) TableName() string { return "finter_outcomes" }

// ---------------------------------------------------------------------------
// Agent and audit
// ---------------------------------------------------------------------------

// FinterAgentBinding records the hidden Agent Tale resources a business's agent
// runs on. OwnerKey is the synthetic finter:<business-id> owner of those
// resources, and each business has one binding.
type FinterAgentBinding struct {
	ID               uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID       uint      `gorm:"column:business_id;not null;uniqueIndex" json:"business_id"`
	OwnerKey         string    `gorm:"column:owner_key;not null;size:64" json:"owner_key"`
	AgentID          *uint     `gorm:"column:agent_id" json:"agent_id,omitempty"`
	ToolSetID        *uint     `gorm:"column:tool_set_id" json:"tool_set_id,omitempty"`
	LoreID           *uint     `gorm:"column:lore_id" json:"lore_id,omitempty"`
	LegendWorkflowID *uint     `gorm:"column:legend_workflow_id" json:"legend_workflow_id,omitempty"`
	Status           string    `gorm:"column:status;not null;size:16" json:"status"`
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FinterAgentBinding) TableName() string { return "finter_agent_bindings" }

// FinterAgentRun records one agent run and what it cost.
type FinterAgentRun struct {
	InstanceID uint       `gorm:"column:instance_id;not null;default:0" json:"instance_id,omitempty"`
	ID         uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint       `gorm:"column:business_id;not null;index" json:"business_id"`
	Trigger    string     `gorm:"column:trigger;not null;size:32" json:"trigger"`
	Status     string     `gorm:"column:status;not null;size:16" json:"status"`
	TokensIn   int        `gorm:"column:tokens_in;not null;default:0" json:"tokens_in"`
	TokensOut  int        `gorm:"column:tokens_out;not null;default:0" json:"tokens_out"`
	CostKurus  int64      `gorm:"column:cost_kurus;not null;default:0" json:"cost_kurus"`
	StartedAt  time.Time  `gorm:"column:started_at;not null" json:"started_at"`
	FinishedAt *time.Time `gorm:"column:finished_at" json:"finished_at,omitempty"`
}

func (FinterAgentRun) TableName() string { return "finter_agent_runs" }

// FinterShift is a staffing block entered by the owner. It holds a head count
// rather than names.
type FinterShift struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint      `gorm:"column:business_id;not null;index" json:"business_id"`
	BranchID   uint      `gorm:"column:branch_id;not null;index" json:"branch_id"`
	StartsAt   time.Time `gorm:"column:starts_at;not null" json:"starts_at"`
	EndsAt     time.Time `gorm:"column:ends_at;not null" json:"ends_at"`
	StaffCount int       `gorm:"column:staff_count;not null;default:0" json:"staff_count"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (FinterShift) TableName() string { return "finter_shifts" }

// FinterWasteLog is wasted stock entered by the owner. QuantityMilli is the
// quantity times 1000.
type FinterWasteLog struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID    uint      `gorm:"column:business_id;not null;index" json:"business_id"`
	BranchID      uint      `gorm:"column:branch_id;not null;index" json:"branch_id"`
	ProductID     uint      `gorm:"column:product_id;not null;index" json:"product_id"`
	Day           string    `gorm:"column:day;not null;size:10" json:"day"`
	QuantityMilli int64     `gorm:"column:quantity_milli;not null;default:0" json:"quantity_milli"`
	CostKurus     int64     `gorm:"column:cost_kurus;not null;default:0" json:"cost_kurus"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (FinterWasteLog) TableName() string { return "finter_waste_logs" }

// FinterAuditLog records who changed what. Metadata must not carry personal data.
type FinterAuditLog struct {
	ID         uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessID uint           `gorm:"column:business_id;not null;index:idx_finter_audit,priority:1" json:"business_id"`
	Actor      string         `gorm:"column:actor;not null;size:320" json:"actor"`
	Action     string         `gorm:"column:action;not null;size:64" json:"action"`
	TargetType string         `gorm:"column:target_type;size:32" json:"target_type,omitempty"`
	TargetID   string         `gorm:"column:target_id;size:64" json:"target_id,omitempty"`
	Metadata   map[string]any `gorm:"column:metadata;type:jsonb;serializer:json" json:"metadata"`
	CreatedAt  time.Time      `gorm:"column:created_at;autoCreateTime;index:idx_finter_audit,priority:2" json:"created_at"`
}

func (FinterAuditLog) TableName() string { return "finter_audit_log" }

// FinterModels lists every Finter table, for AutoMigrate.
func FinterModels() []any {
	return []any{
		&FinterBusiness{}, &FinterBranch{}, &FinterMember{}, &FinterMemberInvite{}, &FinterTerminal{}, &FinterDevice{},
		&FinterSourceConnection{}, &FinterSyncRun{}, &FinterProduct{}, &FinterReceipt{}, &FinterReceiptLine{}, &FinterPayment{}, &FinterZReport{},
		&FinterCustomer{}, &FinterCustomerDaily{}, &FinterActivity{},
		&FinterConsent{}, &FinterConsentEvent{}, &FinterConsentToken{},
		&FinterRecommendation{}, &FinterCampaign{}, &FinterCoupon{}, &FinterMessage{}, &FinterOutcome{},
		&FinterAgentBinding{}, &FinterAgentRun{}, &FinterShift{}, &FinterWasteLog{}, &FinterAuditLog{},
	}
}
