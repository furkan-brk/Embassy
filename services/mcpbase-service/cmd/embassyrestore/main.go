// Command embassyrestore restores an Embassy node database from a dump made
// by `embassyctl backup` (<dest>.db.json, F-STO-11) and prints the audit gap
// report as JSON.
//
// Run it with the node stopped, against an empty database: the target is
// migrated first and the restore refuses a database that already holds
// embassy rows.
//
//	embassyrestore -src backup.json.db.json [-dsn postgres://...] [-expected-head-idx N]
//
// -dsn defaults to EMBASSY_DB_DSN. A "file:" or "sqlite:" DSN opens sqlite
// (local drills). -expected-head-idx is the last audit index known to exist
// before the failure (the on-chain lastAuditHead index or the last export);
// with it the report names the lost entries.
//
// Exit codes: 0 restored, no gap · 3 restored, gap detected · 1 error · 2 usage.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func openDB(dsn string) (*gorm.DB, error) {
	cfg := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	switch {
	case strings.HasPrefix(dsn, "sqlite:"):
		return gorm.Open(sqlite.Open(strings.TrimPrefix(dsn, "sqlite:")), cfg)
	case strings.HasPrefix(dsn, "file:"):
		return gorm.Open(sqlite.Open(dsn), cfg)
	}
	return gorm.Open(postgres.Open(dsn), cfg)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("embassyrestore", flag.ContinueOnError)
	fs.SetOutput(stderr)
	src := fs.String("src", "", "database dump written by embassyctl backup (<dest>.db.json)")
	dsn := fs.String("dsn", os.Getenv("EMBASSY_DB_DSN"), "target database (default EMBASSY_DB_DSN)")
	expected := fs.Int64("expected-head-idx", 0, "last audit index known before the failure (0 = unknown)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*src) == "" || strings.TrimSpace(*dsn) == "" {
		fmt.Fprintln(stderr, "embassyrestore: -src and -dsn (or EMBASSY_DB_DSN) are required")
		return 2
	}
	db, err := openDB(strings.TrimSpace(*dsn))
	if err != nil {
		fmt.Fprintf(stderr, "embassyrestore: open database: %v\n", err)
		return 1
	}
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
		if db.Dialector.Name() == "sqlite" {
			sqlDB.SetMaxOpenConns(1)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()
	if _, err := embassydb.Migrate(ctx, db); err != nil {
		fmt.Fprintf(stderr, "embassyrestore: migrate target: %v\n", err)
		return 1
	}
	rep, err := embassydb.RestoreFile(ctx, db, *src, embassydb.RestoreOptions{ExpectedHeadIdx: *expected})
	if err != nil {
		fmt.Fprintf(stderr, "embassyrestore: %v\n", err)
		if errors.Is(err, embassydb.ErrRestoreNotEmpty) {
			fmt.Fprintln(stderr, "embassyrestore: restore needs an empty database; create a new one and point -dsn at it")
		}
		return 1
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(rep)
	if rep.GapDetected {
		return 3
	}
	return 0
}
