package main

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
)

func TestRun_RestoresAndReportsGap(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	srcDSN := "sqlite:" + filepath.Join(dir, "src.db") + "?_pragma=foreign_keys(1)"
	src, err := openDB(srcDSN)
	if err != nil {
		t.Fatal(err)
	}
	sourceConnection, err := src.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := sourceConnection.Close(); err != nil {
			t.Error(err)
		}
	})
	if _, err := embassydb.Migrate(ctx, src); err != nil {
		t.Fatal(err)
	}
	l := embassydb.NewAuditLog(src)
	for i := 0; i < 4; i++ {
		if _, err := l.Append(ctx, embassyports.AuditRecord{EventType: "LOGIN", Actor: "0xabc"}); err != nil {
			t.Fatal(err)
		}
	}
	dump := filepath.Join(dir, "backup.json.db.json")
	if _, err := embassydb.BackupFile(ctx, src, dump); err != nil {
		t.Fatal(err)
	}

	target := "sqlite:" + filepath.Join(dir, "target.db") + "?_pragma=foreign_keys(1)"
	var out, errOut bytes.Buffer
	if code := run(ctx, []string{"-src", dump, "-dsn", target, "-expected-head-idx", "6"}, &out, &errOut); code != 3 {
		t.Fatalf("exit %d, want 3 (gap): %s %s", code, out.String(), errOut.String())
	}
	var rep embassydb.GapReport
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.RestoredHeadIdx != 4 || rep.MissingFromIdx != 5 || rep.MissingToIdx != 6 || !rep.Verify.Valid {
		t.Fatalf("report: %+v", rep)
	}

	// Same target again: not empty.
	out.Reset()
	errOut.Reset()
	if code := run(ctx, []string{"-src", dump, "-dsn", target}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "empty database") {
		t.Fatalf("second restore: %d %s", code, errOut.String())
	}

	// Fresh target, no expected head: restored without a gap.
	out.Reset()
	fresh := "sqlite:" + filepath.Join(dir, "fresh.db") + "?_pragma=foreign_keys(1)"
	if code := run(ctx, []string{"-src", dump, "-dsn", fresh}, &out, &errOut); code != 0 {
		t.Fatalf("fresh restore: %d %s", code, errOut.String())
	}
}

func TestRun_Usage(t *testing.T) {
	t.Setenv("EMBASSY_DB_DSN", "")
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"-src", "x"}, &out, &errOut); code != 2 {
		t.Fatalf("missing dsn: exit %d", code)
	}
}
