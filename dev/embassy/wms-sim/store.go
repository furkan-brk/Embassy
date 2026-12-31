// Keeps the demo data in Postgres and reads it back as a user that can only
// SELECT.

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Two database users, never the same one:
//
//   - the owner creates the tables and loads the generated rows once
//     (wms-sim -init-db), then its process ends;
//   - ReaderRole is what the running API logs in with. It holds SELECT on the
//     wms schema and nothing else, so no request — and no agent that was talked
//     into something by the text it read — can change the source data.

// ReaderRole is the read-only database user of the running API.
const ReaderRole = "embassy_reader"

const queryTimeout = 5 * time.Second

// Source returns the dataset a request is answered from.
type Source func(ctx context.Context) (*Dataset, error)

// Static serves a dataset held in memory (tests, and running without Postgres).
func Static(d *Dataset) Source {
	return func(context.Context) (*Dataset, error) { return d, nil }
}

const schemaSQL = `
CREATE SCHEMA IF NOT EXISTS wms;
DROP TABLE IF EXISTS wms.shipments, wms.consignees, wms.stock;
CREATE TABLE wms.stock (
  seq int PRIMARY KEY, sku text NOT NULL, warehouse text NOT NULL,
  available int NOT NULL, reserved int NOT NULL, unit text NOT NULL);
CREATE TABLE wms.consignees (
  seq int PRIMARY KEY, consignee_id text NOT NULL UNIQUE, full_name text NOT NULL,
  phone text NOT NULL, email text NOT NULL, tckn text NOT NULL, iban text NOT NULL,
  city text NOT NULL, delivery_note text NOT NULL);
CREATE TABLE wms.shipments (
  seq int PRIMARY KEY, shipment_id text NOT NULL UNIQUE,
  consignee_id text NOT NULL REFERENCES wms.consignees (consignee_id),
  region text NOT NULL, status text NOT NULL, on_time boolean NOT NULL, weight_kg int NOT NULL);
`

// The password goes into a DDL statement, which takes no bind parameters.
var readerPassword = regexp.MustCompile(`^[A-Za-z0-9_-]{8,128}$`)

// InitDB (re)creates the tables from d and the read-only user. dsn is the
// owner's; running it again gives the same state.
func InitDB(ctx context.Context, dsn, password string, d *Dataset) error {
	if !readerPassword.MatchString(password) {
		return errors.New("the reader password must be 8-128 letters, digits, '-' or '_'")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, schemaSQL); err != nil {
		return fmt.Errorf("create tables: %w", err)
	}
	for i, s := range d.Stock {
		if _, err := tx.ExecContext(ctx, `INSERT INTO wms.stock VALUES ($1,$2,$3,$4,$5,$6)`,
			i, s.SKU, s.Warehouse, s.Available, s.Reserved, s.Unit); err != nil {
			return fmt.Errorf("load stock: %w", err)
		}
	}
	for i, c := range d.Consignees {
		if _, err := tx.ExecContext(ctx, `INSERT INTO wms.consignees VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			i, c.ID, c.FullName, c.Phone, c.Email, c.TCKN, c.IBAN, c.City, c.DeliveryNote); err != nil {
			return fmt.Errorf("load consignees: %w", err)
		}
	}
	for i, s := range d.Shipments {
		if _, err := tx.ExecContext(ctx, `INSERT INTO wms.shipments VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			i, s.ID, s.ConsigneeID, s.Region, s.Status, s.OnTime, s.WeightKg); err != nil {
			return fmt.Errorf("load shipments: %w", err)
		}
	}
	if err := grantReader(ctx, tx, password); err != nil {
		return fmt.Errorf("read-only user: %w", err)
	}
	return tx.Commit()
}

