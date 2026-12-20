# ADR 0001: OpenBao como cofre de credenciais

- Status: aceita
- Data: 2026-12-19
- Decisores: titular do Argos, Sênior

## Contexto

O Argos guarda credenciais de equipamentos e chaves de API de várias empresas clientes. O PROMPT pede OpenBao ou HashiCorp Vault e proíbe criptografia própria.

- O HashiCorp Vault usa a licença BSL 1.1, hoje sob a IBM. A licença restringe a oferta a terceiros em concorrência com as versões pagas, e namespaces só existem no Enterprise.
- O OpenBao 2.7 usa MPL-2.0, é projeto da OpenSSF (Linux Foundation) e tem namespaces, KV, PKI e Transit gratuitos.

## Decisão

Usar o **OpenBao**, com um namespace por empresa e um namespace `platform` para segredos de MFA. A API recebe tokens de vida curta, com política mínima por namespace.

## Consequências

- Não há custo de licença nem risco de licença ao atender clientes.
- A comunidade e a documentação são menores que as do Vault. A compatibilidade com a API do Vault ajuda.
- É preciso operar o unseal, o backup por snapshot e as atualizações.
- Fontes (consultadas em 2026-12-19): openbao.org/community/release-notes/2-7-0, github.com/hashicorp/vault/blob/main/LICENSE.
