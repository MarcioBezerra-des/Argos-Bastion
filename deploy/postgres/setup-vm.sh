#!/bin/sh
# Creates the Argos roles and databases on a local PostgreSQL. Run with sudo on the VM.
# Passwords are generated once and kept in /etc/argos (root only). They are never printed
# and reach psql through the environment, not the command line.
set -eu

dir=/etc/argos
install -d -m 700 -o root -g root "$dir"

genpw() {
	[ -s "$1" ] || { umask 077; openssl rand -base64 36 | tr -d '/+=\n' > "$1"; }
}
genpw "$dir/db-owner.pw"
genpw "$dir/db-app.pw"

ARGOS_OWNER_PW=$(cat "$dir/db-owner.pw")
ARGOS_APP_PW=$(cat "$dir/db-app.pw")
export ARGOS_OWNER_PW ARGOS_APP_PW
here=$(cd "$(dirname "$0")" && pwd)

for db in argos argos_test; do
	runuser -u postgres -- psql -q -X -v ON_ERROR_STOP=1 -v db="$db" -f "$here/bootstrap.sql"
	echo "bootstrap ok: $db"
done
