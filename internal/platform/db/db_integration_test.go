package db_test

// Integration tests against a real PostgreSQL prepared with deploy/postgres/bootstrap.sql.
//
//   ARGOS_TEST_OWNER_URL  connection as argos_owner to a database whose name ends in _test
//   ARGOS_TEST_APP_URL    connection as argos_app to the same database
//
// Without them the tests are skipped locally and fail in CI.

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcioBezerra-des/Argos-Bastion/internal/platform/db"
	"github.com/MarcioBezerra-des/Argos-Bastion/internal/tenancy"
)

// Platform tables that carry tenant_id but are deliberately outside tenant RLS.
// Every entry needs a reason in the migration that creates it.
var platformTablesWithTenantID = map[string]bool{
	"tenant_assignments": true,
}

type env struct {
	owner, app *pgxpool.Pool
	tenantA    string
	tenantB    string
	siteA      string
	siteB      string
}

func setup(t *testing.T) *env {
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

	e := &env{owner: owner, app: app}
	for _, p := range []struct {
		slug       string
		tenant, st *string
	}{{"alfa", &e.tenantA, &e.siteA}, {"beta", &e.tenantB, &e.siteB}} {
		if err := owner.QueryRow(ctx,
			"INSERT INTO tenants (name, slug) VALUES ($1, $2) RETURNING id::text",
			"Empresa "+p.slug, p.slug).Scan(p.tenant); err != nil {
			t.Fatal(err)
		}
		err := tenancy.InTx(ctx, app, *p.tenant, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, "INSERT INTO sites (tenant_id, name) VALUES ($1, 'Matriz') RETURNING id::text",
				*p.tenant).Scan(p.st)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func sqlState(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func countSites(ctx context.Context, tx pgx.Tx) (int, error) {
	var n int
	err := tx.QueryRow(ctx, "SELECT count(*) FROM sites").Scan(&n)
	return n, err
}

func TestMigrateIsIdempotent(t *testing.T) {
	e := setup(t)
	applied, err := db.Migrate(t.Context(), e.owner)
	if err != nil || len(applied) != 0 {
		t.Fatalf("second run applied %v, err %v", applied, err)
	}
}

func TestAppRoleCannotBypassRLS(t *testing.T) {
	e := setup(t)
	var super, bypass bool
	var owned int
	err := e.app.QueryRow(t.Context(), `
		SELECT r.rolsuper, r.rolbypassrls,
		       (SELECT count(*) FROM pg_class c WHERE c.relowner = r.oid)
		FROM pg_roles r WHERE r.rolname = current_user`).Scan(&super, &bypass, &owned)
	if err != nil {
		t.Fatal(err)
	}
	if super || bypass || owned != 0 {
		t.Fatalf("argos_app: superuser=%v bypassrls=%v owns %d relations", super, bypass, owned)
	}
}

// Guards every current and future relation with a tenant_id column:
//   - tables: RLS enabled and forced, at least one policy, and every policy is the exact
//     tenant policy (ALL commands, permissive, for PUBLIC, USING and WITH CHECK on current_tenant());
//   - argos_app has no DELETE, cannot insert id, cannot update id or tenant_id;
//   - materialized views are refused (no RLS); views must be security_invoker.
func TestEveryTenantTableIsIsolated(t *testing.T) {
	e := setup(t)
	const tenantExpr = "(tenant_id = current_tenant())"
	rows, err := e.owner.Query(t.Context(), `
		SELECT c.relname, c.relkind::text, c.relrowsecurity, c.relforcerowsecurity,
		       coalesce('security_invoker=true' = ANY (c.reloptions), false),
		       (SELECT count(*) FROM pg_policy p WHERE p.polrelid = c.oid),
		       (SELECT count(*) FROM pg_policy p WHERE p.polrelid = c.oid AND NOT (
		            p.polcmd = '*' AND p.polpermissive AND p.polroles = '{0}'
		            AND pg_get_expr(p.polqual, p.polrelid) = $1
		            AND pg_get_expr(p.polwithcheck, p.polrelid) = $1)),
		       has_table_privilege('argos_app', c.oid, 'DELETE'),
		       has_column_privilege('argos_app', c.oid, 'tenant_id', 'UPDATE'),
		       CASE WHEN EXISTS (SELECT 1 FROM pg_attribute i
		                         WHERE i.attrelid = c.oid AND i.attname = 'id' AND NOT i.attisdropped)
		            THEN has_column_privilege('argos_app', c.oid, 'id', 'INSERT')
		                 OR has_column_privilege('argos_app', c.oid, 'id', 'UPDATE')
		            ELSE false END
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'tenant_id' AND NOT a.attisdropped
		WHERE n.nspname = 'argos' AND c.relkind IN ('r', 'p', 'v', 'm', 'f')`, tenantExpr)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	checked := 0
	for rows.Next() {
		var name, kind string
		var rls, force, invoker, del, updTenant, writeID bool
		var policies, badPolicies int
		if err := rows.Scan(&name, &kind, &rls, &force, &invoker, &policies, &badPolicies,
			&del, &updTenant, &writeID); err != nil {
			t.Fatal(err)
		}
		if platformTablesWithTenantID[name] {
			continue
		}
		checked++
		switch kind {
		case "m", "f":
			t.Errorf("%s: relkind %s cannot be protected by RLS", name, kind)
			continue
		case "v":
			if !invoker {
				t.Errorf("%s: view must be created WITH (security_invoker = true)", name)
			}
			continue
		}
		if !rls || !force || policies == 0 || badPolicies != 0 {
			t.Errorf("%s: rls=%v force=%v policies=%d nonconforming=%d (want %s)",
				name, rls, force, policies, badPolicies, tenantExpr)
		}
		if del || updTenant || writeID {
			t.Errorf("%s: argos_app delete=%v update(tenant_id)=%v write(id)=%v, all must be false",
				name, del, updTenant, writeID)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no tenant tables found; the guard is not checking anything")
	}
}

// The app role cannot create objects, touch the migration history, become the owner,
// or reach other databases.
func TestAppRoleBoundaries(t *testing.T) {
	e := setup(t)
	ctx := t.Context()
	for _, q := range []string{
		"CREATE TABLE argos.evil (id int)",
		"CREATE TABLE public.evil (id int)",
		"CREATE TEMP TABLE sites (id int)",
		"SELECT count(*) FROM schema_migrations",
		"UPDATE schema_migrations SET checksum = 'x'",
		"SET ROLE argos_owner",
		"INSERT INTO tenants (name, slug) VALUES ('X', 'xx')",
		"UPDATE tenant_assignments SET role_id = 1",
	} {
		_, err := e.app.Exec(ctx, q)
		if sqlState(err) != "42501" {
			t.Errorf("%s: err = %v, want 42501", q, err)
		}
	}

	var otherDB bool
	if err := e.app.QueryRow(ctx, "SELECT has_database_privilege('postgres', 'CONNECT')").Scan(&otherDB); err != nil {
		t.Fatal(err)
	}
	if otherDB {
		t.Error("argos_app can connect to the postgres database")
	}
}

func TestExplicitIDIsRefused(t *testing.T) {
	e := setup(t)
	err := tenancy.InTx(t.Context(), e.app, e.tenantA, func(tx pgx.Tx) error {
		// Reusing tenant B's id must not reveal that it exists (no 23505).
		_, err := tx.Exec(t.Context(), "INSERT INTO sites (id, tenant_id, name) VALUES ($1, $2, 'Copia')", e.siteB, e.tenantA)
		return err
	})
	if sqlState(err) != "42501" {
		t.Fatalf("err = %v, want 42501 (no INSERT privilege on id)", err)
	}
}

func TestGarbageTenantSettingFailsClosed(t *testing.T) {
	e := setup(t)
	ctx := t.Context()
	for _, v := range []string{"", "lixo", "00000000-0000-0000-0000-000000000000"} {
		err := pgx.BeginFunc(ctx, e.app, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", v); err != nil {
				return err
			}
			n, err := countSites(ctx, tx)
			if err == nil && n != 0 {
				t.Errorf("app.tenant_id=%q: saw %d sites", v, n)
			}
			return err
		})
		if v == "lixo" {
			if sqlState(err) != "22P02" {
				t.Errorf("app.tenant_id=%q: err = %v, want 22P02", v, err)
			}
		} else if err != nil {
			t.Errorf("app.tenant_id=%q: %v", v, err)
		}
	}
}

// A session-level SET (not LOCAL) must not survive the connection going back to the pool.
func TestSessionSetDoesNotLeakThroughPool(t *testing.T) {
	e := setup(t)
	ctx := t.Context()
	u := os.Getenv("ARGOS_TEST_APP_URL")
	sep := "?"
	if strings.Contains(u, "?") {
		sep = "&"
	}
	pool, err := db.Open(ctx, u+sep+"pool_max_conns=1")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, "SELECT set_config('app.tenant_id', $1, false)", e.tenantA); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "SET search_path = public"); err != nil {
		t.Fatal(err)
	}

	var tenant, schema string
	var n int
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, "SELECT coalesce(current_setting('app.tenant_id', true), ''), current_schema()").Scan(&tenant, &schema); err != nil {
			return err
		}
		return tx.QueryRow(ctx, "SELECT count(*) FROM sites").Scan(&n)
	})
	if err != nil {
		t.Fatal(err)
	}
	if tenant != "" || schema != db.Schema || n != 0 {
		t.Fatalf("after release: app.tenant_id=%q schema=%q sites=%d; want empty, %q, 0", tenant, schema, n, db.Schema)
	}
}

