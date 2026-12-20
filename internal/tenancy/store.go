package tenancy

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AssignmentStore answers which roles a user has in a tenant.
type AssignmentStore interface {
	// Roles returns the user's role codes in the tenant, or none when the user may not
	// enter it (no assignment, tenant suspended or deleted, user disabled or deleted).
	Roles(ctx context.Context, userID, tenantID string) ([]string, error)
}

// PGStore reads assignments from PostgreSQL.
type PGStore struct{ Pool *pgxpool.Pool }

// Roles implements AssignmentStore.
func (s PGStore) Roles(ctx context.Context, userID, tenantID string) ([]string, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT r.code
		FROM tenant_assignments a
		JOIN roles   r ON r.id = a.role_id
		JOIN tenants t ON t.id = a.tenant_id
		JOIN users   u ON u.id = a.user_id
		WHERE a.user_id = $1::uuid AND a.tenant_id = $2::uuid
		  AND t.status = 'active' AND t.deleted_at IS NULL
		  AND u.status = 'active' AND u.deleted_at IS NULL
		ORDER BY r.code`, userID, tenantID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
