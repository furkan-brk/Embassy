package models_test

import (
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func finterSchema(t *testing.T, model any) *schema.Schema {
	t.Helper()
	s, err := schema.Parse(model, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("parse %T: %v", model, err)
	}
	return s
}

func TestFinterModelsAreAll29PrefixedTables(t *testing.T) {
	all := models.FinterModels()
	if len(all) != 29 {
		t.Fatalf("FinterModels has %d tables, want 29", len(all))
	}
	seen := map[string]bool{}
	for _, m := range all {
		table := finterSchema(t, m).Table
		if !strings.HasPrefix(table, "finter_") {
			t.Errorf("%T table %q has no finter_ prefix", m, table)
		}
		if seen[table] {
			t.Errorf("table %q listed twice", table)
		}
		seen[table] = true
	}
}

// Every table is tenant data, so each one needs a business_id to scope by. The
// tenant row itself is the only exception.
func TestFinterTablesAreScopedByBusiness(t *testing.T) {
	for _, m := range models.FinterModels() {
		s := finterSchema(t, m)
		if s.Table == "finter_businesses" {
			continue
		}
		if s.LookUpField("business_id") == nil {
			t.Errorf("%s has no business_id column", s.Table)
		}
	}
}

// Acceptance rule from F-FND-03: no raw card number, PAN, name or e-mail column.
// "name" alone is allowed because businesses, branches and products have names.
func TestFinterSchemaHoldsNoRawCardOrPersonalColumns(t *testing.T) {
	forbidden := []string{
		"pan", "pan_suffix", "card_no", "card_number", "card_bin", "bin", "bank_id",
		"card_holder", "cardholder", "first_name", "last_name", "full_name", "email", "phone", "sms",
	}
	for _, m := range models.FinterModels() {
		s := finterSchema(t, m)
		for _, f := range s.Fields {
			for _, bad := range forbidden {
				if f.DBName == bad {
					t.Errorf("%s.%s is a forbidden raw column", s.Table, f.DBName)
				}
			}
		}
	}
}

// Secrets and fingerprints must not reach an API response by accident.
func TestFinterSensitiveFieldsAreHiddenFromJSON(t *testing.T) {
	for _, m := range models.FinterModels() {
		typ := reflect.TypeOf(m).Elem()
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			name := f.Name
			sensitive := strings.HasSuffix(name, "Enc") || strings.HasSuffix(name, "Hash") || name == "CardFP"
			if sensitive && f.Tag.Get("json") != "-" {
				t.Errorf("%s.%s must be tagged json:\"-\"", typ.Name(), name)
			}
		}
	}
}

func strPtr(s string) *string { return &s }

