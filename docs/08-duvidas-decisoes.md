# 08. Dúvidas e decisões

Fase 0 · 2026-12-19 · **Aprovada pelo titular em 2026-12-20**

VM de demonstração criada pelo titular em 2026-12-20: Ubuntu Server 26.04.1 LTS, 6 vCPU, 8 GB, 150 GB, na rede doméstica. O endereço fica fora do repositório.

## Decididas pelo titular (2026-12-19)

| # | Pergunta | Recomendação | Resposta |
|---|---|---|---|
| 1 | Onde fica o servidor central e o que significa "web somente local"? | Rede da consultoria | **Rede da consultoria.** Técnicos fora da rede usam app ou VPN. Clientes só têm o coletor (`adr/0002`) |
| 2 | Cada cliente tem Zabbix e Wazuh ou haverá instância central? | Misto | **Misto.** O conector suporta os dois modos (`adr/0003`) |
| 3 | Há autorização para reaproveitar o protótipo e quem é o titular? | Só ideias, titular definido | **O titular é o autor do protótipo.** Pode usar como referência e copiar código, sem dados do cliente original |
| 4 | Escala do primeiro ano? | Até 10 empresas, 1.000 equipamentos e 10 técnicos | **Até 10 empresas, 1.000 equipamentos e 10 técnicos** |
| 5 | Quais apps primeiro? | Windows, depois Android | **Windows, depois Android.** iPhone fora (`adr/0004`) |
| 6 | Qual cofre? | OpenBao | **OpenBao** (`adr/0001`) |
| 7 | O escopo extra do protótipo entra no MVP? | | **Sim:** Modo TV, SLA com PDF, contas do AD e DCs, Snipe-IT, NetBox, UniFi e Oxidized |
| 8 | VirusTotal? | Adiar com o conector pronto | **Adiar**, com o conector pronto |

## Decididas pelo Sênior (opção mais segura, revisáveis)

| Tema | Decisão | Motivo |
|---|---|---|
| Versão do Wazuh | Suportar a 4.14.x primeiro e a 5.0 depois | A 5.0 tem uma semana e não tem atualização direta |
| PostgreSQL | 18 ou 19 | Suporte até 2030 ou 2031 |
| Mapa | Hospedado no próprio servidor (PMTiles) | Evita chave e limite da CARTO e fica compatível com a CSP (`adr/0005`) |
| Animação | Só `motion` | Regra da Tarefa 01 |
| Apps remotos | Gateway com TLS mútuo, sem WireGuard | Controle por aplicação e revogação por dispositivo. Confirmar em ADR na Fase 5 |

## Ainda em aberto

| # | Ponto | Recomendação |
|---|---|---|
| 1 | O protótipo foi feito como empregado ou prestador do cliente original? | Confirmar com um advogado se o cliente original tem direitos sobre o código antes de copiá-lo |
| 2 | Destino do backup fora da consultoria | Armazenamento de objetos com bloqueio de objeto (imutável), num provedor brasileiro ou com região no Brasil |
| 3 | Certificado de assinatura para o Windows | Cotar OV e Artifact Signing antes da Fase 5 |
| 4 | Retenção de dados por empresa (LGPD) | Usar a proposta de `03-modelo-dados.md` e validar com cada cliente no contrato |
| 5 | Política de privacidade e termos | Revisão jurídica antes da Fase 5 |
| 6 | Modelo de negócio com a consultoria: licença de uso, venda ou sociedade | Definir antes da proposta. O código fica num repositório privado do titular até haver contrato |

## Adendo (2026-12-19)

O primeiro ambiente é uma **demonstração no PC do titular**: uma VM com 6 vCPU, 8 GB e 150 GB (ver `05-infraestrutura.md`, seção 0). Depois o titular apresenta à consultoria e faz a proposta. A produção na rede da consultoria (`adr/0002`) só acontece se a proposta for aceita.

Na demonstração há **somente dados fictícios**. Não há Zabbix, Wazuh, AD, Entra ou equipamentos reais. Cada conector tem um modo fictício com o mesmo contrato do conector real, e a tela mostra "Dados de exemplo". Os critérios de pronto das fases que dependem de integração real (Zabbix, Wazuh, AD, Entra, Bastion em equipamento) são cumpridos com simuladores. A validação real fica para depois da proposta.

## Adendo (2026-12-20): escolha de empresa após o login

Pedido do titular: logo após o login aparece a lista de empresas em ordem alfabética, com o **Geral** no topo, reunindo todas.

| Ponto | Decisão do Sênior | Motivo |
|---|---|---|
| Formato | Grade de cards, que vira lista em tela estreita. Sem carrossel | O carrossel esconde empresas. Com até 10 empresas, a grade mostra todas de uma vez |
| Ordem | Geral fixo no topo. Empresas em ordem alfabética `pt-BR`, sem reordenar pelo estado | Posição estável ajuda a achar a empresa. O estado aparece no card com ícone e texto |
| Quem vê | Só as empresas atribuídas ao usuário. Com uma única empresa, a tela é pulada | Evita mostrar empresa não atribuída e passo inútil |
| Geral e segurança | Uma consulta por empresa com RLS, juntada na aplicação. Ações trocam antes para a empresa do item | Mantém a RLS por empresa e uma empresa ativa em cada ação |

