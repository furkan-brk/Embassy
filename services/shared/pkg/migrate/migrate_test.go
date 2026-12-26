package migrate

import (
	"context"
	"errors"
	"testing"
	"testing/fstest"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func liteDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { sqlDB.Close() })
	return db
}

func testSet(files map[string]string) Set {
	fsys := fstest.MapFS{}
	for name, body := range files {
		fsys["migrations/"+name] = &fstest.MapFile{Data: []byte(body)}
	}
	return Set{Name: "test", FS: fsys, Dir: "migrations", Table: "test_schema_migrations", LockKey: 1}
}

var twoSteps = map[string]string{
	"0001_users.sql": "CREATE TABLE users (id INTEGER PRIMARY KEY);\n",
	"0002_posts.sql": "CREATE TABLE posts (id INTEGER PRIMARY KEY, body {{JSON}});\n",
}

func TestUpAppliesOnceAndReportsStatus(t *testing.T) {
	db, s, ctx := liteDB(t), testSet(twoSteps), context.Background()

	st, err := s.Status(ctx, db)
	if err != nil || st.Current != 0 || st.Latest != 2 || len(st.Pending) != 2 {
		t.Fatalf("fresh status = %+v, %v", st, err)
	}
	applied, err := s.Up(ctx, db)
	if err != nil || len(applied) != 2 {
		t.Fatalf("Up = %v, %v", applied, err)
	}
	if !db.Migrator().HasTable("posts") {
		t.Fatal("posts not created")
	}
	applied, err = s.Up(ctx, db)
	if err != nil || len(applied) != 0 {
		t.Fatalf("second Up = %v, %v", applied, err)
	}
	st, err = s.Status(ctx, db)
	if err != nil || st.Current != 2 || len(st.Pending) != 0 {
		t.Fatalf("status = %+v, %v", st, err)
	}
}

// Stamp marks an existing (AutoMigrate-built) schema as migrated without
// running the files; the next Up applies only what comes after.
func TestStampThenUp(t *testing.T) {
	db, s, ctx := liteDB(t), testSet(twoSteps), context.Background()
	if err := db.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	stamped, err := s.Stamp(ctx, db, 1)
	if err != nil || len(stamped) != 1 || stamped[0] != 1 {
		t.Fatalf("Stamp = %v, %v", stamped, err)
	}
	applied, err := s.Up(ctx, db)
	if err != nil || len(applied) != 1 || applied[0] != 2 {
		t.Fatalf("Up after stamp = %v, %v", applied, err)
	}
	if _, err := s.Stamp(ctx, db, 3); err == nil {
		t.Fatal("stamping an unknown version must fail")
	}
}

func TestRefusesEditedFileAndNewerDatabase(t *testing.T) {
	db, ctx := liteDB(t), context.Background()
	if _, err := testSet(twoSteps).Up(ctx, db); err != nil {
		t.Fatal(err)
	}

	edited := map[string]string{
		"0001_users.sql": "CREATE TABLE users (id INTEGER PRIMARY KEY, x TEXT);\n",
		"0002_posts.sql": twoSteps["0002_posts.sql"],
	}
	if _, err := testSet(edited).Up(ctx, db); !errors.Is(err, ErrChecksumMismatch) {
		t.Fatalf("edited file: err = %v", err)
	}

	older := map[string]string{"0001_users.sql": twoSteps["0001_users.sql"]}
	if _, err := testSet(older).Status(ctx, db); !errors.Is(err, ErrSchemaTooNew) {
		t.Fatalf("older binary: err = %v", err)
	}

	sentinel := errors.New("custom too new")
	s := testSet(older)
	s.TooNewErr = sentinel
	if _, err := s.Up(ctx, db); !errors.Is(err, sentinel) {
		t.Fatalf("custom sentinel: err = %v", err)
	}
}

func TestFailedMigrationRollsBack(t *testing.T) {
	db, ctx := liteDB(t), context.Background()
	s := testSet(map[string]string{
		"0001_ok.sql":     "CREATE TABLE t_ok (id INTEGER PRIMARY KEY);\n",
		"0002_broken.sql": "CREATE TABLE t_half (id INTEGER PRIMARY KEY);\nCREATE TABLE t_ok (id INTEGER);\n",
	})
	applied, err := s.Up(ctx, db)
	if err == nil || len(applied) != 1 {
		t.Fatalf("Up = %v, %v", applied, err)
	}
	if db.Migrator().HasTable("t_half") {
		t.Fatal("partial migration not rolled back")
	}
}

func TestLoadValidatesNames(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"gap":      {"0001_a.sql": "SELECT 1;\n", "0003_c.sql": "SELECT 1;\n"},
		"bad name": {"1_a.sql": "SELECT 1;\n"},
	} {
		if _, err := testSet(files).Load(); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestStatementsDialectSections(t *testing.T) {
	src := "CREATE TABLE a (b {{BLOB}});\n-- @postgres\nCREATE INDEX i ON a USING gin (b);\n-- @end\n-- @sqlite\nCREATE INDEX i ON a (b);\n-- @end\n"
	pg, err := Statements(src, "postgres")
	if err != nil || len(pg) != 2 || pg[0] != "CREATE TABLE a (b BYTEA);" {
		t.Fatalf("postgres = %q, %v", pg, err)
	}
	lite, err := Statements(src, "sqlite")
	if err != nil || len(lite) != 2 || lite[1] != "CREATE INDEX i ON a (b);" {
		t.Fatalf("sqlite = %q, %v", lite, err)
	}
	if _, err := Statements("SELECT 1;", "mysql"); err == nil {
		t.Fatal("unknown dialect must fail")
	}
}
