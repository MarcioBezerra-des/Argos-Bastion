# 06. Direção visual

Fase 0 · 2026-12-19 · Fontes: `D:\Projects\1- ARGOS BASTION\Visual` (prints e prompts de animação) e capturas do protótipo

## Resultado

O Argos herda do protótipo a base escura, os cards densos e o acento ciano. Também herda os números em fonte mono, o frescor do dado ("há 8 s") e a fonte do dado no rodapé do card.

Fica de fora do protótipo e das referências:
- botões e chips em formato de pílula;
- status só pela cor;
- gradientes roxos dos logos de terceiros;
- o tom de "app de música" da referência de menu.

Há três telas que não existem em nenhum print e foram desenhadas do zero:
- seletor de empresa;
- detalhe do equipamento;
- Bastion.

Os prints contêm dados reais: nomes de pessoas, endereços públicos, circuitos, domínios e bairros. Eles **não podem ir para um repositório** sem anonimização. O arquivo `Visual/Prints/Fortinet_CA_SSL.cer` também não vai para o repositório.

## 1. Leitura dos prints

| Print | Aproveitar | Evitar |
|---|---|---|
| `portal.png` (visão geral) | KPI com valor em mono, unidade e subtexto de origem. Contagem por severidade com rótulo. Feed com tempo relativo | Pino de mapa só com cor. Mapa ocupando metade da tela. IP em destaque como elemento principal |
| `portal2.png` (links) | Card de link com nome, interface, status em texto, taxa e % da capacidade. Legenda "10 min / agora". Fonte no rodapé | Sparkline sem escala. Ponto verde como único indicador |
| `portal3.png` (AD e erros) | Estado vazio com ícone e frase. Erro explicado em texto | A palavra "erro" sem explicação nem ação |
| `portal4.png` (serviços externos) | Latência grande, tipo, código HTTP e "verificado há 1 min" | Chips em pílula. Status de serviço só pela cor |
| `Portal5.png` (M365) | Severidade escrita junto da cor. "Ver todos (24)". Ícone de link externo | Mistura de idiomas. Chips em pílula |
| `portal6.png` (segurança e infra) | Linha do tempo com fonte, severidade e host. Caminho em mono. "Vence em N dias" com data | Excesso de chips. Cards sem hierarquia entre si |
| `portal7.png` (links rápidos) | Grupos por categoria. Card compacto com título e função | Falta indicar a empresa e o estado da ferramenta |
| `Menu aberto.jpeg` (referência de terceiro) | Busca no topo do menu, seções com rótulo, badge em texto, marca do item ativo, alternância de tema | Fundo decorativo atrás do vidro, ícones coloridos com gradiente roxo, botão flutuante redondo |
| `Menu Recolhido.jpeg` | Trilho de ícones com tooltip mostrando o rótulo e o badge | Trilho em pílula. Ícone sem rótulo para o teclado |
| Logos (Microsoft, Grafana, NetBox, UniFi, Zabbix, BookStack, Vaultwarden, Snipe-IT) | Só como ícone de link para o produto, sem alterar o logo | Usar na navegação do Argos. O logo do Zabbix é vermelho e se confunde com status crítico: mostrar pequeno e em tom neutro |
| `icones-prototipo` | O traço arredondado de espessura única serve de base. O `cofre.svg` é bom ponto de partida para o Bastion | Tile com gradiente e brilho, nomes de produto nos arquivos. Normalizar para grade de 24 px, traço de 1,5 a 2 px e `currentColor` |
| `Visual/*.txt` (13 animações) | Toggle, success check, número que muda, badge de notificação, revelação de painel, troca de ícone, barra de progresso, erro com tremor, cópia para a área de transferência | Como no PROMPT: animação contínua só no login. No painel, animar só quando algo muda. Respeitar `prefers-reduced-motion` |
| `Dashboard.mp4`, `Menu.mp4` | Não analisados (vídeo) | |

### Padrões que se repetem

