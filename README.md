# Argos Bastion

Plataforma multiempresa de NOC, SOC e links rápidos. O **Bastion** é o módulo de acessos remotos e cofre de credenciais.

> Projeto em desenvolvimento (Fase 1). Toda a demonstração usa **dados de exemplo**, com empresas fictícias.

Documentação de projeto em [`docs/`](docs/): análise, arquitetura, modelo de dados, modelo de ameaças, infraestrutura, direção visual, plano do MVP e ADRs.

## Desenvolvimento

Requisitos: Go 1.27, Git.

```sh
# Ferramentas
go install github.com/zricethezav/gitleaks/v8@v8.30.1
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0

# Hook de pré-commit (varredura de segredos, gofmt, vet e testes)
git config core.hooksPath .githooks

# Verificações
go build ./...
go vet ./...
go test ./...
golangci-lint run ./...
govulncheck ./...

# Executar
go run ./cmd/argos-server   # escuta em 127.0.0.1:8080
```

Configuração por variáveis de ambiente:

| Variável | Padrão | Valores |
|---|---|---|
| `ARGOS_ENV` | `dev` | `dev`, `demo`, `prod` |
| `ARGOS_HTTP_ADDR` | `127.0.0.1:8080` | `host:porta` |
| `ARGOS_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |

## Banco de dados

PostgreSQL 18. `deploy/postgres/bootstrap.sql` cria os papéis `argos_owner` (migrações) e `argos_app` (servidor, sujeito à RLS) e o schema `argos`.

```sh
# Migrações (como argos_owner)
ARGOS_DB_OWNER_URL=postgres://argos_owner:...@host:5432/argos go run ./cmd/argos-migrate

# Testes de isolamento entre empresas (banco cujo nome termina em _test; é recriado)
ARGOS_TEST_OWNER_URL=postgres://argos_owner:...@host:5432/argos_test \
ARGOS_TEST_APP_URL=postgres://argos_app:...@host:5432/argos_test \
go test ./internal/platform/db/
```

Sem essas variáveis os testes de banco são pulados localmente e falham no CI.

## Estrutura

| Pasta | Conteúdo |
|---|---|
| `cmd/argos-server` | Binário do servidor |
| `internal/platform` | HTTP, middleware, logs e contrato de erro |
| `internal/config` | Configuração validada |
| `internal/{identity,tenancy,bastion,noc,soc,links,admin,audit,connectors}` | Módulos do monólito |
