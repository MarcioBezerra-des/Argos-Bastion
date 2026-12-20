-- 0001: platform tables, tenants and the first tenant table (sites) with forced RLS.
--
-- Conventions (docs/03-modelo-dados.md):
--   * uuid v7 keys, timestamptz, soft delete (deleted_at, deleted_by), optimistic lock (version).
--   * Tenant tables: tenant_id NOT NULL, ENABLE + FORCE RLS, policy on argos.current_tenant().
--   * Tenant tables expose UNIQUE (tenant_id, id); children reference (tenant_id, parent_id)
--     so a row can never point at a parent of another tenant.
--   * argos_app gets explicit grants only. Tenant tables never get DELETE (purge is a separate job),
--     INSERT never covers id, and UPDATE never covers id or tenant_id.
--   * FORCE RLS also binds argos_owner: a data migration on a tenant table must set app.tenant_id
--     per tenant, or it silently touches zero rows.

-- Tenant of the current transaction, set by the server with set_config('app.tenant_id', id, true).
-- Unset or empty means NULL, which matches no row.
CREATE FUNCTION current_tenant() RETURNS uuid
    LANGUAGE sql STABLE PARALLEL SAFE
    SET search_path = pg_catalog
AS $$ SELECT NULLIF(current_setting('app.tenant_id', true), '')::uuid $$;

REVOKE ALL ON FUNCTION current_tenant() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION current_tenant() TO argos_app;

-- Platform ------------------------------------------------------------------

CREATE TABLE tenants (
    id                uuid PRIMARY KEY DEFAULT uuidv7(),
    name              text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    slug              text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9][a-z0-9-]{1,62}$'),
    status            text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    settings          jsonb NOT NULL DEFAULT '{}'::jsonb,
    session_recording boolean NOT NULL DEFAULT false,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    deleted_at        timestamptz,
    deleted_by        uuid,
    version           integer NOT NULL DEFAULT 1
);

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    display_name  text NOT NULL CHECK (length(display_name) BETWEEN 1 AND 200),
    email         text CHECK (email IS NULL OR length(email) <= 320),
    kind          text NOT NULL CHECK (kind IN ('staff', 'client', 'breakglass')),
    status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
    last_login_at timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    deleted_at    timestamptz,
    deleted_by    uuid,
    version       integer NOT NULL DEFAULT 1
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email)) WHERE email IS NOT NULL AND deleted_at IS NULL;

-- Identity is (provider, issuer, subject). For Entra the issuer carries the tid and subject is the oid.
CREATE TABLE user_identities (
    id                  uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id             uuid NOT NULL REFERENCES users (id),
    provider            text NOT NULL CHECK (provider IN ('ad', 'entra', 'local')),
    issuer              text NOT NULL,
    subject             text NOT NULL,
    tenant_directory_id text,
    created_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider, issuer, subject)
);
CREATE INDEX user_identities_user_idx ON user_identities (user_id);

CREATE TABLE roles (
    id   smallint PRIMARY KEY,
    code text NOT NULL UNIQUE
);
INSERT INTO roles (id, code) VALUES
    (1, 'platform_admin'),
    (2, 'manager'),
    (3, 'soc_analyst'),
    (4, 'noc_analyst'),
    (5, 'technician'),
    (6, 'client_user'),
    (7, 'auditor');

-- Platform table that carries tenant_id: it decides which tenants a user may enter,
-- so it is read before any tenant is active and is not under tenant RLS.
CREATE TABLE tenant_assignments (
    user_id    uuid NOT NULL REFERENCES users (id),
    tenant_id  uuid NOT NULL REFERENCES tenants (id),
    role_id    smallint NOT NULL REFERENCES roles (id),
    granted_by uuid REFERENCES users (id),
    granted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, tenant_id, role_id)
);
CREATE INDEX tenant_assignments_tenant_idx ON tenant_assignments (tenant_id);

-- Read only for now. Writes to platform tables arrive with the admin and login paths
-- (tasks 1.6 to 1.8), each with the narrowest grant that path needs.
GRANT SELECT ON tenants, users, user_identities, roles, tenant_assignments TO argos_app;

-- Tenant --------------------------------------------------------------------

CREATE TABLE sites (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid NOT NULL REFERENCES tenants (id),
    name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    address    text,
    lat        double precision CHECK (lat BETWEEN -90 AND 90),
    lon        double precision CHECK (lon BETWEEN -180 AND 180),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    deleted_by uuid,
    version    integer NOT NULL DEFAULT 1,
    UNIQUE (tenant_id, id)
);
CREATE UNIQUE INDEX sites_name_key ON sites (tenant_id, lower(name)) WHERE deleted_at IS NULL;

ALTER TABLE sites ENABLE ROW LEVEL SECURITY;
ALTER TABLE sites FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sites
    USING (tenant_id = current_tenant())
    WITH CHECK (tenant_id = current_tenant());

-- Column grants: the app never chooses id (no existence oracle through unique violations)
-- and never rewrites id or tenant_id.
GRANT SELECT ON sites TO argos_app;
GRANT INSERT (tenant_id, name, address, lat, lon) ON sites TO argos_app;
GRANT UPDATE (name, address, lat, lon, updated_at, deleted_at, deleted_by, version) ON sites TO argos_app;
