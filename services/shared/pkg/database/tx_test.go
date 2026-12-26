package database

import (
	"context"
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type txRow struct {
	ID   uint
	Name string
}

func TestWithTxCommitsAndRollsBack(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	prev := DB
	SetForTest(db)
	t.Cleanup(func() { SetForTest(prev) })
	if err := db.AutoMigrate(&txRow{}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if err := WithTx(ctx, func(tx *gorm.DB) error { return tx.Create(&txRow{Name: "kept"}).Error }); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	err = WithTx(ctx, func(tx *gorm.DB) error {
		if err := tx.Create(&txRow{Name: "dropped"}).Error; err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	var names []string
	db.Model(&txRow{}).Pluck("name", &names)
	if len(names) != 1 || names[0] != "kept" {
		t.Fatalf("rows = %v, want [kept]", names)
	}
}
