package tenancy

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNoTenant is returned when a tenant transaction is requested without a tenant.
var ErrNoTenant = errors.New("tenancy: no tenant")

// InTx runs fn in a transaction scoped to one tenant. The tenant is set with
// set_config(..., is_local => true), so it ends with the transaction and never
// leaks to the next user of the pooled connection.
func InTx(ctx context.Context, pool *pgxpool.Pool, tenantID string, fn func(pgx.Tx) error) error {
	if tenantID == "" {
		return ErrNoTenant
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1::uuid::text, true)", tenantID); err != nil {
			return err
		}
		return fn(tx)
	})
}
