# OpenBao for Argos: single node, local only, TLS with a private CA.
# Installed to /etc/openbao/openbao.hcl by deploy/openbao/setup-vm.sh.

ui            = false
disable_mlock = true
cluster_name  = "argos"
log_level     = "info"
api_addr      = "https://127.0.0.1:8200"

storage "pebbledb" {
  path = "/opt/openbao/data"
}

listener "tcp" {
  address         = "127.0.0.1:8200"
  tls_cert_file   = "/opt/openbao/tls/tls.crt"
  tls_key_file    = "/opt/openbao/tls/tls.key"
  tls_min_version = "tls12"
}

# Audit log of every request (values are HMAC-hashed). Declared here because OpenBao
# refuses to enable audit devices through the API. Applied on start and on SIGHUP.
audit "file" "file" {
  description = "Argos audit log"
  options {
    file_path = "/var/log/openbao/audit.log"
    mode      = "0600"
  }
}
