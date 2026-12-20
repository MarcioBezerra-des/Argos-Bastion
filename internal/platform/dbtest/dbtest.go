// Package dbtest prepares a real PostgreSQL test database for integration tests.
//
//	ARGOS_TEST_OWNER_URL  connection as argos_owner to a database whose name ends in _test
//	ARGOS_TEST_APP_URL    connection as argos_app to the same database
//
// Without them tests are skipped locally and fail in CI. Packages that use it are
// serialized by an advisory lock, because each test recreates the schema.
package dbtest

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcioBezerra-des/Argos-Bastion/internal/platform/db"
	"github.com/MarcioBezerra-des/Argos-Bastion/internal/tenancy"
)

// lockKey serializes test packages that share the test database ("argostst" in ASCII).
const lockKey = 0x6172676f73747374

// Env holds the owner and app pools of a freshly migrated test database.
type Env struct {
	Owner *pgxpool.Pool
	App   *pgxpool.Pool
	// AppURL is the app connection string, for tests that build their own pool.
	AppURL string
}

// New recreates the argos schema, applies the migrations and returns both pools.
func New(t testing.TB) *Env {
	t.Helper()
	ownerURL, appURL := os.Getenv("ARGOS_TEST_OWNER_URL"), os.Getenv("ARGOS_TEST_APP_URL")
	if ownerURL == "" || appURL == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("ARGOS_TEST_OWNER_URL and ARGOS_TEST_APP_URL are required in CI")
		}
		t.Skip("database URLs not set")
	}
	ctx := t.Context()

	owner, err := db.Open(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)

	var name string
	if err := owner.QueryRow(ctx, "SELECT current_database()").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(name, "_test") {
		t.Fatalf("refusing to reset database %q: name must end in _test", name)
	}

	// Hold the lock on a dedicated session until the test ends.
	lock, err := pgx.Connect(ctx, ownerURL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lock.Exec(ctx, "SELECT pg_advisory_lock($1)", lockKey); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Close(context.Background()) })

	for _, q := range []string{
		"DROP SCHEMA IF EXISTS argos CASCADE",
		"CREATE SCHEMA argos",
		"REVOKE ALL ON SCHEMA argos FROM PUBLIC",
		"GRANT USAGE ON SCHEMA argos TO argos_app",
	} {
		if _, err := owner.Exec(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if _, err := db.Migrate(ctx, owner); err != nil {
		t.Fatal(err)
	}

	app, err := db.Open(ctx, appURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)

	return &Env{Owner: owner, App: app, AppURL: appURL}
}

// Tenant creates an active tenant and returns its id.
func (e *Env) Tenant(t testing.TB, slug string) string {
	t.Helper()
	var id string
	if err := e.Owner.QueryRow(t.Context(),
		"INSERT INTO tenants (name, slug) VALUES ($1, $2) RETURNING id::text",
		"Empresa "+slug, slug).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// User creates an active staff user and returns its id.
func (e *Env) User(t testing.TB, name string) string {
	t.Helper()
	var id string
	if err := e.Owner.QueryRow(t.Context(),
		"INSERT INTO users (display_name, kind) VALUES ($1, 'staff') RETURNING id::text", name).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// Assign gives the user a role code in the tenant.
func (e *Env) Assign(t testing.TB, userID, tenantID, role string) {
	t.Helper()
	if _, err := e.Owner.Exec(t.Context(), `
		INSERT INTO tenant_assignments (user_id, tenant_id, role_id)
		SELECT $1::uuid, $2::uuid, id FROM roles WHERE code = $3`, userID, tenantID, role); err != nil {
		t.Fatal(err)
	}
}

// Site creates a site in the tenant through the app role and returns its id.
func (e *Env) Site(t testing.TB, tenantID, name string) string {
	t.Helper()
	var id string
	err := tenancy.InTx(t.Context(), e.App, tenantID, func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(),
			"INSERT INTO sites (tenant_id, name) VALUES ($1, $2) RETURNING id::text", tenantID, name).Scan(&id)
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}