Detalhe em `06-direcao-visual.md`, seção 3.0, e em `02-arquitetura.md`, seção 5.

## Riscos aceitos na tarefa 1.3 (2026-12-20, revisão de segurança)

| # | Risco | Decisão |
|---|---|---|
| 1 | O `argos_app` lê todas as linhas das tabelas de plataforma (`tenants`, `users`, `user_identities`, `tenant_assignments`). Uma falha numa rota pode expor o diretório de usuários | Hoje só `SELECT`, sem escrita. Nas tarefas 1.6 a 1.8, avaliar papel separado ou funções `SECURITY DEFINER` estreitas para login e administração, e RLS por vínculo em `users` |
| 2 | Na VM de demonstração, `argos` e `argos_test` usam os mesmos papéis e senhas | Aceito só na demonstração, com dados fictícios. Na produção, o banco de teste fica em outro servidor e com outros papéis |
| 3 | O teste de integração recria o schema do `argos_test`. Dois pacotes com testes de banco rodando em paralelo colidiriam | Resolvido na 1.4: o pacote `dbtest` serializa os pacotes com uma trava consultiva no banco |
| 4 | Cada migração roda numa transação. `CREATE INDEX CONCURRENTLY` e `COMMIT` dentro do arquivo não funcionam | Regra: essas operações ficam fora do migrador, em passo manual documentado |
| 5 | `FORCE` também vale para o `argos_owner`. Migração de dados em tabela de empresa sem `app.tenant_id` afeta zero linhas sem erro | Documentado no topo da `0001_init.sql`. Migração de dados define a empresa por iteração |

## Laboratório doméstico como Empresa A (aprovado pelo titular em 2026-12-20)

A demonstração passa a ter uma empresa com dados reais do laboratório do titular, além das empresas fictícias.

| # | Regra |
|---|---|
| 1 | O laboratório do titular é ambiente de teste, não produção. Equipamento de cliente continua proibido |
| 2 | A Empresa A aparece como "Laboratório, dados reais". A Empresa B continua fictícia, com "Dados de exemplo", para mostrar o isolamento |
| 3 | Credencial de equipamento só entra no Argos depois do cofre (tarefa 1.5) |
| 4 | Acesso só leitura: FortiGate com usuário de API de perfil leitura e host confiável igual ao IP da VM do Argos; MikroTik por SNMPv3 só leitura; FortiAPs lidos pelo FortiGate; switch UniFi Flex Mini lido pelo controlador UniFi |
| 5 | Nenhum dado do laboratório (IP, número de série, configuração, credencial) entra no repositório público |
| 6 | O Argos nunca executa ações no FortiGate do laboratório, que pode ser a saída de internet da casa |

Equipamentos: FortiGate 60E, 2 FortiAP 221C, MikroTik, UniFi Switch Flex Mini.

VMs do laboratório (fora do Argos, montadas pelo titular):

| VM | vCPU | RAM | Disco |
|---|---|---|---|
| Zabbix 8.0 | 2 | 2 GB | 20 GB |
| DC Windows Server Core | 2 | 2 a 3 GB | 40 GB |
| Wazuh 4.14, tudo em uma VM | 2 | 4 GB, indexador com 1 GB de heap | 50 GB |
| UniFi OS Server | 2 | 2 a 4 GB | 50 GB, SSD |

## Riscos aceitos na tarefa 1.5 (2026-12-20, revisão de segurança do cofre)

| # | Risco | Decisão |
|---|---|---|
| 1 | O servidor Argos usa uma única identidade no OpenBao para todas as empresas. O isolamento entre empresas no cofre depende do cliente Go, que tira o namespace do `tenancy.Scope` | Aceito, igual ao banco. Um comprometimento do processo do Argos alcança todos os segredos. Mitigação: política sem acesso a `sys/`, auditoria em arquivo, segredo do AppRole com validade de 90 dias e válido só de `127.0.0.1` |
| 2 | O sudo sem senha do `admti` anula, na prática, o "só root" de `/etc/argos` | Temporário. Remover `/etc/sudoers.d/argos-setup` ao fim da montagem |
| 3 | O servidor Argos ainda não roda como serviço. Ele vai precisar ler a CA e as credenciais do AppRole | Na publicação do serviço: usuário próprio `argos` e `LoadCredential` do systemd, sem dar acesso a `/etc/argos` |
| 4 | Não há remoção de empresa no cofre (offboarding) | Entra com a lixeira e a remoção definitiva |
| 5 | `disable_mlock = true` permite que chaves em memória vão para o swap | Swap desligado na VM em 2026-12-20 (`/etc/fstab` com backup em `/etc/fstab.bak`) |
