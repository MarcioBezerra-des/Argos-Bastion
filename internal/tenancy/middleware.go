package tenancy

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/MarcioBezerra-des/Argos-Bastion/internal/platform/httpx"
)

// PathParam is the route wildcard that carries the tenant, as in
// "GET /api/tenants/{tenant}/sites".
const PathParam = "tenant"

// UserFunc returns the authenticated user of the request. It is provided by the
// identity module; ok is false when the request has no valid session.
type UserFunc func(*http.Request) (userID string, ok bool)

// Guard resolves the tenant of tenant-scoped routes.
//
// The tenant comes from the URL, so each browser tab can show a different company,
// but it is only accepted after checking the user's assignment in the database on
// every request. A tenant the user may not enter answers 404, the same as one that
// does not exist, so tenant IDs cannot be probed.
type Guard struct {
	Store AssignmentStore
	User  UserFunc
	Log   *slog.Logger
}

// Scoped wraps a handler registered on a route with the {tenant} wildcard.
func (g Guard) Scoped(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, ok := g.User(r)
		if !ok {
			httpx.WriteError(w, r, http.StatusUnauthorized, "unauthenticated", "Sessão inválida ou expirada.")
			return
		}
		tenantID := r.PathValue(PathParam)
		if !ValidID(tenantID) {
			httpx.WriteError(w, r, http.StatusNotFound, "not_found", "Recurso não encontrado.")
			return
		}
		roles, err := g.Store.Roles(r.Context(), userID, tenantID)
		if err != nil {
			httpx.WriteInternal(w, r, g.Log, fmt.Errorf("tenancy: load roles: %w", err))
			return
		}
		if len(roles) == 0 {
			g.Log.WarnContext(r.Context(), "tenant access denied",
				slog.String("user_id", userID), slog.String("tenant_id", tenantID))
			httpx.WriteError(w, r, http.StatusNotFound, "not_found", "Recurso não encontrado.")
			return
		}
		ctx := WithScope(r.Context(), Scope{TenantID: tenantID, UserID: userID, Roles: roles})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
