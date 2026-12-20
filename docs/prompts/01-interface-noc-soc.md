# Tarefa 01: interface do Argos com cara de NOC/SOC

**Pré-requisito:** Fase 0 aprovada e aplicação React criada na Fase 1. Se faltar, pare e avise.

Siga o `CLAUDE.md`. Esta tarefa é **grande**: login, dashboard e base visual. Se parte dela já existir, reclassifique e reduza a equipe.

## 1. Objetivo

1. Criar a base visual do Argos com a regra de cores **60-30-10**.
2. Dar cara de **centro de operações (NOC/SOC) multiempresa**.
3. Levar para o Argos o **vidro (glassmorphism)** do protótipo, sem perder leitura.
4. **Login:** chuva de caracteres estilo Matrix, hexágonos, desfoque e card de vidro.
5. **Dashboard:** widgets úteis para quem monitora várias empresas.

## 2. Base visual (só o Sênior, antes de delegar)

### Cores

| Parte | Uso |
|---|---|
| **60% base** | Fundo escuro, azul-marinho quase preto |
| **30% superfícies** | Painéis de vidro, menu e cabeçalho |
| **10% destaque** | Uma cor só, ciano ou verde, para ação, foco, link e dado em destaque |

- Status (ok, atenção, crítico, desconhecido) fica fora da regra e só aparece em indicadores, sempre com ícone e texto.
- A cor de destaque não pode ser confundida com o verde de "ok". Se o destaque for verde, ajuste o tom de status.
- Crie tokens CSS/Tailwind para tema escuro e claro. O escuro é o padrão.

### Vidro com leitura garantida

- `backdrop-blur` em login, menu, cabeçalho, janelas e painéis principais.
- Tabelas, listas longas e gráficos usam superfície translúcida quase opaca, sem desfoque em cada linha.
- Contraste mínimo AA medido sobre o fundo real. Alternativa opaca para `prefers-reduced-transparency`.

### Formas e movimento

- Cantos de 8 a 12 px. Sem botão ou campo em formato de pílula.
- Sem gradiente roxo, emoji como ícone, travessão em texto ou aumento de escala no formulário ao passar o mouse.
- A animação contínua fica **só no login**. No painel, animar apenas quando algo muda.

## 3. Login

Camadas, de trás para frente:

1. Chuva Matrix em `<canvas>`, componente próprio, lenta e discreta
2. Hexágonos semitransparentes
3. Desfoque e escurecimento
4. Card de vidro

**Conteúdo do card** (substitui o do modelo original):

- "Entrar com Microsoft"
- "Entrar com usuário da rede", com empresa ou domínio, usuário e senha
- Etapa de MFA: passkey ou código
- Links para política de privacidade e termos

**Não incluir** "Sign Up" nem "Forgot Password": a conta é criada pelo administrador e a senha pertence ao AD ou à Microsoft. No lugar, texto curto de ajuda para procurar o suporte.

Regras:

- Rótulo visível nos campos e `autocomplete="username"` e `"current-password"`.
- O switch pode ser "Lembrar meu usuário". Ele nunca guarda senha nem prolonga a sessão.
- Erro genérico, sem dizer se o usuário existe, e sem listar as empresas clientes.
- Com `prefers-reduced-motion`, fundo parado. Pausar o canvas com a aba oculta e limitar a cerca de 30 quadros por segundo.
- Enquanto o backend de login não existir, mostrar "Ambiente de demonstração" e não simular sucesso de autenticação.

## 4. Navegação

- Menu lateral: Painel, NOC, SOC, Bastion, Empresas, Administração. Itens conforme a permissão recebida do servidor.
- Hambúrguer animado **no portal**, não no login. Use `<button>` com `aria-expanded`.
- Cabeçalho: seletor de empresa sempre visível, busca global, sino de alertas e usuário.
- "Todas as empresas" mostra só as empresas atribuídas ao técnico.
- Celular: barra inferior entre as seções principais, com busca embaixo.

## 5. Dashboard

Ordem por importância. O Sênior pode ajustar, com motivo.

| Prioridade | Widget | Pergunta que responde |
|---|---|---|
| 1 | Alertas ativos por severidade, com empresa e tempo aberto | O que preciso resolver agora? |
| 1 | Hosts online, incidentes abertos e disponibilidade | Como está o ambiente? |
| 1 | Situação por empresa | Qual cliente tem problema? |
| 2 | Linha do tempo de segurança | O que aconteceu há pouco? |
| 2 | Tráfego e latência | A rede está normal? |
| 2 | Acesso rápido do Bastion: favoritos e recentes | Onde entro? |
| 3 | Mapa de unidades com status | Onde é o problema? |
| 3 | Equipe de plantão | Quem chamo? |
| Opcional | Globo de rotas | Só se houver unidades distantes e os arquivos que faltam |

