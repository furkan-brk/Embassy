// Runs a function in one transaction.

package database

import (
	"context"

	"gorm.io/gorm"
)

// WithTx runs fn inside one transaction on the shared DB, bound to ctx: fn
// returning an error (or panicking) rolls everything back, nil commits.
// Use it for "write the row and its side records together" flows
// (atomic deduct+create, outbox.Emit next to the business row).
func WithTx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return DB.WithContext(ctx).Transaction(fn)
}
