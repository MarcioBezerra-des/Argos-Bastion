# 05. Infraestrutura

Fase 0 · 2026-12-19 · Escala do primeiro ano: até 10 empresas, 1.000 equipamentos e 10 técnicos

## Resultado

Começar com duas VMs de produção na rede da consultoria:
- **Argos**, com API, guacd, OpenBao e proxy;
- **Banco**, com PostgreSQL.

Um ambiente de teste separado espelha as duas VMs, sem dados reais. Zabbix, Wazuh e Kali ficam em VMs próprias.

O backup segue a regra 3-2-1, com PITR e restauração testada todo mês.

Os números de CPU, memória e disco são estimativas para a escala declarada. Ainda não foram medidos.

## 0. Ambiente de demonstração (primeiro passo, decidido em 2026-12-19)

O titular vai montar o Argos no próprio PC, mostrar à consultoria e então fazer a proposta. Por isso, até a proposta ser aceita, existe só este ambiente.

| Item | Valor |
|---|---|
| Host | PC pessoal do titular, VMware |
| VM | `argos-demo`: 6 vCPU, 8 GB de RAM, 150 GB de disco, Ubuntu Server 26.04 LTS mínimo |
| Conteúdo | API Go, web, PostgreSQL, OpenBao, guacd e um coletor local, tudo na mesma VM |
| Dados | Só fictícios, com o aviso "Dados de exemplo", e pelo menos duas empresas fictícias para mostrar o isolamento |
| Fora da VM | Zabbix, Wazuh e Kali não entram na demonstração. Os conectores usam um modo de dados fictícios, que segue o mesmo contrato do conector real, com aviso "Dados de exemplo". Integração real só depois da proposta aceita |
| Rede | Só a rede de casa. Nenhuma porta aberta para a internet. Nenhum equipamento ou credencial real de cliente |
| Backup | Mesmo assim ativo: PITR e teste de restauração, porque fazem parte do critério da Fase 1 |

Orçamento de memória aproximado, a confirmar na Fase 1:

| Serviço | Memória |
|---|---|
| PostgreSQL | 2 GB |
| OpenBao | 0,5 GB |
| guacd | 0,5 a 1 GB, por sessão ativa |
| API e coletor | 0,5 GB |
| Sistema | 1 GB |

Sobram 3 GB para build e picos. Para compilar o front, pode ser melhor fazer o build no PC e copiar o `dist/` para a VM.

### 0.1 Estado montado (2026-12-20)

| Item | Situação |
|---|---|
| Sistema | Ubuntu Server 26.04.1 LTS, hostname `argos-bastion`, IP na rede de casa (fora do repositório) |
| SSH | Só chave ed25519. Login por senha desligado em `/etc/ssh/sshd_config.d/00-argos.conf` |
| sudo | `sudo-rs`. Sudo sem senha temporário em `/etc/sudoers.d/argos-setup`, a remover ao fim da montagem |
| PostgreSQL | 18.7 do Ubuntu, escuta só em `localhost`, autenticação `scram-sha-256` |
| Bancos | `argos` (demonstração) e `argos_test` (testes de integração, recriado a cada execução) |
| Papéis | `argos_owner` (dono do schema, migrações) e `argos_app` (servidor, sem `BYPASSRLS`) |
| Senhas | Geradas na VM em `/etc/argos/db-*.pw`, root e modo 600. Nunca saem em log nem vão ao repositório |

Montagem do banco (idempotente):

```sh
ssh argos-vm 'mkdir -m 755 -p /tmp/argos-pg'
scp deploy/postgres/bootstrap.sql deploy/postgres/setup-vm.sh argos-vm:/tmp/argos-pg/
ssh argos-vm 'chmod 644 /tmp/argos-pg/* && sudo sh /tmp/argos-pg/setup-vm.sh && rm -rf /tmp/argos-pg'
```

### 0.2 OpenBao (tarefa 1.5)