// runFinterConstraintChecks runs on sqlite always and on PostgreSQL when a DSN
// is given. businessID keeps PostgreSQL reruns from colliding with old rows.
func runFinterConstraintChecks(t *testing.T, db *gorm.DB, businessID uint) {
	t.Helper()
	now := time.Now().UTC()

	// Every message outcome the sender writes must fit the column; sqlite
	// ignores varchar lengths, so only the Postgres run can catch this.
	t.Run("message status holds every outcome", func(t *testing.T) {
		for _, st := range []string{"sent", "failed", "blocked_no_consent", "blocked_iys", "blocked_fatigue", "blocked_no_channel"} {
			m := &models.FinterMessage{BusinessID: businessID, CampaignID: 1, CustomerID: 1, Channel: "sms", Status: st}
			if err := db.Create(m).Error; err != nil {
				t.Fatalf("status %q: %v", st, err)
			}
		}
	})

	t.Run("receipt is unique per source id", func(t *testing.T) {
		r := func() *models.FinterReceipt {
			return &models.FinterReceipt{BusinessID: businessID, Source: "hugin", SourceReceiptID: "r1", BranchID: 1, TerminalID: 1, Status: "paid", SoldAt: now}
		}
		if err := db.Create(r()).Error; err != nil {
			t.Fatalf("first receipt: %v", err)
		}
		if err := db.Create(r()).Error; err == nil {
			t.Fatal("duplicate receipt was accepted")
		}
		other := r()
		other.BusinessID = businessID + 1
		if err := db.Create(other).Error; err != nil {
			t.Fatalf("same receipt id in another business must be allowed: %v", err)
		}
	})

	t.Run("card_fp is unique per business and may repeat as NULL", func(t *testing.T) {
		c := func(alias string, fp *string, biz uint) *models.FinterCustomer {
			return &models.FinterCustomer{BusinessID: biz, Alias: alias, CardFP: fp}
		}
		if err := db.Create(c("#A1", strPtr("fp"), businessID)).Error; err != nil {
			t.Fatalf("first customer: %v", err)
		}
		if err := db.Create(c("#A2", strPtr("fp"), businessID)).Error; err == nil {
			t.Fatal("duplicate card_fp in one business was accepted")
		}
		if err := db.Create(c("#A1", strPtr("fp"), businessID+1)).Error; err != nil {
			t.Fatalf("same card_fp in another business must be allowed: %v", err)
		}
		if err := db.Create(c("#A3", nil, businessID)).Error; err != nil {
			t.Fatalf("first NULL card_fp: %v", err)
		}
		if err := db.Create(c("#A4", nil, businessID)).Error; err != nil {
			t.Fatalf("second NULL card_fp must be allowed: %v", err)
		}
		if err := db.Create(c("#A1", strPtr("fp2"), businessID)).Error; err == nil {
			t.Fatal("duplicate alias in one business was accepted")
		}
	})

	t.Run("recommendation dedupe key is unique per business", func(t *testing.T) {
		r := func(biz uint) *models.FinterRecommendation {
			return &models.FinterRecommendation{BusinessID: biz, DedupeKey: "win_back:7", Family: "campaign", Kind: "win_back", Status: "proposed"}
		}
		if err := db.Create(r(businessID)).Error; err != nil {
			t.Fatalf("first recommendation: %v", err)
		}
		if err := db.Create(r(businessID)).Error; err == nil {
			t.Fatal("duplicate dedupe_key was accepted")
		}
		if err := db.Create(r(businessID + 1)).Error; err != nil {
			t.Fatalf("same dedupe_key in another business must be allowed: %v", err)
		}
	})

	t.Run("json columns round trip", func(t *testing.T) {
		c := models.FinterCustomer{BusinessID: businessID, Alias: "#J1", UsualHours: []int{9, 14}, FavProducts: []uint{3}}
		if err := db.Create(&c).Error; err != nil {
			t.Fatalf("create customer: %v", err)
		}
		var gotC models.FinterCustomer
		if err := db.First(&gotC, c.ID).Error; err != nil {
			t.Fatalf("read customer: %v", err)
		}
		if !reflect.DeepEqual(gotC.UsualHours, []int{9, 14}) || !reflect.DeepEqual(gotC.FavProducts, []uint{3}) {
			t.Fatalf("arrays lost: %+v %+v", gotC.UsualHours, gotC.FavProducts)
		}

		r := models.FinterRecommendation{BusinessID: businessID, DedupeKey: "json", Family: "campaign", Kind: "bundle", Status: "proposed", Evidence: map[string]any{"visits": float64(4)}}
		if err := db.Create(&r).Error; err != nil {
			t.Fatalf("create recommendation: %v", err)
		}
		var gotR models.FinterRecommendation
		if err := db.First(&gotR, r.ID).Error; err != nil {
			t.Fatalf("read recommendation: %v", err)
		}
		if gotR.Evidence["visits"] != float64(4) {
			t.Fatalf("evidence lost: %+v", gotR.Evidence)
		}
		if gotR.Version != 1 {
			t.Fatalf("version = %d, want default 1", gotR.Version)
		}
	})

	t.Run("nil jsonb map can be saved", func(t *testing.T) {
		a := models.FinterAuditLog{BusinessID: businessID, Actor: "email:a@b.c", Action: "member.invited"}
		if err := db.Create(&a).Error; err != nil {
			t.Fatalf("create audit row without metadata: %v", err)
		}
	})

	t.Run("member key fits a long synthetic email wallet", func(t *testing.T) {
		long := "email:" + strings.Repeat("a", 240) + "@example.com"
		m := models.FinterMember{BusinessID: businessID, WalletAddress: long, Role: models.FinterRoleOwner, BranchIDs: []uint{1, 2}}
		if err := db.Create(&m).Error; err != nil {
			t.Fatalf("create member: %v", err)
		}
		dup := models.FinterMember{BusinessID: businessID, WalletAddress: long, Role: models.FinterRoleCashier}
		if err := db.Create(&dup).Error; err == nil {
			t.Fatal("duplicate member was accepted")
		}
	})

	t.Run("business delete is soft", func(t *testing.T) {
		b := models.FinterBusiness{Name: "Kafe", PepperEnc: "enc"}
		if err := db.Create(&b).Error; err != nil {
			t.Fatalf("create business: %v", err)
		}
		if b.Timezone != "Europe/Istanbul" {
			t.Fatalf("timezone default = %q", b.Timezone)
		}
		if err := db.Delete(&b).Error; err != nil {
			t.Fatalf("delete business: %v", err)
		}
		if err := db.First(&models.FinterBusiness{}, b.ID).Error; err == nil {
			t.Fatal("soft-deleted business is still visible")
		}
		var kept models.FinterBusiness
		if err := db.Unscoped().First(&kept, b.ID).Error; err != nil {
			t.Fatalf("row should remain until purge: %v", err)
		}
		if !kept.DeletedAt.Valid {
			t.Fatal("deleted_at was not set")
		}
	})
}

func TestFinterConstraintsSQLite(t *testing.T) {
	runFinterConstraintChecks(t, testutil.NewTestDB(t), 1)
}

// FINTER_TEST_POSTGRES_DSN points at a disposable database; the test skips when
// it is unset. sqlite ignores column types, so this is what proves the jsonb and
// varchar columns work where production runs.
func TestFinterConstraintsPostgres(t *testing.T) {
	dsn := os.Getenv("FINTER_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("FINTER_TEST_POSTGRES_DSN is not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	if err := db.AutoMigrate(models.FinterModels()...); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// A second pass must find nothing to change.
	if err := db.AutoMigrate(models.FinterModels()...); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	for _, m := range models.FinterModels() {
		if !db.Migrator().HasTable(m) {
			t.Errorf("table for %T is missing", m)
		}
	}
	runFinterConstraintChecks(t, db, uint(time.Now().UnixMilli()%1_000_000_000)*2)
}