- Card escuro com borda de 1 px.
- Título de seção em caixa alta, cinza, com espaçamento entre letras.
- Números e identificadores sempre em mono.
- Frescor e fonte do dado em todo card.
- Acento ciano usado com moderação, já perto da regra 60-30-10.
- Barra superior com presença da equipe, relógio e alertas.

## 2. Tokens (proposta inicial; valores finais na Tarefa 01, com contraste medido)

| Papel | Escuro (padrão) | Claro | Uso |
|---|---|---|---|
| 60% base | `#0B141C` | `#F4F6F8` | Fundo |
| 30% superfície | `#121D27` (vidro: 85% de opacidade + blur no menu e no cabeçalho) | `#FFFFFF` | Cards, menu, cabeçalho |
| Borda | `#22313D` | `#D5DCE2` | Contorno de 1 px |
| Texto | `#E6EDF3` | `#0F1A24` | Principal |
| Texto secundário | `#8A99A6` | `#52606D` | Rótulos, fonte do dado |
| 10% destaque | `#22D3EE` (ciano) | `#0E7490` | Ação, foco, link, dado em destaque |
| OK | `#34D399` + ícone de check + "OK" | `#047857` | Só em indicador |
| Atenção | `#F5B83D` + triângulo + "Atenção" | `#B45309` | Só em indicador |
| Crítico | `#F0626B` + octógono + "Crítico" | `#B91C1C` | Só em indicador |
| Desconhecido ou atrasado | `#8A99A6` + relógio + "Sem dados há N min" | `#52606D` | Dado atrasado nunca aparece como OK |

Regras de forma e texto:
- Cantos de 8 px nos campos e botões e de 12 px nos cards. Chips com raio de 4 a 6 px, nunca em pílula.
- Fonte sans para a interface e mono para números, IPs, MACs e horários. Os arquivos de fonte ficam no projeto, sem CDN.
- Ícones: uma família só (`lucide-react`), mais os ícones próprios derivados de `icones-prototipo` no mesmo traço.

## 3. Esboços

Os esboços abaixo mostram estrutura, não aparência final. Todos os dados mostrados são **dados de exemplo**, com empresas fictícias.

### 3.0 Escolha de empresa (logo após o login)

Por ser NOC/SOC multiempresa, a primeira tela depois do login é a escolha de empresa.

```
┌─────────────────────────────────────────────────────────────────────────────────────────┐
│ ARGOS                         Escolha a empresa             [Filtrar ....]  Usuário ▾   │
├─────────────────────────────────────────────────────────────────────────────────────────┤
│ ┌─────────────────────────────────────────────────────────────────────────────────────┐ │
│ │ GERAL · todas as suas empresas (3)               ▲ Crítico  1 crít · 5 atenção      │ │
│ │ 412/420 hosts online · último dado há 20 s                              [Entrar]    │ │
│ └─────────────────────────────────────────────────────────────────────────────────────┘ │
│ ┌──────────────────────────┐ ┌──────────────────────────┐ ┌──────────────────────────┐  │
│ │ Empresa Alfa             │ │ Empresa Beta             │ │ Empresa Gama             │  │
│ │ ▲ Crítico                │ │ ▲ Atenção                │ │ ✓ OK                     │  │
│ │ 1 crít · 2 atenção       │ │ 0 crít · 3 atenção       │ │ 0 crít · 0 atenção       │  │
│ │ 140 hosts · há 20 s      │ │ 180 hosts · há 1 min     │ │ 92 hosts · há 30 s       │  │
│ └──────────────────────────┘ └──────────────────────────┘ └──────────────────────────┘  │
│                                                                        Dados de exemplo │
└─────────────────────────────────────────────────────────────────────────────────────────┘
```

