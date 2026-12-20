#!/bin/sh
# Generates a new root token from the unseal keys and runs configure.sh with it (configure.sh
# revokes it at the end), for example to rotate the server's AppRole secret ID.
#
# Why a script: since OpenBao 2.6 `bao operator generate-root` needs a valid token, and after
# configure.sh there is none. The legacy unauthenticated endpoint (/sys/generate-root) is off by
# default since 2.5.3 and only changes on restart (SIGHUP does not apply it). So this script:
#   1. turns the legacy endpoint on and restarts OpenBao (it seals): asks for unseal keys;
#   2. generates the root token: asks for unseal keys again;
#   3. runs configure.sh with the token;
#   4. turns the endpoint off and restarts (it seals again): asks for unseal keys a third time.
# Keys and token never go to the command line, a file or the screen. If anything fails, the
# original config is restored and OpenBao restarted (it must then be unsealed by hand).
# Run with sudo on the VM. Needs curl, jq and python3.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
conf=${ARGOS_BAO_CONFIG:-/etc/openbao/openbao.hcl}
unit=${ARGOS_BAO_UNIT:-openbao}
configure=${ARGOS_CONFIGURE:-$here/configure.sh}
export BAO_ADDR="${ARGOS_BAO_ADDR:-https://127.0.0.1:8200}"
cacert=${ARGOS_BAO_CACERT-/usr/local/share/argos/openbao-ca.pem}
if [ -n "$cacert" ]; then export BAO_CACERT="$cacert"; fi

for cmd in curl jq python3; do
	command -v "$cmd" >/dev/null || { echo "missing: $cmd" >&2; exit 1; }
done

api() { # METHOD PATH, JSON body on stdin
	if [ -n "$cacert" ]; then
		curl -sS --fail-with-body --cacert "$cacert" -X "$1" "$BAO_ADDR/v1/$2" --data-binary @-
	else
		curl -sS --fail-with-body -X "$1" "$BAO_ADDR/v1/$2" --data-binary @-
	fi
}

readkey() { # prompt; reads one unseal key into $key without echo
	printf '%s: ' "$1" >&2
	if [ -t 0 ]; then stty -echo; fi
	read -r key
	if [ -t 0 ]; then stty echo; fi
	printf '\n' >&2
}

restart() {
	systemctl restart "$unit"
	i=0
	until curl -s -o /dev/null ${cacert:+--cacert "$cacert"} "$BAO_ADDR/v1/sys/seal-status"; do
		i=$((i + 1)); [ "$i" -lt 30 ] || { echo "OpenBao did not come back" >&2; exit 1; }
		sleep 1
	done
}

unseal() {
	echo "OpenBao restarted and is sealed. Unseal key needed (one at a time, different keys)." >&2
	while [ "$(api GET sys/seal-status </dev/null | jq -r .sealed)" = true ]; do
		readkey "Unseal key"
		printf '{"key":"%s"}' "$key" | api PUT sys/unseal >/dev/null
		key=
	done
	echo "unsealed" >&2
}

backup="$conf.argos-bak"
modified=0
tok=
cleanup() {
	rc=$?
	set +e
	if [ -t 0 ]; then stty echo 2>/dev/null; fi
	if [ -n "$tok" ]; then
		BAO_TOKEN="$tok" bao token revoke -self >/dev/null 2>&1
	fi
	if [ "$modified" = 1 ]; then
		mv "$backup" "$conf"
		systemctl restart "$unit"
		echo "FAILED: original config restored and OpenBao restarted. Unseal it: bao operator unseal (twice)" >&2
	fi
	exit "$rc"
}
trap cleanup EXIT
trap 'exit 1' INT TERM HUP

# 1. Legacy endpoint on.
grep -q '^listener "tcp" {' "$conf" || { echo "listener \"tcp\" block not found in $conf" >&2; exit 1; }
cp -p "$conf" "$backup"
modified=1
sed -i 's/^listener "tcp" {$/&\n  disable_unauthed_generate_root_endpoints = false/' "$conf"
restart
unseal

# 2. Generate. Cancel any attempt left over, start one, feed keys until complete.
api DELETE sys/generate-root/attempt </dev/null >/dev/null
r=$(printf '{}' | api PUT sys/generate-root/attempt)
nonce=$(printf '%s' "$r" | jq -r .nonce)
otp=$(printf '%s' "$r" | jq -r .otp)
echo "Root token generation started. Unseal keys needed again." >&2
complete=false
while [ "$complete" != true ]; do
	readkey "Unseal key"
	r=$(printf '{"key":"%s","nonce":"%s"}' "$key" "$nonce" | api PUT sys/generate-root/update)
	key=
	complete=$(printf '%s' "$r" | jq -r .complete)
done
enc=$(printf '%s' "$r" | jq -r .encoded_token)
# The CLI decode calls the authenticated status endpoint first, so decode here:
# token = base64(encoded) XOR otp.
tok=$(printf '%s\n%s\n' "$enc" "$otp" | python3 -c '
import base64, sys
enc, otp = sys.stdin.read().split()
enc += "=" * (-len(enc) % 4)
print(bytes(a ^ b for a, b in zip(base64.b64decode(enc), otp.encode())).decode())')
enc= otp= r=
BAO_TOKEN="$tok" bao token lookup >/dev/null || { echo "generated token does not work" >&2; exit 1; }
echo "root token generated (not shown)" >&2

# 3. Configure (revokes the token on success).
if BAO_TOKEN="$tok" sh "$configure"; then
	tok=
else
	echo "configure.sh failed: the generated token is being revoked" >&2
	exit 1
fi

# 4. Legacy endpoint off.
mv "$backup" "$conf"
modified=0
restart
unseal
echo "done: legacy endpoint off, OpenBao unsealed" >&2
