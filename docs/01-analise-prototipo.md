# 01. Análise do protótipo

Fase 0 · Data da análise: 2026-12-19 · Fonte: a pasta local do protótipo (somente leitura)

## Resultado

O protótipo é um portal NOC/SOC de **uma empresa só**. O front já usa a mesma base que o Argos vai usar: React, TypeScript, Tailwind e shadcn. O backend é Python sem framework, com SQLite. O login fica fora da aplicação, numa combinação de Authelia, oauth2-proxy e Caddy.

A funcionalidade é boa referência para o NOC e o SOC. A arquitetura não serve para o Argos:

- não há isolamento entre empresas;
- a autorização depende do proxy;
- os dados do cliente original estão fixos no código.

Nenhum segredo com valor foi encontrado no código, no pacote do navegador ou no histórico git.

O titular do protótipo e do Argos é o mesmo autor. O código do front pode ser copiado quando for útil, sempre sem dados do cliente original e com revisão.

## 1. O que existe

### Pastas

| Pasta | Conteúdo |
|---|---|
| `versao-2026-12-16` | Versão mais recente e base desta análise: `portal-noc` (front, 79 commits), `gp-info` (backend), `threatmap` (coletor de ataques), `deploy`, manual |
| `versao-2026-12-15` | Mesmo código-fonte da 16. Mudam só os metadados do git e a ausência do manual |
| `portal-antigo` | Front antigo (12 telas), capturas `.shots` (v2 a v19) e pasta de ideias visuais |
| `servidor` | Backend antigo, num arquivo único, anterior à divisão em pacote |

### Stack

| Parte | Tecnologia |
|---|---|
| Front `portal-noc` | TypeScript 7, React 19.3, Vite 8, Tailwind 4, shadcn, maplibre-gl, `motion` e `framer-motion`, lucide-react, oxlint |
| Backend `gp-info` | Python 3 só com a biblioteca padrão (`http.server`, `sqlite3`, `urllib`) e `cryptography`. Chama `curl`, `ldapsearch` e `snmpwalk` por subprocess. Escuta só em loopback |
| Coletor `threatmap` | Python 3 e SQLite |
| Login | Authelia (AD com TOTP), oauth2-proxy (Entra ID), Caddy `forward_auth` e `authgate.py` |
| Publicação | systemd e Caddy. Não há Docker, `requirements.txt` nem `pyproject` |

### Telas

| Rota | Tela |
|---|---|
| `/` | Visão geral: faixa "exige atenção agora", indicadores, mapa e alertas |
| `/unidades`, `/unidade/<id>` | Unidades, links WAN e VPN |
| `/seguranca` | Ameaças bloqueadas, saída suspeita, logs do FortiGate |
| `/trafego` | Uso dos links em tempo real |
| `/contas` | Contas do AD, grupos privilegiados, controladores de domínio |
| `/servicos` | Sites externos, saúde e licenças do Microsoft 365 |
| `/infra` | Certificados, domínios, Oxidized, mudanças, switches UniFi |
| `/links` | Links rápidos com edição |
| `/avisos` | Regras de aviso automático no Teams |
| `/wazuh` | Agentes, alertas, integridade de arquivos, vulnerabilidades, explorador de eventos |
| `/sla` | Disponibilidade mensal com impressão em PDF |
| `/administracao` | Firewalls, integrações, serviços, auditoria |
| `/ip/<ip>`, `/ativo/<nome>` | Painel do IP e página da máquina |
| `/ataques`, `/tv` | Mapa em tela cheia e Modo TV (1 a 3 telas) |

A busca rápida (Ctrl+K) está em `components/search/command-palette.tsx`.

### Backend

O `gp-info` atende cerca de 25 rotas em `/__info/*`: status, equipe, links, alertas, reconhecimentos, histórico, tráfego, busca, AD, eventos do Wazuh, IP, ativo, SLA e administração. As escritas usam controle de versão otimista e devolvem 409 em caso de conflito. O `threatmap` atende `/__threats/*`.