Regras:
- **Geral fica sempre no topo**, em card largo, separado das empresas. Ele reúne todas as empresas atribuídas ao usuário e abre o painel geral (3.1).
- As empresas vêm abaixo em **ordem alfabética**, com ordenação `pt-BR` que ignora acento e caixa. A ordem não muda com o estado, para o técnico achar a empresa sempre no mesmo lugar. O estado aparece no próprio card, com ícone e texto.
- Formato: **grade de cards**, não carrossel. O carrossel esconde empresas fora da tela e pede cliques para achar uma delas. Com até 10 empresas, a grade mostra todas de uma vez. Em tela estreita, a grade vira lista.
- Cada card mostra: nome, estado geral, contagem de críticos e atenção, hosts e hora do último dado. Dado atrasado aparece como "Sem dados há N min", nunca como OK.
- Teclado: o foco começa no filtro. Digitar filtra os cards. Setas movem o foco e Enter entra.
- Só aparecem as empresas atribuídas ao usuário. A lista vem do servidor, nunca de filtro no navegador.
- Usuário com uma única empresa, como o usuário do cliente, pula esta tela e não vê o Geral.
- Depois de escolher, o seletor do cabeçalho troca de empresa sem voltar a esta tela. O seletor segue a mesma ordem: Geral no topo e as empresas em ordem alfabética.

### 3.1 Painel geral

```
┌────────────┬───────────────────────────────────────────────────────────────────────────┐
│ ARGOS      │ [Empresa: Geral (3) ▾]  [Buscar Ctrl+K .............]  14:02 [sino]4 Usuário│
│            ├───────────────────────────────────────────────────────────────────────────┤
│ Painel     │ EXIGE ATENÇÃO AGORA                                         Dados de exemplo│
│ NOC        │ ▲ Crítico  Empresa Alfa · fw-borda · Link principal caído · 12 min  [Abrir] │
│ SOC        │ ▲ Atenção  Empresa Beta · srv-arquivos · Disco 92% · 40 min         [Abrir] │
│ Bastion    ├──────────────┬──────────────┬──────────────┬──────────────────────────────┤
│ Empresas   │ HOSTS ONLINE │ ALERTAS      │ INCIDENTES   │ DISPONIBILIDADE 30 D         │
│ Admin      │ 412 / 420    │ 2 Crít 5 At. │ 1 aberto     │ 99,82 %                      │
│            │ Zabbix·há 20s│ há 20 s      │ há 1 min     │ meta 99,5 %                  │
│            ├──────────────┴──────────────┴──────────────┼──────────────────────────────┤
│ ────────── │ SITUAÇÃO POR EMPRESA                       │ LINHA DO TEMPO DE SEGURANÇA  │
│ Recentes   │ Empresa  Hosts  Crít  At.  Links  Estado   │ 13:58 Wazuh  Alta   Beta     │
│ fw-borda   │ Alfa     140    1     2    2/2    ▲ Crít.  │ 13:51 FGT    Média  Alfa     │
│ srv-ad01   │ Beta     180    0     3    1/2    ▲ Aten.  │ 13:40 Wazuh  Baixa  Gama     │
│            │ Gama     92     0     0    2/2    ✓ OK     │ [Ver no SOC]                 │
│            ├────────────────────────────────────────────┼──────────────────────────────┤
│            │ TRÁFEGO E LATÊNCIA (10 min)                │ BASTION: FAVORITOS E RECENTES│
│            │ Alfa link 1  ▁▂▃▅▃▂  48 Mb/s · 12 ms       │ fw-borda (Alfa)  SSH  [Abrir]│
│            │ Beta link 1  ▁▁▂▂▃▅  91 Mb/s · 80 ms ▲     │ srv-ad01 (Beta)  RDP  [Abrir]│
└────────────┴────────────────────────────────────────────┴──────────────────────────────┘
```

- A faixa "Exige atenção agora" traz só itens críticos e de atenção, segundo o efeito Von Restorff.
- Cada KPI leva à lista que o originou.
- Todo widget mostra a fonte do dado e a hora da última atualização.

### 3.2 Detalhe do equipamento

