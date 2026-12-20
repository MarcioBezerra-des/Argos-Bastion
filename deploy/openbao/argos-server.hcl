# Policy of the Argos server (AppRole "argos-server"), defined in the root namespace.
# Paths are namespace-qualified: "tenants/<tenant-uuid>/..." is the namespace of one company.
#
# The server can create a company namespace and its kv mount, and read and write secrets
# inside company namespaces and the platform namespace. It cannot read or change policies,
# auth methods, audit devices or anything in the root namespace.

# Create one namespace per company under "tenants".
path "tenants/sys/namespaces/+" {
  capabilities = ["create", "read", "update"]
}

# Enable the kv-v2 engine at "kv" inside each company namespace.
path "tenants/+/sys/mounts/kv" {
  capabilities = ["create", "read", "update"]
}

# Company secrets: connector tokens and Bastion credentials.
path "tenants/+/kv/data/*" {
  capabilities = ["create", "read", "update", "delete"]
}
path "tenants/+/kv/metadata/*" {
  capabilities = ["read", "list"]
}

# Platform secrets (for example TOTP seeds).
path "platform/kv/data/*" {
  capabilities = ["create", "read", "update", "delete"]
}
path "platform/kv/metadata/*" {
  capabilities = ["read", "list"]
}