func TestNoTenantSeesNothing(t *testing.T) {
	e := setup(t)
	ctx := t.Context()
	err := pgx.BeginFunc(ctx, e.app, func(tx pgx.Tx) error {
		n, err := countSites(ctx, tx)
		if err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("without tenant: saw %d sites, want 0", n)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	err = pgx.BeginFunc(ctx, e.app, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO sites (tenant_id, name) VALUES ($1, 'X')", e.tenantA)
		return err
	})
	if sqlState(err) != "42501" {
		t.Fatalf("insert without tenant: err = %v, want RLS violation 42501", err)
	}

	if !errors.Is(tenancy.InTx(ctx, e.app, "", func(pgx.Tx) error { return nil }), tenancy.ErrNoTenant) {
		t.Fatal("InTx with empty tenant must fail")
	}
}

func TestTenantSeesOnlyItsRows(t *testing.T) {
	e := setup(t)
	ctx := t.Context()
	err := tenancy.InTx(ctx, e.app, e.tenantA, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "SELECT id::text, tenant_id::text FROM sites")
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) ([2]string, error) {
			var v [2]string
			err := r.Scan(&v[0], &v[1])
			return v, err
		})
		if err != nil {
			return err
		}
		if len(ids) != 1 || ids[0][0] != e.siteA || ids[0][1] != e.tenantA {
			t.Errorf("tenant A saw %v, want only its own site", ids)
		}

		var n int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM sites WHERE id = $1", e.siteB).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			t.Error("tenant A can read tenant B's site by id")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTenantCannotWriteOtherTenant(t *testing.T) {
	e := setup(t)
	ctx := t.Context()

	cases := map[string]func(tx pgx.Tx) error{
		"insert row for B": func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "INSERT INTO sites (tenant_id, name) VALUES ($1, 'Intrusa')", e.tenantB)
			return err
		},
		"move own row to B": func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "UPDATE sites SET tenant_id = $1 WHERE id = $2", e.tenantB, e.siteA)
			return err
		},
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) {
			err := tenancy.InTx(ctx, e.app, e.tenantA, fn)
			if sqlState(err) != "42501" {
				t.Fatalf("err = %v, want RLS violation 42501", err)
			}
		})
	}

	t.Run("update B row", func(t *testing.T) {
		err := tenancy.InTx(ctx, e.app, e.tenantA, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, "UPDATE sites SET name = 'Alterada' WHERE id = $1", e.siteB)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 0 {
				t.Errorf("updated %d rows of tenant B", tag.RowsAffected())
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("delete is not granted", func(t *testing.T) {
		err := tenancy.InTx(ctx, e.app, e.tenantA, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "DELETE FROM sites WHERE id = $1", e.siteA)
			return err
		})
		if sqlState(err) != "42501" {
			t.Fatalf("err = %v, want insufficient_privilege 42501", err)
		}
	})
}