- Todo widget mostra a hora da última atualização. Dado atrasado fica sinalizado e nunca aparece como "ok".
- KPI leva à lista que o originou.
- Trate carregando, vazio, erro e sem permissão.
- Use uma camada de dados com tipos. Os dados de exemplo ficam em um lugar só, com pelo menos duas empresas fictícias e o aviso "Dados de exemplo" na tela.
- Nunca use nome, IP ou dado real de cliente no exemplo.

## 6. Componentes externos

O código está em `docs/referencias/componentes-ui.md`. Onde houver conflito, **esta tarefa prevalece**.

| Componente | Uso | Ajuste obrigatório |
|---|---|---|
| Hexágonos (animate-ui) | Login | Cores por token. Sem efeito que siga o cursor |
| Formulário (Uiverse) | Login | Só a estética. Campos e botões da seção 3. Ícones do `lucide-react` |
| Hambúrguer (Uiverse) | Menu lateral | Trocar `#9941fc` pelo token e o checkbox por `<button>` |
| Switch (Uiverse) | Configurações | Cinza desligado, destaque ligado, rótulo e foco visível |
| Mapa (mapcn) | Dashboard | Ver abaixo |
| Globo de rotas | Opcional | **Faltam** `route-globe-utils/globe` e `global.css`. Sem eles, pule e relate |
| Avatares | Plantão | Usar iniciais ou foto autorizada. Remover `pravatar` |
| Ícones animados | Cards e sino | Pacote `@animate-ui/react`. Animar o sino só com alerta novo |

**Mapa:** o estilo padrão busca dados nos servidores da CARTO, que exigem chave de API e têm limite gratuito no uso comercial. Para um portal interno, prefira mapa hospedado no próprio servidor (por exemplo, Protomaps/PMTiles). O Sênior decide e registra em ADR. Nenhum outro recurso deve vir de servidor externo: fontes, imagens e ícones ficam no projeto, compatíveis com a CSP.

**Dependências:**

- Use só `motion`, com import de `motion/react`. Não instale também `framer-motion`.
- `@animate-ui/react` 2.5.1 pede React 19 e Motion 14 ou 15. Confirme ao instalar.
- `shadcn` pode sobrescrever arquivos. Veja o que vai mudar antes de aceitar.

**Licenças:** mantenha os créditos no topo de cada componente do Uiverse (MIT). O animate-ui usa MIT com Commons Clause: permite uso dentro do produto, mas não vender ou redistribuir os componentes isolados. Registre tudo em `THIRD_PARTY_NOTICES.md`.

## 7. Equipe e divisão

| Etapa | Quem | Tarefa | Arquivos |
|---|---|---|---|
| 1 | `junior-inventario` | Verificar React, TypeScript, Tailwind, shadcn, pastas e versões | Nenhum |
| 2 | Sênior | Instalar dependências, definir tokens, layout, tipos, rotas e pastas de cada Pleno | CSS global, configuração, `components/ui`, contratos |
| 3 | `pleno-frontend` (A) | Login | Página e componentes de login |
| 3 | `pleno-frontend` (B) | Painel e widgets | Página e componentes do dashboard |
| 3 | `pleno-frontend` (C), só se necessário | Menu, cabeçalho e celular | Componentes de navegação |
| 4 | `junior-testes` | Testes de tela, teclado, estados e troca de empresa | Arquivos de teste |
| 4 | `junior-qualidade` | Build, lint e tipos | Nenhum |
| 4 | `junior-seguranca` | Login, dados expostos, chamadas externas e CSP | Nenhum |
| 5 | Sênior | Revisar o diff, corrigir e entregar | Todos |

- O mesmo agente pode ter mais de uma instância, respeitando o total de 3 Plenos.
- Dois agentes nunca editam o mesmo arquivo. O que for compartilhado é pedido ao Sênior.
- Backend e integrações não entram nesta tarefa.

## 8. Pronto quando

- [ ] Build, lint, tipos e testes executados e passando
- [ ] Login e dashboard vistos no navegador em 1920, 1366 e 390 px de largura
- [ ] Uso completo por teclado, contraste AA e movimento reduzido verificados
- [ ] Trocar de empresa troca todos os dados, sem restos da anterior
- [ ] Nenhuma chamada externa não aprovada
- [ ] Nenhuma cor fixa fora dos tokens

## 9. Entrega final do Sênior

1. Equipe usada e motivo
2. Paleta 60-30-10, com cores e contraste
3. Arquivos criados e alterados
4. Capturas de tela do login e do dashboard
5. Resultado de build, lint, tipos e testes
6. Pendências e motivo, incluindo o globo