### Dados

| Armazenamento | Conteúdo |
|---|---|
| SQLite `admin.db` | Firewalls, integrações, serviços, segredos cifrados (AES-GCM) e auditoria que só aceita inclusão |
| SQLite `sla.db` | Alvos, amostras, consolidação diária, incidentes |
| SQLite `threats.db` | Eventos e saídas suspeitas, com retenção de 30 dias |
| JSON em `/var/lib/gp-info` | Links, regras de aviso, reconhecimentos, histórico |
| Memória | O restante do status |

### Integrações

FortiGate (REST com chave pública fixada), Wazuh (API e indexer, com usuários somente leitura), Zabbix (JSON-RPC e proxy no Caddy), AD (LDAPS), Microsoft Graph, Azure Translator, webhooks do Teams, Snipe-IT, NetBox, BookStack, Oxidized, SNMP de impressoras, Shodan InternetDB, CISA KEV, Fortinet PSIRT, NVD, IANA RDAP e verificação de sites externos.

## 2. Manter, refazer ou descartar

| Função | Decisão | Motivo |
|---|---|---|
| Visão geral com faixa "exige atenção agora" | Manter a ideia | Corresponde aos widgets de prioridade 1 da Tarefa 01. Refazer por empresa |
| Unidades, links WAN, VPN e tráfego | Manter a ideia, refazer | Passa a ser conector Fortinet e Zabbix pelo coletor Go |
| Alertas do Zabbix com reconhecer, silenciar, sons e notificação | Manter a ideia, refazer | Núcleo do NOC. O reconhecimento precisa de auditoria por empresa |
| Ameaças e saída suspeita (threatmap) | Refazer | Coletor Python com SQLite passa a ser coletor Go com dados no PostgreSQL |
| Logins de administrador e força bruta no FortiGate | Manter a ideia | Vem dos logs no Wazuh. Fase 4 |
| Wazuh: agentes, alertas, integridade, vulnerabilidades, explorador | Manter a ideia, refazer | Núcleo do SOC na Fase 4. Suportar a 4.14 primeiro |
| Contas do AD e saúde dos DCs | Manter a ideia | Pelo coletor, com LDAPS. Entra no MVP por decisão do titular |
| Página da máquina e do IP | Manter a ideia | Base do Bastion: o botão de RDP e SSH passa a abrir sessão pelo Guacamole com credencial do cofre |
| Busca Ctrl+K | Manter | Barata e reduz a quantidade de opções à vista |
| Serviços externos e Microsoft 365 | Manter a ideia, adiar | Fase 6, com credencial do Graph por empresa |
| Certificados e domínios | Manter a ideia, adiar | Fase 6 |
| Oxidized, UniFi, Snipe-IT, NetBox | Manter a ideia | Conectores no MVP por decisão do titular |
| BookStack | Adiar | Conector opcional |
| SLA mensal com PDF | Manter a ideia | No MVP por decisão do titular |
| Avisos no Teams | Refazer | Canal de notificação genérico por empresa (Teams, e-mail, outros) |
| Links rápidos editáveis | Manter | Fase 2 do PROMPT |
| Administração: integrações, teste de conexão, auditoria | Manter a ideia, refazer | Segue a interface única de conector. O teste não pode alcançar a rede de outra empresa |
| Modo TV | Manter a ideia | No MVP por decisão do titular |
| Tema, densidade e colunas | Manter em parte | Tema claro e escuro e densidade no MVP. Paletas extras ficam fora |
| Mapa de ataques ao vivo | Opcional | Só com mapa hospedado no próprio servidor |
| Shodan, CISA KEV, Fortinet PSIRT, NVD | Manter a ideia, adiar | Fase 6. Confirmar os termos do Shodan para uso comercial |
| Toner por SNMP e tradução automática | Descartar | Pouco valor para um NOC/SOC multiempresa |
| Authelia, oauth2-proxy, authgate e `forward_auth` | Descartar | Login nativo do Argos, com sessão validada no servidor |
| Backend Python, SQLite e arquivos JSON | Descartar | Go com PostgreSQL e RLS |
| Criptografia própria de segredos (`secretbox.py`) | Descartar | OpenBao |
| Auditoria que só aceita inclusão e versão otimista | Manter a ideia | Exigência do PROMPT, seção 7 |
| Dados de exemplo isolados (`withExample`) | Manter a ideia, refazer | Os exemplos não podem ir para o pacote de produção. Aviso "Dados de exemplo" na tela |
| Front React, TypeScript, Tailwind e shadcn | Manter a base | É a mesma escolha do PROMPT. Pode copiar componentes, removendo dados do cliente original |

