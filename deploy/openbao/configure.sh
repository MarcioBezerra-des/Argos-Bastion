#!/bin/sh
# One-time OpenBao configuration for Argos. Run by the owner with sudo after init and unseal.
# Asks for the root token without echo, configures everything, then REVOKES the root token.
# Safe to re-run with a new root token (bao operator generate-root).
set -eu

here=$(cd "$(dirname "$0")" && pwd)
export BAO_ADDR=https://127.0.0.1:8200
export BAO_CACERT=/etc/argos/openbao-ca.pem

if [ -z "${BAO_TOKEN:-}" ]; then
	printf 'Root token: '
	stty -echo
	read -r BAO_TOKEN
	stty echo
	printf '\n'
	export BAO_TOKEN
fi
trap 'bao token revoke -self >/dev/null 2>&1 && echo "root token revoked" || echo "WARNING: revoke the root token by hand"' EXIT

# Audit log of every request (values are HMAC-hashed by OpenBao).
install -d -m 750 -o openbao -g openbao /var/log/openbao
bao audit list 2>/dev/null | grep -q '^file/' || bao audit enable file file_path=/var/log/openbao/audit.log

# Namespaces: "platform" for platform secrets, "tenants/<uuid>" for each company.
for ns in platform tenants; do
	bao namespace lookup "$ns" >/dev/null 2>&1 || bao namespace create "$ns" >/dev/null
done
bao secrets list -ns=platform 2>/dev/null | grep -q '^kv/' || bao secrets enable -ns=platform -path=kv kv-v2 >/dev/null

# Policy and AppRole of the Argos server. Tokens and secret IDs only work from localhost.
bao policy write argos-server "$here/argos-server.hcl" >/dev/null
bao auth list 2>/dev/null | grep -q '^approle/' || bao auth enable approle >/dev/null
bao write auth/approle/role/argos-server \
	token_policies=argos-server token_ttl=1h token_max_ttl=24h \
	token_bound_cidrs=127.0.0.1/32 secret_id_bound_cidrs=127.0.0.1/32 \
	secret_id_ttl=0 secret_id_num_uses=0 >/dev/null

umask 077
bao read -field=role_id auth/approle/role/argos-server/role-id > /etc/argos/openbao-role-id
bao write -f -field=secret_id auth/approle/role/argos-server/secret-id > /etc/argos/openbao-secret-id
echo "AppRole credentials written to /etc/argos (root only)"
