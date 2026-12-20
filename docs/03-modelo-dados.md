# 03. Modelo de dados inicial

Fase 0 · 2026-12-19 · PostgreSQL 18 ou 19

## Resultado

O modelo tem dois grupos de tabelas:
- **plataforma**, sem `tenant_id`, acessadas só pelo administrador da plataforma;
- **empresa**, com `tenant_id`, RLS forçada e exclusão lógica.

Segredos nunca ficam no banco: o banco guarda só a referência ao caminho no OpenBao. Os nomes de tabelas e colunas são em inglês.

## 1. Convenções

| Item | Regra |
|---|---|
| Chave | `id uuid` (v7, ordenável) |
| Empresa | `tenant_id uuid NOT NULL REFERENCES tenants(id)` |
| Tempo | `created_at`, `updated_at timestamptz` |
| Exclusão lógica | `deleted_at timestamptz`, `deleted_by uuid`. A lixeira é a consulta `deleted_at IS NOT NULL` |
| Remoção definitiva | Job diário remove o que está na lixeira há mais de 30 dias, com registro na auditoria |
| Concorrência | `version int` para controle otimista nas tabelas editáveis |
| RLS | `ENABLE` e `FORCE`. Política `tenant_id = current_tenant()` em `USING` e `WITH CHECK`. A função lê `app.tenant_id` e devolve nulo quando ele não está definido, o que não casa com nenhuma linha |
| Referência entre tabelas de empresa | A tabela pai tem `UNIQUE (tenant_id, id)`. A filha referencia `(tenant_id, pai_id)`, para nunca apontar para um registro de outra empresa |
| Privilégios do `argos_app` | Só `GRANT` explícito em cada migração. Tabelas de empresa não recebem `DELETE`: a remoção definitiva é um job separado |
| Guarda automática | Um teste de integração lista toda tabela com `tenant_id` e falha se faltar RLS, `FORCE`, política, ou se o `argos_app` tiver `DELETE`. Exceções de plataforma ficam numa lista no teste, com motivo na migração |
| Proibição | `UPDATE` e `DELETE` sem `WHERE` bloqueados por revisão e por lint de SQL |

## 2. Plataforma (sem `tenant_id`)

| Tabela | Colunas principais |
|---|---|
| `tenants` | id, name, slug, status, settings jsonb, `session_recording` bool |
| `users` | id, display_name, email, kind (`staff`, `client`, `breakglass`), status, `last_login_at` |
| `user_identities` | id, user_id, provider (`ad`, `entra`, `local`), issuer, subject (`oid` ou `objectGUID`), `tenant_directory_id` |
| `mfa_credentials` | id, user_id, type (`webauthn`, `totp`), `public_key` ou `secret_ref` (no OpenBao), label, `last_used_at` |
| `roles` | id, code (`platform_admin`, `manager`, `soc_analyst`, `noc_analyst`, `technician`, `client_user`, `auditor`) |
| `tenant_assignments` | user_id, tenant_id, role_id, `granted_by`, `granted_at` |
| `sessions` | id (hash do token), user_id, `client_kind` (`web`, `app`), device_id, ip, `mfa_at`, `expires_at`, `revoked_at` |
| `devices` | id, user_id, platform, `cert_fingerprint`, status (`pending`, `approved`, `revoked`), `approved_by` |
| `collectors` | id, tenant_id, name, `cert_fingerprint`, version, `last_seen_at`, status |
| `directories` | id, tenant_id, type (`ad`, `entra`), domain ou `tid`, collector_id, `group_role_map` jsonb |
| `login_attempts` | chave (conta, IP, dispositivo, global), janela, contador. Usa `UPDATE ... RETURNING` atômico ou Redis no futuro |

As tabelas `collectors` e `directories` têm `tenant_id`, mas são lidas pelo fluxo de login antes de existir uma sessão. Por isso o acesso a elas passa por funções `SECURITY DEFINER` restritas.

## 3. Empresa (com `tenant_id` e RLS)

