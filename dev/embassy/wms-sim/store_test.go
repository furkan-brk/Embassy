package main

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
)

// WMS_TEST_PG_DSN is an owner DSN of a throw-away database: InitDB drops and
// recreates the wms schema's tables and the embassy_reader role.
func readerDSN(t *testing.T) (owner, reader string) {
	t.Helper()
	owner = os.Getenv("WMS_TEST_PG_DSN")
	if owner == "" {
		t.Skip("WMS_TEST_PG_DSN not set")
	}
	u, err := url.Parse(owner)
	if err != nil {
		t.Fatal(err)
	}
	const password = "test-reader-password"
	if err := InitDB(context.Background(), owner, password, mustGen(t, DefaultGenOptions())); err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(ReaderRole, password)
	return owner, u.String()
}

func TestInitDBRejectsUnsafePassword(t *testing.T) {
	for _, p := range []string{"", "short", "has'quote-in-it", "with space here"} {
		if err := InitDB(context.Background(), "postgres://unused", p, &Dataset{}); err == nil || !strings.Contains(err.Error(), "reader password") {
			t.Errorf("password %q: %v", p, err)
		}
	}
}

func TestPostgresAnswersLikeMemory(t *testing.T) {
	owner, dsn := readerDSN(t)
	want := mustGen(t, DefaultGenOptions())
	// Loading twice must end in the same state.
	if err := InitDB(context.Background(), owner, "test-reader-password", want); err != nil {
		t.Fatal(err)
	}
	db, err := OpenReader(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err := FromDB(db)(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Stock, want.Stock) || !reflect.DeepEqual(got.Consignees, want.Consignees) || !reflect.DeepEqual(got.Shipments, want.Shipments) {
		t.Fatal("the rows read back differ from the generated ones")
	}
	mem, pg := NewHandler(Static(want)), NewHandler(FromDB(db))
	for _, path := range []string{"/stock", "/stock?sku=sku-101", "/stock/low?limit=5", "/shipments?region=ege&limit=7", "/consignees?limit=3&offset=2"} {
		a, b := httptest.NewRecorder(), httptest.NewRecorder()
		mem.ServeHTTP(a, httptest.NewRequest(http.MethodGet, path, nil))
		pg.ServeHTTP(b, httptest.NewRequest(http.MethodGet, path, nil))
		if a.Code != 200 || a.Code != b.Code || a.Body.String() != b.Body.String() {
			t.Errorf("%s answers differ: %d %d", path, a.Code, b.Code)
		}
	}
}

func TestReaderCannotWrite(t *testing.T) {
	owner, dsn := readerDSN(t)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	statements := []string{
		`INSERT INTO wms.stock VALUES (999,'X','X',1,1,'box')`,
		`UPDATE wms.stock SET available = 0`,
		`DELETE FROM wms.shipments`,
		`TRUNCATE wms.shipments`,
		`DROP TABLE wms.shipments`,
		`ALTER TABLE wms.stock ADD COLUMN x int`,
		`CREATE TABLE wms.evil (x int)`,
		`CREATE TABLE public.evil (x int)`,
		`CREATE TEMP TABLE evil (x int)`,
		`CREATE SCHEMA evil`,
		`CREATE ROLE evil`,
		`COPY wms.stock TO PROGRAM 'true'`,
	}
	run := func(wantState string) {
		t.Helper()
		for _, q := range statements {
			_, err := conn.ExecContext(ctx, q)
			if err == nil {
				t.Errorf("accepted: %s", q)
			} else if wantState != "" && !strings.Contains(err.Error(), wantState) {
				t.Errorf("%s: %v, want SQLSTATE %s", q, err, wantState)
			}
		}
	}
	run("")
	// default_transaction_read_only is a setting the user may change. With it
	// off, the missing privileges alone must still refuse every statement
	// (42501, insufficient_privilege).
	if _, err := conn.ExecContext(ctx, `SET default_transaction_read_only = off`); err != nil {
		t.Fatal(err)
	}
	run("42501")
	// Postgres answers a GRANT the user may not give with a warning, not an
	// error, so look at the outcome.
	_, _ = conn.ExecContext(ctx, `GRANT ALL ON wms.stock TO PUBLIC`)

	odb, err := sql.Open("pgx", owner)
	if err != nil {
		t.Fatal(err)
	}
	defer odb.Close()
	var stock, shipments int
	if err := odb.QueryRow(`SELECT (SELECT count(*) FROM wms.stock), (SELECT count(*) FROM wms.shipments)`).Scan(&stock, &shipments); err != nil {
		t.Fatal(err)
	}
	if stock != 30 || shipments != 400 {
		t.Fatalf("data changed: %d stock, %d shipments", stock, shipments)
	}
	var widened bool
	if err := odb.QueryRow(`SELECT has_table_privilege($1, 'wms.stock', 'INSERT, UPDATE, DELETE, TRUNCATE')`, ReaderRole).Scan(&widened); err != nil || widened {
		t.Fatalf("the reader widened its own rights: %v %v", widened, err)
	}
}

func TestOpenReaderRefusesAWriter(t *testing.T) {
	owner, _ := readerDSN(t)
	if db, err := OpenReader(context.Background(), owner); err == nil {
		db.Close()
		t.Fatal("the API started with a user that can write")
	}
}

func TestDatabaseFailureIsNotAnEmptyAnswer(t *testing.T) {
	h := NewHandler(func(context.Context) (*Dataset, error) { return nil, context.DeadlineExceeded })
	for _, p := range []string{"/stock", "/stock/low", "/shipments", "/consignees"} {
		if code, _ := get(t, h, p); code != 503 {
			t.Errorf("%s = %d, want 503", p, code)
		}
	}
}