func TestAppCannotDisableRLS(t *testing.T) {
	e := setup(t)
	ctx := t.Context()
	for _, q := range []string{
		"ALTER TABLE sites DISABLE ROW LEVEL SECURITY",
		"ALTER TABLE sites NO FORCE ROW LEVEL SECURITY",
		"DROP POLICY tenant_isolation ON sites",
	} {
		_, err := e.app.Exec(ctx, q)
		if sqlState(err) != "42501" {
			t.Errorf("%s: err = %v, want 42501", q, err)
		}
	}

	// row_security = off makes queries that RLS would filter fail instead of bypassing it.
	err := tenancy.InTx(ctx, e.app, e.tenantA, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL row_security = off"); err != nil {
			return err
		}
		_, err := countSites(ctx, tx)
		return err
	})
	if sqlState(err) != "42501" {
		t.Fatalf("row_security=off: err = %v, want 42501", err)
	}
}

func TestTenantSettingDoesNotLeakAcrossTransactions(t *testing.T) {
	e := setup(t)
	ctx := t.Context()
	conn, err := e.app.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()

	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", e.tenantA)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		n, err := countSites(ctx, tx)
		if err == nil && n != 0 {
			t.Errorf("next transaction on the same connection saw %d sites", n)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInvalidTenantIsRejected(t *testing.T) {
	e := setup(t)
	err := tenancy.InTx(t.Context(), e.app, "not-a-uuid", func(pgx.Tx) error { return nil })
	if sqlState(err) != "22P02" {
		t.Fatalf("err = %v, want invalid_text_representation 22P02", err)
	}
}