### O que vale copiar do front

Copiar com revisão:
- componentes de tabela e filtros;
- paleta de comandos;
- página da máquina;
- explorador de eventos do Wazuh;
- impressão do SLA (`sla-print.css`);
- layout do Modo TV.

Não copiar:
- `src/data/*`, que tem dados do cliente original;
- `units.ts`;
- `api.ts` como está, porque tem imports estáticos de exemplos;
- qualquer uso de `framer-motion`, porque a Tarefa 01 permite só `motion`.

## 3. Riscos encontrados no protótipo

Os segredos estão indicados só por arquivo e linha, nunca pelo valor. Caminhos relativos a `versao-2026-12-16`.

| # | Gravidade | Onde | Problema | Como o Argos evita |
|---|---|---|---|---|
| 1 | Alta | `gp-info/gpinfo/server.py:44-124`, `threatmap/collector.py:463-479` | Rotas de leitura sem checagem própria. Quem protege é só o `forward_auth` do Caddy | Sessão validada no próprio servidor Go. Toda rota nega por padrão e há teste que lista todas as rotas |
| 2 | Alta | `gp-info/gpinfo/server.py:47,127,144` | Administração e escritas confiam nos cabeçalhos `Remote-User` e `Remote-Groups`. Qualquer processo na VM pode forjar esses cabeçalhos | Nunca confiar em cabeçalho para identidade |
| 3 | Alta no multiempresa | `gp-info/gpinfo/server.py:56-117` | Não há escopo por objeto. Num sistema multiempresa isso vira acesso a dados de outra empresa | `tenant_id`, RLS e teste de isolamento |
| 4 | Média | `portal-noc/src/lib/api.ts:5-12` | Exemplos com nomes e endereços internos entram no pacote de produção por import estático | Exemplos só no build de desenvolvimento. O CI procura endereços privados no `dist/` |
| 5 | Média | `portal-noc/src/lib/api.ts:200` | Cookie de sessão válido para todos os subdomínios | Cookie `__Host-`, sem Domain, com `HttpOnly`, `Secure` e `SameSite` |
| 6 | Média | `portal-noc/deploy/authelia-2fa-sites.sh:2-14` | Sistemas auxiliares com um fator só até alguém rodar o script | MFA obrigatório para todas as contas |
| 7 | Média | `portal-noc/deploy/authgate.py:54`, `portal-noc/deploy/sso-entra.sh:139-141` | Identidade Microsoft reduzida ao prefixo do e-mail, com e-mail não verificado aceito | Identidade formada por emissor, `oid` e empresa. Grupo mapeado para papel de forma explícita |
| 8 | Média | scripts de `deploy` e `portal-noc/index.html:7-22` | Sem CSP, HSTS ou X-Frame-Options. O script inline impede uma CSP estrita | Cabeçalhos no servidor Go. CSP com nonce ou hash |
| 9 | Média | `gp-info/gpinfo/admin.py:132-140`, `gp-info/gpinfo/admintest.py` | O teste de conexão chama URLs cadastradas pelo administrador (SSRF por usuário privilegiado) | O conector roda no coletor da própria empresa, com lista de destinos permitidos |
| 10 | Baixa | `gp-info/gpinfo/server.py:124`, `threatmap/collector.py:479` | O erro 500 devolve a mensagem interna ao navegador | Erro genérico com código de rastreio |
| 11 | Baixa | `gp-info/gpinfo/modules/toner.py:14` | Community SNMP aparece na linha de comando | Biblioteca SNMP nativa, sem processo externo |
| 12 | Baixa | `gp-info/gpinfo/modules/wazuh.py:78-96`, `gp-info/gpinfo/clients.py:13` | TLS sem verificação, compensado por chave fixada | Verificação com CA própria ou chave fixada, nunca desligada |
| 13 | Baixa | `gp-info/gpinfo/config.py`, `portal-noc/src/data/units.ts`, `portal-noc/deploy/sso-entra.sh:22-23`, `portal-noc/src/data/examples.ts:12` | dados fixos do cliente original: endereços, domínios, grupos, identificadores do Entra, login real em exemplo | Tudo vira configuração por empresa no banco |
| 14 | Info | `portal-antigo/Ideias visuais/Fortinet_CA_SSL.cer` e `Visual/Prints/Fortinet_CA_SSL.cer` | Certificado público de inspeção SSL. Não é chave privada | Não colocar no repositório do Argos |