```
┌─────────────────────────────────────────────────────────────────────────────────────────┐
│ Empresa Alfa › Matriz › fw-borda                                       Dados de exemplo │
│ FIREWALL · Fabricante X · Modelo Y · versão 7.6.2   ▲ Crítico: link principal caído     │
│ [Abrir SSH] [Abrir HTTPS]        [Reconhecer alerta]                [⋯ mais ações]      │
├───────────────────────────┬─────────────────────────────────────────────────────────────┤
│ RESUMO                    │ ALERTAS ATIVOS (2)                                          │
│ IP gerência  10.x.x.x     │ ▲ Crítico  Link principal caído   12 min  Zabbix  [Recon.]  │
│ Série        ABC123       │ ▲ Atenção  CPU 85%                 3 min  Zabbix            │
│ Criticidade  Alta         ├─────────────────────────────────────────────────────────────┤
│ Coletor      col-alfa ✓   │ INTERFACES                                                  │
│ Último dado  há 20 s      │ wan1  ✕ Desligada  0 Mb/s     wan2  ✓ Ativa  48 Mb/s        │
├───────────────────────────┤ lan   ✓ Ativa      120 Mb/s   VPN   12/14 túneis            │
│ ORIGENS                   ├─────────────────────────────────────────────────────────────┤
│ Zabbix   ✓ há 20 s        │ SEGURANÇA (Wazuh, 24 h)       │ ACESSOS RECENTES (Bastion)  │
│ Wazuh    ✓ há 1 min       │ 3 alertas · 0 críticos         │ 13:20 técnico A · SSH · 8m  │
│ NetBox   ✓ sincronizado   │ Último: login admin 13:05      │ 09:02 técnico B · HTTPS · 3m│
│ Oxidized ✓ backup 02:00   │ [Ver eventos]                  │ [Ver todos]                 │
└───────────────────────────┴────────────────────────────────┴────────────────────────────┘
```

- Dados e ações do mesmo equipamento ficam juntos, pela lei da proximidade.
- Ações destrutivas ficam no menu "mais ações", longe da ação principal, pela lei de Fitts.

### 3.3 Bastion

```
┌─────────────────────────────────────────────────────────────────────────────────────────┐
│ BASTION · Empresa: Alfa ▾                 [Buscar equipamento, IP ou nome ..........]   │
├───────────────────────────────┬─────────────────────────────────────────────────────────┤
│ FAVORITOS                     │ Abrir acesso: fw-borda (Empresa Alfa)                   │
│ ★ fw-borda       SSH  HTTPS   │ Protocolo   (•) SSH  ( ) HTTPS                          │
│ ★ srv-ad01       RDP          │ Credencial  Conta de serviço do cofre · você não verá a │
│ RECENTES                      │             senha                                       │
│ sw-core-01       SSH   ontem  │ Motivo *    [Chamado 1234: verificar link principal  ]  │
│ srv-arquivos     RDP   2 d    │ Gravação    Ativa nesta empresa (aviso exibido ao abrir)│
│ TODOS (Alfa)                  │ Equipamento crítico: confirme com sua passkey           │
│ Firewalls (2) ▸               │                                                         │
│ Servidores (14) ▸             │                [Cancelar]        [Confirmar e abrir]    │
│ Switches (6) ▸                ├─────────────────────────────────────────────────────────┤
│                               │ SESSÕES ATIVAS (1)                                      │
│                               │ técnico A · srv-ad01 · RDP · 00:12:40       [Encerrar]  │
└───────────────────────────────┴─────────────────────────────────────────────────────────┘
```

- A empresa ativa aparece no título e de novo na confirmação.
- O motivo é obrigatório.
- A sessão abre numa nova aba, com a faixa "Sessão gravada · Empresa Alfa · fw-borda" sempre visível.

## 4. Próximos passos (Tarefa 01)

- Medir o contraste AA dos tokens sobre o fundo real.
- Definir a alternativa opaca para `prefers-reduced-transparency`.
- Criar o login com a chuva estilo Matrix e os hexágonos, como especificado na Tarefa 01.
- Analisar os dois vídeos de `Visual/Prints`.