| Item | Situação |
|---|---|
| Versão | 2.7.4, pacote `.deb` oficial com checksum e assinatura GPG conferidos |
| Rede | Só `127.0.0.1:8200`, TLS com CA própria da VM (`/usr/local/share/argos/openbao-ca.pem`; chave da CA em `/etc/argos/openbao-ca/`, só root) |
| Armazenamento | `pebbledb` em `/opt/openbao/data`, um nó |
| Desbloqueio | **Manual**, Shamir com 3 chaves e mínimo 2. As chaves ficam só com o titular, nunca na VM nem no repositório |
| Namespaces | `platform` e `tenants/<uuid-da-empresa>`, cada um com kv-v2 em `kv` |
| Acesso do servidor | AppRole `argos-server`, política `deploy/openbao/argos-server.hcl`, token de 1 h renovável, válido só a partir de `127.0.0.1`. Credenciais em `/etc/argos/openbao-role-id` e `openbao-secret-id`, só root |
| Auditoria | `/var/log/openbao/audit.log`, declarada no `openbao.hcl` (o OpenBao recusa auditoria criada pela API) e aplicada com SIGHUP, sem trancar o cofre |
| Token root | Revogado ao fim da configuração. Para administrar de novo, ver o procedimento abaixo |

Primeira inicialização, feita pelo titular no terminal da VM, para as chaves não passarem por mais ninguém:

```sh
export BAO_ADDR=https://127.0.0.1:8200 BAO_CACERT=/usr/local/share/argos/openbao-ca.pem
bao operator init -key-shares=3 -key-threshold=2   # guardar as 3 chaves e o token root fora da VM
bao operator unseal                                 # repetir 2 vezes, uma chave por vez
sudo sh /opt/argos/deploy/openbao/configure.sh     # pede o token root e o revoga no fim
```

Depois de cada reinício da VM: `bao operator unseal` duas vezes.

Novo token root, por exemplo para trocar o secret ID do servidor (vence a cada 90 dias): `sudo sh /opt/argos/deploy/openbao/regenerate-root.sh`. O script pede as chaves de desbloqueio três vezes, 2 chaves diferentes por vez, e no fim o cofre fica desbloqueado. Ele faz o seguinte:

1. Liga a rota antiga sem login (`disable_unauthed_generate_root_endpoints = false`) e reinicia o OpenBao, que se tranca. Pede as chaves para desbloquear.
2. Gera o token root pela rota antiga, pedindo as chaves de novo, e o decodifica localmente. O `bao operator generate-root -decode` não serve, porque consulta antes uma rota que exige login.
3. Roda o `configure.sh` com esse token, e o `configure.sh` revoga o token no fim.
4. Desliga a rota antiga, reinicia e pede as chaves para desbloquear.

O script existe porque, desde a versão 2.6, o `bao operator generate-root` exige um token válido, e a rota antiga vem desligada desde a 2.5.3. Ela só muda com reinício, porque SIGHUP não aplica essa opção. Chaves e token não aparecem na tela, na linha de comando nem em arquivo. Se algo falhar, o script revoga o token, restaura a configuração e reinicia o OpenBao, que então precisa ser desbloqueado à mão. Ele foi testado de ponta a ponta, no caminho de sucesso e no de falha, num OpenBao descartável em 2026-12-20.

Desenvolvimento a partir do PC: túnel SSH para o PostgreSQL da VM, sem abrir a porta 5432 na rede.

```sh
ssh -f -N -L 15432:127.0.0.1:5432 argos-vm
# ARGOS_TEST_OWNER_URL / ARGOS_TEST_APP_URL apontam para 127.0.0.1:15432/argos_test
# ARGOS_DB_OWNER_URL aponta para 127.0.0.1:15432/argos (go run ./cmd/argos-migrate)
```

As seções abaixo descrevem a **produção futura** na rede da consultoria, que vale depois que a proposta for aceita.

## 1. Máquinas virtuais (VMware, Ubuntu Server 26.04 LTS mínimo, `open-vm-tools`)

| VM | vCPU | RAM | Disco | Função |
|---|---|---|---|---|
| `argos-app` | 4 | 8 GB | 80 GB SSD + volume de gravações | API Go, web, hub de coletores, gateway de apps, guacd, OpenBao |
| `argos-db` | 4 | 16 GB | 200 GB SSD + volume de WAL | PostgreSQL 18 ou 19 |
| `argos-test` | 4 | 8 GB | 100 GB | Teste com tudo numa VM só e dados fictícios |
| Zabbix central | Conforme a documentação do Zabbix 8.0 | | | Para clientes sem Zabbix próprio |
| Wazuh central | Conforme a documentação do Wazuh 4.14 | | | Para clientes sem Wazuh próprio |
| Kali | 2 | 4 GB | 60 GB | Isolada, acessada só pelo Bastion |
| Coletor (em cada cliente) | 1 a 2 | 1 a 2 GB | 20 GB | Ubuntu mínimo ou Windows Server. Binário Go único |

