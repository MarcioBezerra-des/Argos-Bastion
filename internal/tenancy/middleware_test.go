package tenancy_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/MarcioBezerra-des/Argos-Bastion/internal/platform/dbtest"
	"github.com/MarcioBezerra-des/Argos-Bastion/internal/platform/httpx"
	"github.com/MarcioBezerra-des/Argos-Bastion/internal/tenancy"
)

const (
	tenantA = "0190a3c4-0000-7000-8000-00000000000a"
	tenantB = "0190a3c4-0000-7000-8000-00000000000b"
	userU   = "0190a3c4-0000-7000-8000-0000000000aa"
)

type fakeStore struct {
	roles map[string][]string // tenant -> roles for userU
	err   error
	calls int
}

func (f *fakeStore) Roles(_ context.Context, userID, tenantID string) ([]string, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	if userID != userU {
		return nil, nil
	}
	return f.roles[tenantID], nil
}

func userHeader(r *http.Request) (string, bool) {
	u := r.Header.Get("X-Test-User")
	return u, u != ""
}

// newMux registers a scoped route that echoes the scope it received.
func newMux(g tenancy.Guard) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /api/tenants/{tenant}/whoami", g.Scoped(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s, ok := tenancy.FromContext(r.Context())
		if !ok {
			t := "missing scope"
			httpx.WriteError(w, r, http.StatusInternalServerError, "bug", t)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, s)
	})))
	return mux
}

func do(t *testing.T, h http.Handler, path, user string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if user != "" {
		req.Header.Set("X-Test-User", user)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestGuard(t *testing.T) {
	store := &fakeStore{roles: map[string][]string{tenantA: {"technician"}}}
	h := newMux(tenancy.Guard{Store: store, User: userHeader, Log: quietLog()})

	cases := []struct {
		name, path, user string
		want             int
	}{
		{"assigned tenant", "/api/tenants/" + tenantA + "/whoami", userU, http.StatusOK},
		{"other tenant looks absent", "/api/tenants/" + tenantB + "/whoami", userU, http.StatusNotFound},
		{"other user", "/api/tenants/" + tenantA + "/whoami", "0190a3c4-0000-7000-8000-0000000000bb", http.StatusNotFound},
		{"malformed tenant", "/api/tenants/not-a-uuid/whoami", userU, http.StatusNotFound},
		{"no session", "/api/tenants/" + tenantA + "/whoami", "", http.StatusUnauthorized},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := do(t, h, c.path, c.user)
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, c.want, rec.Body)
			}
			if c.want != http.StatusOK {
				return
			}
			var s tenancy.Scope
			if err := json.NewDecoder(rec.Body).Decode(&s); err != nil {
				t.Fatal(err)
			}
			if s.TenantID != tenantA || s.UserID != userU || !s.Has("technician") {
				t.Errorf("scope = %+v", s)
			}
		})
	}
}

func TestGuardStoreErrorIsInternal(t *testing.T) {
	store := &fakeStore{err: errors.New("db down")}
	h := newMux(tenancy.Guard{Store: store, User: userHeader, Log: quietLog()})
	if rec := do(t, h, "/api/tenants/"+tenantA+"/whoami", userU); rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}

func TestGuardChecksEveryRequest(t *testing.T) {
	store := &fakeStore{roles: map[string][]string{tenantA: {"technician"}}}
	h := newMux(tenancy.Guard{Store: store, User: userHeader, Log: quietLog()})
	do(t, h, "/api/tenants/"+tenantA+"/whoami", userU)
	delete(store.roles, tenantA) // assignment revoked
	if rec := do(t, h, "/api/tenants/"+tenantA+"/whoami", userU); rec.Code != http.StatusNotFound {
		t.Fatalf("after revocation status = %d, want 404", rec.Code)
	}
	if store.calls != 2 {
		t.Errorf("store called %d times, want once per request", store.calls)
	}
}

func TestTxWithoutScope(t *testing.T) {
	err := tenancy.Tx(t.Context(), nil, func(pgx.Tx) error { return nil })
	if !errors.Is(err, tenancy.ErrNoTenant) {
		t.Fatalf("err = %v, want ErrNoTenant", err)
	}
}

// End to end against PostgreSQL: the guard plus tenancy.Tx and RLS.
func TestGuardWithDatabase(t *testing.T) {
	d := dbtest.New(t)
	a, b, c := d.Tenant(t, "alfa"), d.Tenant(t, "beta"), d.Tenant(t, "gama")
	siteA := d.Site(t, a, "Matriz Alfa")
	d.Site(t, b, "Matriz Beta")
	user := d.User(t, "Tecnico")
	d.Assign(t, user, a, "technician")
	d.Assign(t, user, c, "technician")

	if _, err := d.Owner.Exec(t.Context(), "UPDATE tenants SET status = 'suspended' WHERE id = $1", c); err != nil {
		t.Fatal(err)
	}

	g := tenancy.Guard{Store: tenancy.PGStore{Pool: d.App}, User: userHeader, Log: quietLog()}
	mux := http.NewServeMux()
	mux.Handle("GET /api/tenants/{tenant}/sites", g.Scoped(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ids []string
		err := tenancy.Tx(r.Context(), d.App, func(tx pgx.Tx) error {
			// No tenant filter on purpose: RLS alone must restrict the rows.
			rows, err := tx.Query(r.Context(), "SELECT id::text FROM sites")
			if err != nil {
				return err
			}
			ids, err = pgx.CollectRows(rows, pgx.RowTo[string])
			return err
		})
		if err != nil {
			httpx.WriteInternal(w, r, quietLog(), err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, ids)
	})))

	rec := do(t, mux, "/api/tenants/"+a+"/sites", user)
	if rec.Code != http.StatusOK {
		t.Fatalf("own tenant: status = %d", rec.Code)
	}
	var ids []string
	if err := json.NewDecoder(rec.Body).Decode(&ids); err != nil {
		t.Fatal(err)
	}
	if len(ids) != 1 || ids[0] != siteA {
		t.Fatalf("own tenant: sites = %v, want only %s", ids, siteA)
	}

	for name, tenant := range map[string]string{"unassigned": b, "suspended": c} {
		if rec := do(t, mux, "/api/tenants/"+tenant+"/sites", user); rec.Code != http.StatusNotFound {
			t.Errorf("%s tenant: status = %d, want 404", name, rec.Code)
		}
	}

	if _, err := d.Owner.Exec(t.Context(), "UPDATE users SET status = 'disabled' WHERE id = $1", user); err != nil {
		t.Fatal(err)
	}
	if rec := do(t, mux, "/api/tenants/"+a+"/sites", user); rec.Code != http.StatusNotFound {
		t.Errorf("disabled user: status = %d, want 404", rec.Code)
	}
}
