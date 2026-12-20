#!/bin/sh
# Configures the installed OpenBao package for Argos. Run with sudo on the VM; safe to re-run.
# Creates a private CA (kept on the VM) and a server certificate for 127.0.0.1/localhost.
# Does NOT initialize or unseal: the owner does that by hand (see docs/05-infraestrutura.md).
set -eu

here=$(cd "$(dirname "$0")" && pwd)
tls=/opt/openbao/tls
ca_dir=/etc/argos/openbao-ca
install -d -m 700 -o root -g root /etc/argos "$ca_dir"

if [ ! -s "$ca_dir/ca.key" ]; then
	umask 077
	openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 3650 \
		-subj "/CN=Argos OpenBao CA" -keyout "$ca_dir/ca.key" -out "$ca_dir/ca.pem" 2>/dev/null
	rm -f "$tls/tls.crt" "$tls/tls.key"
fi
install -m 644 "$ca_dir/ca.pem" /etc/argos/openbao-ca.pem

if [ ! -s "$tls/tls.key" ] || ! openssl x509 -in "$tls/tls.crt" -noout -checkend 2592000 >/dev/null; then
	umask 077
	tmp=$(mktemp -d)
	openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=127.0.0.1" \
		-keyout "$tmp/tls.key" -out "$tmp/tls.csr" 2>/dev/null
	printf 'subjectAltName=IP:127.0.0.1,DNS:localhost\nextendedKeyUsage=serverAuth\n' > "$tmp/ext"
	openssl x509 -req -in "$tmp/tls.csr" -CA "$ca_dir/ca.pem" -CAkey "$ca_dir/ca.key" -CAcreateserial \
		-days 825 -extfile "$tmp/ext" -out "$tmp/tls.crt" 2>/dev/null
	install -m 600 -o openbao -g openbao "$tmp/tls.key" "$tmp/tls.crt" "$tls/"
	rm -rf "$tmp"
	echo "server certificate issued"
fi

install -m 640 -o root -g openbao "$here/openbao.hcl" /etc/openbao/openbao.hcl
systemctl enable --now openbao >/dev/null 2>&1
systemctl restart openbao
echo "openbao running; status:"
BAO_ADDR=https://127.0.0.1:8200 BAO_CACERT=/etc/argos/openbao-ca.pem bao status || true