Sinais de que é hora de crescer:
- mais de 30 empresas;
- mais de 5.000 equipamentos;
- `security_events` acima de 100 GB.

Nesses casos, separar o OpenBao numa VM própria e avaliar armazenamento dedicado para eventos.

## 2. Rede e portas

| Origem | Destino | Porta | Protocolo | Observação |
|---|---|---|---|---|
| Rede da consultoria | `argos-app` | 443 | HTTPS | Web. Só as redes da consultoria, no firewall e no servidor |
| Internet (apps) | `argos-app` | 8443 | HTTPS com TLS mútuo | Gateway de apps. Só dispositivos aprovados. Publicado por NAT no firewall da consultoria |
| Coletores (internet) | `argos-app` | 7443 | gRPC sobre TLS mútuo | Hub de coletores. Publicado por NAT |
| `argos-app` | `argos-db` | 5432 | PostgreSQL com TLS | Só a partir da VM do Argos |
| `argos-app` | OpenBao (local) | 8200 | HTTPS | Só loopback enquanto estiver na mesma VM |
| `argos-app` | Zabbix e Wazuh centrais | 443, 55000, 9200 | HTTPS | Usuários de API somente leitura |
| Administração | todas as VMs | 22 | SSH | Só a partir da rede de administração, com chave e MFA |
| `argos-db` | destino de backup | conforme o destino | TLS | Envio do WAL e dos backups base |

A alternativa ao gateway com TLS mútuo é o WireGuard. O gateway foi escolhido porque usa só a biblioteca padrão do Go, controla o acesso por aplicação e revoga cada dispositivo sem mexer em rede. A decisão fica registrada em ADR na Fase 5.

## 3. Certificados

- CA interna do Argos, com raiz offline, emite os certificados dos coletores e dos dispositivos.
- O certificado web vem da CA interna da consultoria ou de ACME por DNS.
- Validade curta (90 dias) com renovação automática.

## 4. Ambientes

| Item | Teste | Produção |
|---|---|---|
| Dados | Fictícios, marcados como "Dados de exemplo" | Reais |
| Credenciais | Próprias | Próprias, nunca reaproveitadas |
| Acesso da IA | Permitido | Proibido |
| Mudanças | Livres | Só por migração versionada e deploy com backup antes |

## 5. Backup e recuperação

| Item | Como |
|---|---|
| Banco | Backup base diário e arquivamento contínuo do WAL (PITR), com ferramenta como pgBackRest, a confirmar na documentação |
| OpenBao | Snapshot diário do armazenamento. Chaves de unseal guardadas fora do servidor |
| Arquivos | Configurações, gravações de sessão e certificados |
| Cifra | Todos os backups cifrados. A chave fica fora do servidor, com duas pessoas que conhecem o local |
| Locais | 3 cópias, 2 mídias e 1 fora da consultoria, sendo uma imutável ou desconectada |
| Antes de cada atualização | Backup e snapshot VMware. O snapshot não substitui o backup |
| Teste | Restauração completa todo mês no ambiente de teste, com tempo e resultado registrados |

### Passo a passo de recuperação (resumo; a versão completa sai na Fase 1)

1. Declarar o incidente e congelar mudanças.
2. Criar VMs novas a partir do modelo documentado.
3. Restaurar o OpenBao a partir do snapshot e fazer o unseal com as chaves guardadas fora.
4. Restaurar o PostgreSQL até o ponto desejado (PITR).
5. Restaurar configurações e certificados.
6. Validar o isolamento entre empresas e a auditoria.
7. Reconectar os coletores. Se o servidor foi comprometido, reemitir todos os certificados.
8. Registrar o tempo total e as lições aprendidas.

## 6. Pendências

- Destino do backup fora da consultoria (provedor e custo).
- Certificado de assinatura de código para o Windows: OV ou Artifact Signing, com custo a cotar.
- Confirmar os requisitos de hardware do Zabbix 8.0 e do Wazuh 4.14 para a escala.