func grantReader(ctx context.Context, tx *sql.Tx, password string) error {
	var exists bool
	var dbName string
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1), quote_ident(current_database())`,
		ReaderRole).Scan(&exists, &dbName); err != nil {
		return err
	}
	verb := "CREATE"
	if exists {
		verb = "ALTER"
	}
	for _, stmt := range []string{
		verb + ` ROLE ` + ReaderRole + ` LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION PASSWORD '` + password + `'`,
		// A second lock on top of the missing privileges.
		`ALTER ROLE ` + ReaderRole + ` SET default_transaction_read_only = on`,
		// PUBLIC may create temporary tables by default, and on an old
		// template also tables in "public".
		`REVOKE ALL ON DATABASE ` + dbName + ` FROM PUBLIC`,
		`REVOKE CREATE ON SCHEMA public FROM PUBLIC`,
		`GRANT CONNECT ON DATABASE ` + dbName + ` TO ` + ReaderRole,
		`GRANT USAGE ON SCHEMA wms TO ` + ReaderRole,
		`GRANT SELECT ON ALL TABLES IN SCHEMA wms TO ` + ReaderRole,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return errors.New(strings.ReplaceAll(err.Error(), password, "***"))
		}
	}
	return nil
}

// OpenReader connects the API to the database. It refuses a user that could
// write, so a wrong DSN stops the start instead of removing the protection.
func OpenReader(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	var user string
	var super, writes bool
	err = db.QueryRowContext(ctx, `
SELECT current_user,
       (SELECT rolsuper OR rolcreaterole OR rolcreatedb FROM pg_roles WHERE rolname = current_user),
       has_schema_privilege('wms', 'CREATE')
         OR has_database_privilege(current_database(), 'CREATE')
         OR EXISTS (SELECT 1 FROM pg_tables WHERE schemaname = 'wms' AND
              has_table_privilege(quote_ident(schemaname) || '.' || quote_ident(tablename), 'INSERT, UPDATE, DELETE, TRUNCATE'))`).
		Scan(&user, &super, &writes)
	if err == nil && (super || writes) {
		err = fmt.Errorf("database user %q can write; use the read-only user %s", user, ReaderRole)
	}
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

// FromDB reads the current rows for every request, in one read-only
// transaction so the tables agree with each other.
func FromDB(db *sql.DB) Source {
	return func(ctx context.Context) (*Dataset, error) {
		ctx, cancel := context.WithTimeout(ctx, queryTimeout)
		defer cancel()
		tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
		if err != nil {
			return nil, err
		}
		defer func() { _ = tx.Rollback() }()
		d := &Dataset{}
		if d.Stock, err = rows(ctx, tx, `SELECT sku, warehouse, available, reserved, unit FROM wms.stock ORDER BY seq`,
			func(s *Stock) []any { return []any{&s.SKU, &s.Warehouse, &s.Available, &s.Reserved, &s.Unit} }); err != nil {
			return nil, err
		}
		if d.Consignees, err = rows(ctx, tx, `SELECT consignee_id, full_name, phone, email, tckn, iban, city, delivery_note FROM wms.consignees ORDER BY seq`,
			func(c *Consignee) []any {
				return []any{&c.ID, &c.FullName, &c.Phone, &c.Email, &c.TCKN, &c.IBAN, &c.City, &c.DeliveryNote}
			}); err != nil {
			return nil, err
		}
		if d.Shipments, err = rows(ctx, tx, `SELECT shipment_id, consignee_id, region, status, on_time, weight_kg FROM wms.shipments ORDER BY seq`,
			func(s *Shipment) []any {
				return []any{&s.ID, &s.ConsigneeID, &s.Region, &s.Status, &s.OnTime, &s.WeightKg}
			}); err != nil {
			return nil, err
		}
		return d, nil
	}
}

func rows[T any](ctx context.Context, tx *sql.Tx, query string, dest func(*T) []any) ([]T, error) {
	rs, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var out []T
	for rs.Next() {
		var v T
		if err := rs.Scan(dest(&v)...); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rs.Err()
}
