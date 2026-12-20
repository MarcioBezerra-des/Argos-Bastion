# 07. Plano do MVP

Fase 0 · 2026-12-19

## Resultado

O MVP vai até a Fase 4, com NOC, Bastion e SOC funcionando para várias empresas isoladas. Por decisão do titular, entram no MVP quatro itens do protótipo que o PROMPT não previa:
- Modo TV;
- SLA com PDF;
- contas do AD e saúde dos DCs;
- conectores Snipe-IT, NetBox, UniFi e Oxidized.

Isso aumenta as Fases 2 e 4. A ordem abaixo põe primeiro o que reduz risco: isolamento, login e backup.

Os aplicativos (Fase 5) começam pelo Windows e depois vão para o Android. O iPhone fica fora.

## Fase 1: Base

| # | Tarefa | Depende de |
|---|---|---|
| 1.1 | Repositório, CI (build, lint, tipos, testes, varredura de segredos, `govulncheck`, `npm audit`) e pré-commit | Nada |
| 1.2 | Esqueleto Go do monólito: módulos, configuração, logs estruturados, erro com código de rastreio, cabeçalhos de segurança | 1.1 |
| 1.3 | PostgreSQL: papéis `argos_owner` e `argos_app`, migrações, tabelas da plataforma e `tenants`, RLS forçada | 1.2 |
| 1.4 | Middleware de tenancy, `SET LOCAL app.tenant_id`, testes de isolamento automáticos | 1.3 |
| 1.5 | OpenBao com namespace por empresa e cliente Go | 1.2 |
| 1.6 | Login AD via coletor mínimo (só LDAPS), passkey e TOTP, limites de tentativa | 1.4, 1.5, 1.9 |
| 1.7 | Login Entra com OIDC PKCE, lista de `tid`, conferência de `acrs` e alternativa de MFA do Argos | 1.4 |
| 1.8 | Perfis, atribuições técnico-empresa, conta de emergência, MFA repetido em ações críticas | 1.6, 1.7 |
| 1.9 | Coletor mínimo: certificado TLS mútuo, registro, hub, tarefas assinadas | 1.2 |
| 1.10 | Auditoria com cadeia de hash e cópia externa | 1.3 |
| 1.11 | Backup com PITR, backup do OpenBao, primeira restauração testada e documentada | 1.3, 1.5 |
| 1.12 | Front: React com tokens, login, tela de escolha de empresa (Geral no topo e empresas em ordem alfabética) e layout com seletor de empresa (Tarefa 01) | 1.7 |
| 1.13 | API da lista de empresas atribuídas e visão Geral (uma consulta por empresa), com teste de isolamento | 1.4 |

**Pronta quando:** o teste entre empresas falha como esperado e uma restauração completa funciona.

## Fase 2: Links e NOC

| # | Tarefa | Depende de |
|---|---|---|
| 2.1 | Empresas, sites, redes autorizadas e inventário de ativos | Fase 1 |
| 2.2 | Links rápidos por empresa e globais | 2.1 |
| 2.3 | Interface de conector e conector Zabbix em modo misto (local ou central) | 2.1 |
| 2.4 | Alertas: reconhecer, silenciar, atribuir, notas, sons e notificação | 2.3 |
| 2.5 | Conectores Fortinet (WAN, VPN, tráfego) e SNMPv3 genérico | 2.3 |
| 2.6 | Contas do AD e saúde dos DCs pelo coletor | 2.3 |
| 2.7 | Conectores NetBox, Snipe-IT, UniFi e Oxidized (leitura) | 2.3 |
| 2.8 | Painel geral, situação por empresa, detalhe do equipamento, busca Ctrl+K | 2.4 |
| 2.9 | Modo TV de 1 a 3 telas, com trava no alerta crítico | 2.8 |
| 2.10 | Canais de notificação (Teams e e-mail) por empresa | 2.4 |

**Pronta quando:** duas empresas de teste aparecem isoladas no mesmo painel.

## Fase 3: Bastion

| # | Tarefa | Depende de |
|---|---|---|
| 3.1 | Alvos de acesso e credenciais no OpenBao | Fase 2 |
| 3.2 | guacd e túnel pelo coletor | 3.1 |
| 3.3 | SSH e RDP com credencial injetada | 3.2 |
| 3.4 | Proxy HTTPS para as interfaces web dos equipamentos | 3.2 |
| 3.5 | Registro de sessão, motivo obrigatório, gravação configurável e cifrada | 3.3 |
| 3.6 | Revelar senha com MFA, motivo e alerta | 3.1 |
| 3.7 | Kali como alvo do Bastion | 3.3 |
| 3.8 | Nmap e captura (`tshark`/`dumpcap`) no coletor, com pedido e aprovação | 3.2 |

**Pronta quando:** o técnico acessa o equipamento sem ver a senha e tudo fica registrado.

## Fase 4: SOC e SLA

| # | Tarefa | Depende de |
|---|---|---|
| 4.1 | Conector Wazuh 4.14 (API e indexer) em modo misto | Fase 2 |
| 4.2 | Alertas de segurança, triagem, incidentes e histórico | 4.1 |
| 4.3 | Explorador de eventos com filtros e MITRE | 4.1 |
| 4.4 | Eventos do FortiGate (bloqueios, saída suspeita, logins de administrador) | 4.1, 2.5 |
| 4.5 | Página do IP com logs internos. A reputação externa fica para depois | 4.2 |
| 4.6 | SLA mensal por empresa, link e serviço, com PDF | 2.3 |
| 4.7 | Conector VirusTotal pronto e desligado até haver contrato Premium | 4.2 |

**Pronta quando:** um alerta vai da chegada ao encerramento com histórico, e o SLA do mês é gerado para duas empresas.

## Fase 5: Aplicativos

| # | Tarefa | Depende de |
|---|---|---|
| 5.1 | Gateway de apps com TLS mútuo, registro, aprovação e revogação de dispositivos | Fase 1 |
| 5.2 | Tauri 2 Windows com instalador assinado | 5.1 |
| 5.3 | Tauri 2 Android | 5.2 |

**Pronta quando:** um dispositivo revogado perde o acesso.

## Fora do MVP

- Aplicativo de iPhone, que exige Mac e conta Apple Developer.
- VirusTotal Premium, enquanto não houver orçamento.
- Ações que alteram equipamentos.
- Microsoft 365 e serviços externos.
- Certificados e domínios.
- Shodan, CISA KEV, PSIRT e NVD.
- BookStack.
- Mapa de ataques ao vivo.
- Paletas extras de tema.
- Toner por SNMP e tradução automática, que foram descartados.
- Site institucional.
- Cisco, Aruba, MikroTik, Intelbras e Redfish entram na Fase 6, salvo o SNMPv3 genérico, que entra na Fase 2.

## Riscos de prazo

- O escopo extra aumenta as Fases 2 e 4. Se o prazo apertar, Modo TV e UniFi são os primeiros candidatos a sair.
- O Wazuh 5.0 exige nova instalação. Planejar a migração depois da Fase 4.
- O TypeScript 7 não tem API estável. Se o lint ou outras ferramentas falharem, fixar a 6.x em paralelo.
