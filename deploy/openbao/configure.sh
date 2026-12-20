#!/bin/sh
# One-time OpenBao configuration for Argos. Run by the owner with sudo after init and unseal.
# Asks for the root token without echo, configures everything, then REVOKES the root token.
# Re-run with a new root token (bao operator generate-root) to rotate the AppRole secret ID.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
export BAO_ADDR=https://127.0.0.1:8200
export BAO_CACERT=/usr/local/share/argos/openbao-ca.pem
creds=/etc/argos

trap 'exit 1' INT TERM HUP
if [ -z "${BAO_TOKEN:-}" ]; then
	printf 'Root token: '
	trap 'stty echo' EXIT
	stty -echo
	read -r BAO_TOKEN
	stty echo
	printf '\n'
	export BAO_TOKEN
fi
if ! bao token lookup >/dev/null 2>&1; then
	echo "token invalid or already revoked: create a new one with bao operator generate-root" >&2
	exit 1
fi
# Revoke the root token only on success. On failure it stays valid so the run can be
# repeated after a fix (the owner already holds it from init or generate-root).
trap 'rc=$?; set +e; stty echo 2>/dev/null
if [ "$rc" = 0 ]; then
	bao token revoke -self >/dev/null 2>&1 && echo "root token revoked" || echo "WARNING: revoke the root token by hand: bao token revoke -self"
else
	echo "FAILED: root token NOT revoked. Fix and run again, or revoke it: bao token revoke -self" >&2
fi' EXIT

# The audit device is declared in openbao.hcl (OpenBao refuses API-created ones). Refuse to go on without it.
if ! bao audit list 2>/dev/null | grep -q '^file/'; then
	echo "audit device file/ missing: run setup-vm.sh again" >&2
	exit 1
fi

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
	secret_id_ttl=2160h secret_id_num_uses=0 >/dev/null

# Rotate: destroy every existing secret ID, then issue one new one (valid 90 days).
for acc in $(bao list -format=json auth/approle/role/argos-server/secret-id 2>/dev/null | grep -oE '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}' || true); do
	bao write -f auth/approle/role/argos-server/secret-id-accessor/destroy secret_id_accessor="$acc" >/dev/null
done

umask 077
tmp=$(mktemp -d "$creds"/.approle.XXXXXX)
bao read -field=role_id auth/approle/role/argos-server/role-id > "$tmp/role-id"
bao write -f -field=secret_id auth/approle/role/argos-server/secret-id > "$tmp/secret-id"
[ -s "$tmp/role-id" ] && [ -s "$tmp/secret-id" ]
mv "$tmp/role-id" "$creds"/openbao-role-id
mv "$tmp/secret-id" "$creds"/openbao-secret-id
rmdir "$tmp"
echo "AppRole credentials written to $creds (root only); secret ID expires in 90 days: re-run this script to rotate"
