package tenancy

import (
	"context"
	"regexp"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Scope is the active tenant of a request and the user's roles in it.
type Scope struct {
	TenantID string
	UserID   string
	Roles    []string
}

// Has reports whether the scope carries the role code.
func (s Scope) Has(role string) bool { return slices.Contains(s.Roles, role) }

type scopeKey struct{}

// WithScope stores the scope in the context. Only the tenancy middleware should call it
// outside tests.
func WithScope(ctx context.Context, s Scope) context.Context {
	return context.WithValue(ctx, scopeKey{}, s)
}

// FromContext returns the scope of the request, if any.
func FromContext(ctx context.Context) (Scope, bool) {
	s, ok := ctx.Value(scopeKey{}).(Scope)
	return s, ok && s.TenantID != ""
}

// Tx runs fn in a transaction scoped to the tenant of the request. Handlers use this and
// never pass a tenant ID themselves.
func Tx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx) error) error {
	s, ok := FromContext(ctx)
	if !ok {
		return ErrNoTenant
	}
	return InTx(ctx, pool, s.TenantID, fn)
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ValidID reports whether s is a canonical UUID string.
func ValidID(s string) bool { return uuidPattern.MatchString(s) }