| Tabela | Colunas principais |
|---|---|
| `sites` | id, tenant_id, name, address, lat, lon |
| `networks` | id, tenant_id, site_id, cidr, purpose. São as redes autorizadas para varredura e conectores |
| `assets` | id, tenant_id, site_id, hostname, kind (`firewall`, `switch`, `server`, `workstation`, `printer`), vendor, model, `serial`, `mgmt_address`, `criticality`, `external_refs` jsonb (Zabbix, Wazuh, NetBox, Snipe-IT) |
| `asset_interfaces` | id, tenant_id, asset_id, name, mac, ip, vlan, `poe` |
| `connectors` | id, tenant_id, kind, name, config jsonb (sem segredo), `secret_ref`, collector_id, `mode` (`local`, `central`), `enabled`, `last_test_at`, `last_error` |
| `access_targets` | id, tenant_id, asset_id, protocol (`ssh`, `rdp`, `vnc`, `https`), port, `credential_ref`, `requires_reauth` |
| `access_sessions` | id, tenant_id, target_id, user_id, reason, started_at, ended_at, `recording_ref`, `bytes` |
| `links` | id, tenant_id (nulo para links globais), group, title, url (http ou https), icon, `sort` |
| `alerts` | id, tenant_id, source (`zabbix`, `wazuh`, `fortigate`), `external_id`, asset_id, severity, title, `opened_at`, `closed_at`, `last_seen_at`, payload jsonb |
| `alert_actions` | id, tenant_id, alert_id, user_id, action (`ack`, `silence`, `assign`, `note`, `close`), note, until |
| `security_events` | id, tenant_id, source, `occurred_at`, src_ip, dst_ip, rule, mitre, payload jsonb. Particionada por mês |
| `incidents` | id, tenant_id, title, status, severity, owner_id, `opened_at`, `closed_at` |
| `incident_alerts` | incident_id, alert_id, tenant_id |
| `sla_targets` | id, tenant_id, kind (`link`, `site`, `service`), ref_id, `goal_pct` |
| `sla_samples` | tenant_id, target_id, ts, up. Particionada por mês |
| `sla_daily` | tenant_id, target_id, day, `uptime_pct` |
| `ad_snapshots` | id, tenant_id, collected_at, kind (`locked`, `expiring`, `stale`, `privileged`, `dc_health`), data jsonb |
| `notification_channels` | id, tenant_id, type (`teams`, `email`), `secret_ref`, enabled |
| `notification_rules` | id, tenant_id, channel_id, filter jsonb, enabled |
| `scan_jobs` | id, tenant_id, network_id, kind (`nmap`, `capture`), requested_by, approved_by, status, `result_ref` |
| `tv_layouts` | id, tenant_id (nulo para todas as empresas atribuídas), screens jsonb |

## 4. Auditoria

| Tabela | Regras |
|---|---|
| `audit_log` | id, tenant_id (pode ser nulo para ações da plataforma), actor_id, action, `target_type`, `target_id`, `before`, `after` jsonb (sem segredo), ip, `trace_id`, ts. O papel da aplicação só tem `INSERT` e `SELECT`. Uma cadeia de hash entre linhas detecta alteração. Há cópia diária fora do servidor |

Ações que sempre geram registro na auditoria:
- login e falha de login;
- uso de MFA;
- revelação de segredo;
- abertura e encerramento de sessão do Bastion;
- mudança de permissão;
- exclusão e restauração;
- uso da conta de emergência;
- teste de conector;
- exportação.

## 5. Segredos (OpenBao, fora do banco)

| Caminho | Conteúdo |
|---|---|
| `tenants/<tenant>/kv/connectors/<id>` | Tokens de API, usuário e senha de integração |
| `tenants/<tenant>/kv/targets/<id>` | Credenciais do Bastion |
| `tenants/<tenant>/transit/recordings` | Chave de cifra das gravações de sessão (Fase 3) |
| `platform/kv/mfa/<user>` | Segredos TOTP |

Nesses caminhos, `tenants/<tenant>` é o namespace da empresa (UUID) e `<id>` é o registro dono do segredo. O banco guarda só a referência relativa, como `connectors/<id>`, na coluna `*_ref`. O namespace vem sempre da empresa da requisição (`tenancy.Scope`), nunca do valor gravado, então uma referência copiada para outra empresa não alcança o segredo original.

## 6. Retenção (proposta, a confirmar por empresa)

| Dado | Retenção |
|---|---|
| `security_events` | 90 dias |
| `sla_samples` | 13 meses |
| `sla_daily` | 5 anos |
| `audit_log` | 5 anos |
| Gravação de sessão | 90 dias |
| Lixeira | 30 dias |

A finalidade e o acesso aos dados pessoais de cada cliente ficam registrados para a LGPD.
