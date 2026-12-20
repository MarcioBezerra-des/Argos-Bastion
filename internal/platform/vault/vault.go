// Package vault stores and reads secrets in OpenBao.
//
// Each company has its own namespace, "tenants/<tenant-uuid>", with a kv-v2 engine at "kv".
// The namespace is always taken from the tenancy scope of the request, so a handler can only
// reach the secrets of the company it is serving. The database keeps only the Ref.
package vault

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	approle "github.com/openbao/openbao/api/auth/approle/v2"
	openbao "github.com/openbao/openbao/api/v2"

	"github.com/MarcioBezerra-des/Argos-Bastion/internal/tenancy"
)

// Errors returned by the client.
var (
	ErrNotFound   = errors.New("vault: secret not found")
	ErrInvalidRef = errors.New("vault: invalid secret reference")
)

// Ref points at a secret inside a company namespace, for example "connectors/<uuid>".
type Ref string

var refPattern = regexp.MustCompile(`^(connectors|targets)/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Valid reports whether the reference has an allowed kind and a lowercase UUID.
func (r Ref) Valid() bool { return refPattern.MatchString(string(r)) }

// Config holds the connection settings. RoleID and SecretID are the AppRole credentials.
type Config struct {
	Addr       string
	CACertFile string
	RoleID     string
	SecretID   string
}

// String hides the secret ID, so printing a Config never leaks it.
func (c Config) String() string {
	return fmt.Sprintf("vault.Config{Addr:%q CACertFile:%q RoleID:%q SecretID:[redacted]}", c.Addr, c.CACertFile, c.RoleID)
}

// GoString hides the secret ID in %#v output.
func (c Config) GoString() string { return c.String() }

// LogValue hides the secret ID in structured logs.
func (c Config) LogValue() slog.Value {
	return slog.GroupValue(slog.String("addr", c.Addr), slog.String("role_id", c.RoleID))
}

// minLoginInterval keeps a renewal problem from turning into a tight login loop.
const minLoginInterval = 5 * time.Second

// Client is an authenticated OpenBao client. It renews its token in the background.
type Client struct {
	mu  sync.RWMutex
	api *openbao.Client
	cfg Config
	log *slog.Logger
}

// New validates the configuration, logs in with AppRole and starts token renewal,
// which stops when ctx ends.
func New(ctx context.Context, cfg Config, log *slog.Logger) (*Client, error) {
	if err := checkAddr(cfg); err != nil {
		return nil, err
	}
	conf := openbao.DefaultConfig()
	conf.Address = cfg.Addr
	conf.Timeout = 15 * time.Second
	if cfg.CACertFile != "" {
		if err := conf.ConfigureTLS(&openbao.TLSConfig{CACert: cfg.CACertFile}); err != nil {
			return nil, fmt.Errorf("vault: tls: %w", err)
		}
	}
	api, err := openbao.NewClient(conf)
	if err != nil {
		return nil, fmt.Errorf("vault: client: %w", err)
	}
	api.ClearNamespace()

	c := &Client{api: api, cfg: cfg, log: log}
	secret, err := c.login(ctx)
	if err != nil {
		return nil, err
	}
	go c.renew(ctx, secret)
	return c, nil
}

// checkAddr requires HTTPS, except plain HTTP on loopback for local test servers.
func checkAddr(cfg Config) error {
	u, err := url.Parse(cfg.Addr)
	if err != nil {
		return fmt.Errorf("vault: address: %w", err)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		if ip := net.ParseIP(u.Hostname()); ip != nil && ip.IsLoopback() {
			return nil
		}
	}
	return fmt.Errorf("vault: address %q must use https (http only on loopback)", cfg.Addr)
}

// login authenticates on a separate client so the network call does not hold the lock;
// only the token swap happens under it.
func (c *Client) login(ctx context.Context) (*openbao.Secret, error) {
	auth, err := approle.NewAppRoleAuth(c.cfg.RoleID, &approle.SecretID{FromString: c.cfg.SecretID})
	if err != nil {
		return nil, fmt.Errorf("vault: approle: %w", err)
	}
	c.mu.RLock()
	lc, err := c.api.Clone()
	c.mu.RUnlock()
	if err != nil {
		return nil, fmt.Errorf("vault: clone: %w", err)
	}
	lc.ClearNamespace()
	secret, err := lc.Auth().Login(ctx, auth)
	if err != nil {
		return nil, fmt.Errorf("vault: login: %w", err)
	}
	if secret == nil || secret.Auth == nil {
		return nil, errors.New("vault: login returned no token")
	}
	c.mu.Lock()
	c.api.SetToken(secret.Auth.ClientToken)
	c.mu.Unlock()
	return secret, nil
}

// renew keeps the token alive and logs in again when it can no longer be renewed.
func (c *Client) renew(ctx context.Context, secret *openbao.Secret) {
	for ctx.Err() == nil {
		started := time.Now()
		c.mu.RLock()
		w, err := c.api.NewLifetimeWatcher(&openbao.LifetimeWatcherInput{Secret: secret})
		c.mu.RUnlock()
		if err == nil {
			go w.Start()
			select {
			case <-ctx.Done():
				w.Stop()
				return
			case err = <-w.DoneCh():
				w.Stop()
			}
		}
		if err != nil {
			c.log.WarnContext(ctx, "vault token renewal failed; logging in again", slog.Any("error", err))
		}
		if wait := minLoginInterval - time.Since(started); wait > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
		}
		for ctx.Err() == nil {
			if secret, err = c.login(ctx); err == nil {
				break
			}
			c.log.ErrorContext(ctx, "vault login failed", slog.Any("error", err))
			select {
			case <-ctx.Done():
			case <-time.After(30 * time.Second):
			}
		}
	}
}

// ns returns a copy of the client bound to a namespace.
func (c *Client) ns(namespace string) *openbao.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.api.WithNamespace(namespace)
}

func tenantNamespace(tenantID string) (string, error) {
	if !tenancy.ValidID(tenantID) {
		return "", tenancy.ErrNoTenant
	}
	return "tenants/" + strings.ToLower(tenantID), nil
}

// EnsureTenant creates the company namespace and its kv-v2 engine. Safe to call again.
func (c *Client) EnsureTenant(ctx context.Context, tenantID string) error {
	ns, err := tenantNamespace(tenantID)
	if err != nil {
		return err
	}
	id := strings.TrimPrefix(ns, "tenants/")
	parent := c.ns("tenants")
	existing, err := parent.Logical().ReadWithContext(ctx, "sys/namespaces/"+id)
	if err != nil {
		return fmt.Errorf("vault: read namespace: %w", err)
	}
	if existing == nil {
		if _, err := parent.Logical().WriteWithContext(ctx, "sys/namespaces/"+id, nil); err != nil {
			return fmt.Errorf("vault: create namespace: %w", err)
		}
	}
	nc := c.ns(ns)
	mount, err := nc.Logical().ReadWithContext(ctx, "sys/mounts/kv")
	if err != nil {
		var re *openbao.ResponseError
		if !errors.As(err, &re) || (re.StatusCode != 400 && re.StatusCode != 404) {
			return fmt.Errorf("vault: read kv mount: %w", err)
		}
		mount = nil
	}
	if mount == nil {
		err = nc.Sys().MountWithContext(ctx, "kv", &openbao.MountInput{
			Type:    "kv",
			Options: map[string]string{"version": "2"},
		})
		if err != nil {
			return fmt.Errorf("vault: mount kv: %w", err)
		}
		return nil
	}
	typ, _ := mount.Data["type"].(string)
	opts, _ := mount.Data["options"].(map[string]any)
	version, _ := opts["version"].(string)
	if typ != "kv" || version != "2" {
		return fmt.Errorf("vault: %s/kv is %s version %q, want kv version 2", ns, typ, version)
	}
	return nil
}

func (c *Client) kv(ctx context.Context, ref Ref) (*openbao.KVv2, error) {
	if !ref.Valid() {
		return nil, ErrInvalidRef
	}
	scope, ok := tenancy.FromContext(ctx)
	if !ok {
		return nil, tenancy.ErrNoTenant
	}
	ns, err := tenantNamespace(scope.TenantID)
	if err != nil {
		return nil, err
	}
	return c.ns(ns).KVv2("kv"), nil
}

// Put writes a secret of the request's company.
func (c *Client) Put(ctx context.Context, ref Ref, data map[string]string) error {
	kv, err := c.kv(ctx, ref)
	if err != nil {
		return err
	}
	values := make(map[string]any, len(data))
	for k, v := range data {
		values[k] = v
	}
	if _, err := kv.Put(ctx, string(ref), values); err != nil {
		return fmt.Errorf("vault: put %s: %w", ref, err)
	}
	return nil
}

// Get reads a secret of the request's company.
func (c *Client) Get(ctx context.Context, ref Ref) (map[string]string, error) {
	kv, err := c.kv(ctx, ref)
	if err != nil {
		return nil, err
	}
	s, err := kv.Get(ctx, string(ref))
	if errors.Is(err, openbao.ErrSecretNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("vault: get %s: %w", ref, err)
	}
	out := make(map[string]string, len(s.Data))
	for k, v := range s.Data {
		str, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("vault: get %s: field %q is not a string", ref, k)
		}
		out[k] = str
	}
	return out, nil
}