### Boas práticas do protótipo que continuam valendo

- Segredos fora do código, carregados pelo systemd.
- Cifra autenticada com dado associado por registro.
- Serviços escutando só em loopback e units do systemd endurecidas.
- Filtro LDAP escapado.
- Processos externos chamados sem shell.
- Escrita exige origem conferida, JSON e versão.
- Auditoria que só aceita inclusão.
- Links aceitam só http e https.
- Nenhum `innerHTML` no front.

## 4. Contradições entre protótipo, resumo e PROMPT

| # | Fonte | Diz | Realidade |
|---|---|---|---|
| 1 | PROMPT, seção 2 | O protótipo é em Python | O front é React com TypeScript. Só o backend é Python |
| 2 | PROMPT, seção 3 | Ideias visuais dentro da pasta do projeto | Estavam dentro do protótipo. Foram copiadas para `Visual/Prints` |
| 3 | Resumo | Avisos enviam comunicados ao Teams | O código só tem regras automáticas e teste de canal |
| 4 | Resumo | Página do IP mostra país, dono da rede e reputação | O código mostra nome reverso, Shodan e logs. Não mostra ASN, país nem reputação |
| 5 | Resumo | Administração bloqueada também no servidor | Verdade só para administração e escritas, e via cabeçalho do proxy. As leituras não têm checagem |
| 6 | Resumo × PROMPT | Escopo | O protótipo tem Snipe-IT, NetBox, Oxidized, UniFi, BookStack, M365, Teams, SLA e TV. O PROMPT pede Cisco, Aruba, MikroTik, Intelbras, Redfish, VirusTotal, Nmap, Wireshark, Kali, cofre e Guacamole, que não existem no protótipo |
| 7 | PROMPT, seção 5 | MFA do Entra comprovado no token | O protótipo não confere nenhuma claim |
| 8 | Tarefa 01 | Usar só `motion` | O protótipo usa `motion` e `framer-motion` |
| 9 | PROMPT, seção 9.4 | Nenhum dado real em exemplo | Os exemplos do protótipo têm nomes e endereços internos |

## 5. O que não foi verificado

- Caddyfile, configuração do Authelia (limite de tentativas), regra de rede de acesso e rota `/__zabbix`. Ficam só no servidor.
- `MANUAL-PORTAL-NOC.pdf`, `RESUMO-PORTAL-NOC.pdf`, pacote `dist/` real. Build e testes não foram executados.
- Leitura completa do backend antigo em `servidor/`. Foi feita só busca de segredos e chamadas de processo.
- Quais módulos estão com credencial ativa em produção.
