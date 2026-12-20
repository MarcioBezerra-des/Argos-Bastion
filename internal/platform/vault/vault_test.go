package vault_test

// Integration tests against a throwaway OpenBao dev server:
//
//   ARGOS_TEST_BAO_ADDR   for example http://127.0.0.1:18200
//   ARGOS_TEST_BAO_TOKEN  root token of that dev server (never a real one)
//
// The test applies the real policy from deploy/openbao/argos-server.hcl and logs in
// through AppRole exactly like the server does.

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	openbao "github.com/openbao/openbao/api/v2"

	"github.com/MarcioBezerra-des/Argos-Bastion/internal/platform/vault"
	"github.com/MarcioBezerra-des/Argos-Bastion/internal/tenancy"
)

const (
	tenantA = "0190a3c4-0000-7000-8000-00000000000a"
	tenantB = "0190a3c4-0000-7000-8000-00000000000b"
)

// newRef returns a reference that no earlier run used, since the dev server keeps state.
func newRef(t *testing.T) vault.Ref {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	return vault.Ref(fmt.Sprintf("connectors/%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]))
}

type harness struct {
	root   *openbao.Client
	server *openbao.Client // raw client with the server's token, for negative checks
	client *vault.Client
}

func setup(t *testing.T) *harness {
	t.Helper()
	addr, token := os.Getenv("ARGOS_TEST_BAO_ADDR"), os.Getenv("ARGOS_TEST_BAO_TOKEN")
	if addr == "" || token == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("ARGOS_TEST_BAO_ADDR and ARGOS_TEST_BAO_TOKEN are required in CI")
		}
		t.Skip("OpenBao test server not set")
	}
	ctx := t.Context()

	conf := openbao.DefaultConfig()
	conf.Address = addr
	root, err := openbao.NewClient(conf)
	if err != nil {
		t.Fatal(err)
	}
	root.SetToken(token)
	root.ClearNamespace()

	// Same layout configure.sh creates.
	for _, ns := range []string{"platform", "tenants"} {
		if s, _ := root.Logical().ReadWithContext(ctx, "sys/namespaces/"+ns); s == nil {
			if _, err := root.Logical().WriteWithContext(ctx, "sys/namespaces/"+ns, nil); err != nil {
				t.Fatal(err)
			}
		}
	}
	policy, err := os.ReadFile("../../../deploy/openbao/argos-server.hcl")
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Sys().PutPolicyWithContext(ctx, "argos-server", string(policy)); err != nil {
		t.Fatal(err)
	}
	auths, err := root.Sys().ListAuthWithContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := auths["approle/"]; !ok {
		if err := root.Sys().EnableAuthWithOptionsWithContext(ctx, "approle", &openbao.EnableAuthOptions{Type: "approle"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := root.Logical().WriteWithContext(ctx, "auth/approle/role/argos-server", map[string]any{
		"token_policies": "argos-server", "token_ttl": "1h",
	}); err != nil {
		t.Fatal(err)
	}
	rid, err := root.Logical().ReadWithContext(ctx, "auth/approle/role/argos-server/role-id")
	if err != nil {
		t.Fatal(err)
	}
	sid, err := root.Logical().WriteWithContext(ctx, "auth/approle/role/argos-server/secret-id", nil)
	if err != nil {
		t.Fatal(err)
	}

	cctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	client, err := vault.New(cctx, vault.Config{
		Addr:     addr,
		RoleID:   rid.Data["role_id"].(string),
		SecretID: sid.Data["secret_id"].(string),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}

	login, err := root.Logical().WriteWithContext(ctx, "auth/approle/login", map[string]any{
		"role_id": rid.Data["role_id"], "secret_id": sid.Data["secret_id"],
	})
	if err != nil {
		t.Fatal(err)
	}
	server, err := root.Clone()
	if err != nil {
		t.Fatal(err)
	}
	server.SetToken(login.Auth.ClientToken)
	server.ClearNamespace()

	for _, id := range []string{tenantA, tenantB} {
		if err := client.EnsureTenant(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	return &harness{root: root, server: server, client: client}
}

func scoped(ctx context.Context, tenant string) context.Context {
	return tenancy.WithScope(ctx, tenancy.Scope{TenantID: tenant, UserID: "u", Roles: []string{"technician"}})
}

func TestEnsureTenantIsIdempotent(t *testing.T) {
	h := setup(t)
	if err := h.client.EnsureTenant(t.Context(), tenantA); err != nil {
		t.Fatal(err)
	}
}

func TestSecretsAreIsolatedPerTenant(t *testing.T) {
	h := setup(t)
	ctxA, ctxB := scoped(t.Context(), tenantA), scoped(t.Context(), tenantB)
	refX := newRef(t)

	if err := h.client.Put(ctxA, refX, map[string]string{"value": "valor-ficticio-a"}); err != nil {
		t.Fatal(err)
	}
	got, err := h.client.Get(ctxA, refX)
	if err != nil || got["value"] != "valor-ficticio-a" {
		t.Fatalf("tenant A read back %v, %v", got, err)
	}

	// Same reference under tenant B points at B's namespace: nothing there.
	if _, err := h.client.Get(ctxB, refX); !errors.Is(err, vault.ErrNotFound) {
		t.Fatalf("tenant B read A's secret: err = %v, want ErrNotFound", err)
	}
	if err := h.client.Put(ctxB, refX, map[string]string{"value": "valor-ficticio-b"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := h.client.Get(ctxA, refX); got["value"] != "valor-ficticio-a" {
		t.Fatalf("tenant B overwrote tenant A: %v", got)
	}
}

func TestRequiresScopeAndValidRef(t *testing.T) {
	h := setup(t)
	refX := newRef(t)
	if err := h.client.Put(t.Context(), refX, map[string]string{"k": "v"}); !errors.Is(err, tenancy.ErrNoTenant) {
		t.Errorf("no scope: err = %v, want ErrNoTenant", err)
	}
	ctxA := scoped(t.Context(), tenantA)
	for _, ref := range []vault.Ref{"", "../sys/policy/root", "connectors/x", "outros/0190a3c4-0000-7000-8000-0000000000c1"} {
		if _, err := h.client.Get(ctxA, ref); !errors.Is(err, vault.ErrInvalidRef) {
			t.Errorf("ref %q: err = %v, want ErrInvalidRef", ref, err)
		}
	}
	if err := h.client.EnsureTenant(t.Context(), "../root"); !errors.Is(err, tenancy.ErrNoTenant) {
		t.Errorf("EnsureTenant with bad id: err = %v", err)
	}
}

// The server's token must not reach anything outside its policy.
func TestServerTokenIsConfined(t *testing.T) {
	h := setup(t)
	ctx := t.Context()
	cases := []struct {
		ns, op, path string
	}{
		{"", "read", "sys/policy/argos-server"},
		{"", "write", "sys/policy/argos-server"},
		{"", "write", "sys/auth/evil"},
		{"", "read", "sys/audit"},
		{"", "read", "auth/approle/role/argos-server/role-id"},
		{"", "write", "secret/data/evil"},
		{"tenants/" + tenantA, "write", "sys/policies/acl/evil"},
		{"tenants/" + tenantA, "write", "sys/mounts/other"},
		{"tenants/" + tenantA, "write", "sys/namespaces/child"},
	}
	for _, c := range cases {
		cl := h.server.WithNamespace(c.ns)
		var err error
		if c.op == "read" {
			_, err = cl.Logical().ReadWithContext(ctx, c.path)
		} else {
			_, err = cl.Logical().WriteWithContext(ctx, c.path, map[string]any{"policy": "x", "type": "kv"})
		}
		var re *openbao.ResponseError
		if !errors.As(err, &re) || re.StatusCode != 403 {
			t.Errorf("%s %s/%s: err = %v, want 403", c.op, c.ns, c.path, err)
		}
	}
}

func TestRejectsPlainHTTPOutsideLoopback(t *testing.T) {
	_, err := vault.New(t.Context(), vault.Config{Addr: "http://10.0.0.5:8200"}, slog.Default())
	if err == nil || !strings.Contains(err.Error(), "https") {
		t.Fatalf("err = %v, want https requirement", err)
	}
}

func TestEnsureTenantRejectsWrongMount(t *testing.T) {
	h := setup(t)
	ctx := t.Context()
	odd := strings.TrimPrefix(string(newRef(t)), "connectors/")
	if _, err := h.root.WithNamespace("tenants").Logical().WriteWithContext(ctx, "sys/namespaces/"+odd, nil); err != nil {
		t.Fatal(err)
	}
	if err := h.root.WithNamespace("tenants/"+odd).Sys().MountWithContext(ctx, "kv",
		&openbao.MountInput{Type: "kv", Options: map[string]string{"version": "1"}}); err != nil {
		t.Fatal(err)
	}
	if err := h.client.EnsureTenant(ctx, odd); err == nil || !strings.Contains(err.Error(), "want kv version 2") {
		t.Fatalf("err = %v, want wrong-mount error", err)
	}
}

func TestConfigHidesSecretID(t *testing.T) {
	cfg := vault.Config{Addr: "https://127.0.0.1:8200", RoleID: "r", SecretID: "nao-deve-aparecer"} //nolint:gosec // fictitious value checked for redaction
	for _, out := range []string{fmt.Sprint(cfg), fmt.Sprintf("%+v", cfg), fmt.Sprintf("%#v", cfg)} {
		if strings.Contains(out, "nao-deve-aparecer") {
			t.Fatalf("secret ID printed: %s", out)
		}
	}
}

// Policy checks the guard relies on: no destroy, no metadata delete, no listing of companies,
// no engine changes in the platform namespace.
func TestServerTokenCannotDestroyOrEnumerate(t *testing.T) {
	h := setup(t)
	ctx := t.Context()
	ref := string(newRef(t))
	if err := h.client.Put(scoped(ctx, tenantA), vault.Ref(ref), map[string]string{"value": "v"}); err != nil {
		t.Fatal(err)
	}
	ns := h.server.WithNamespace("tenants/" + tenantA)
	checks := []struct {
		name string
		call func() error
	}{
		{"destroy versions", func() error {
			_, err := ns.Logical().WriteWithContext(ctx, "kv/destroy/"+ref, map[string]any{"versions": []int{1}})
			return err
		}},
		{"delete metadata", func() error { _, err := ns.Logical().DeleteWithContext(ctx, "kv/metadata/"+ref); return err }},
		{"list companies", func() error {
			_, err := h.server.WithNamespace("tenants").Logical().ListWithContext(ctx, "sys/namespaces")
			return err
		}},
		{"mount in platform", func() error {
			_, err := h.server.WithNamespace("platform").Logical().WriteWithContext(ctx, "sys/mounts/evil", map[string]any{"type": "kv"})
			return err
		}},
	}
	for _, c := range checks {
		var re *openbao.ResponseError
		if err := c.call(); !errors.As(err, &re) || re.StatusCode != 403 {
			t.Errorf("%s: err = %v, want 403", c.name, err)
		}
	}
}
