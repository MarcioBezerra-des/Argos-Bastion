# PostgreSQL

## O que é

O PostgreSQL é o banco de dados do Argos. Ele guarda empresas, usuários, permissões, equipamentos, alertas e o registro de auditoria. Senhas e chaves **não** ficam no banco: ficam no OpenBao (veja [openbao.md](openbao.md)). O banco guarda só uma referência ao segredo.

É código aberto, um dos bancos mais usados no mundo. A versão usada é a 18, do pacote oficial do Ubuntu.

## Como separa as empresas

Todas as tabelas com dados de cliente têm a coluna `tenant_id`, que indica a empresa dona da linha. O isolamento entre empresas é feito em três camadas:

1. **No servidor.** O endereço da API traz a empresa (`/api/tenants/<empresa>/...`). Em cada pedido, o servidor confere no banco se o usuário tem acesso a essa empresa. Se não tiver, a resposta é "não encontrado", para não revelar que a empresa existe.
2. **No banco (RLS).** A segurança por linha (Row-Level Security) faz o próprio banco mostrar só as linhas da empresa escolhida na transação. Mesmo que o código do servidor tenha um erro, o banco não entrega dados de outra empresa.
3. **Nos testes.** Um teste automático falha se alguma tabela de cliente for criada sem RLS ou com permissões erradas.

## Usuários do banco

| Usuário | Para que | O que pode |
|---|---|---|
| `argos_owner` | Aplicar migrações (mudanças na estrutura) | Dono do esquema `argos` |
| `argos_app` | Usado pelo servidor Argos no dia a dia | Ler e gravar só o permitido. Não pode desligar o RLS, apagar linhas nem mudar a estrutura |

As senhas são geradas na VM, ficam em `/etc/argos/db-*.pw`, só para o root, e nunca aparecem em log nem no repositório.

## Bancos

| Banco | Uso |
|---|---|
| `argos` | Demonstração na VM |
| `argos_test` | Testes automáticos |

O banco só aceita conexões da própria VM (`127.0.0.1`). Do PC de desenvolvimento, o acesso é por túnel SSH (`docs/05-infraestrutura.md`).

## Arquivos

| Onde | O que é |
|---|---|
| `deploy/postgres/bootstrap.sql` | Cria usuários, bancos e permissões |
| `deploy/postgres/setup-vm.sh` | Gera as senhas e roda o bootstrap na VM |
| `internal/platform/db/migrations/` | Estrutura das tabelas, em ordem |
| `cmd/argos-migrate` | Programa que aplica as migrações |

Documentação oficial: https://www.postgresql.org/docs/18/
