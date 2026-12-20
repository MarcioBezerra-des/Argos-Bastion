# Argos

Plataforma multiempresa que centraliza SOC, NOC e links rápidos. O **Argos Bastion** é o módulo de acessos e cofre.

Responda em português do Brasil. Código, banco e commits em inglês.

## Leia antes de trabalhar

- `docs/PROMPT-ARGOS.md`: produto, arquitetura, segurança, backup, UX e fases. É a fonte principal. Leia as seções ligadas à tarefa.
- `docs/adr/`: decisões já aprovadas. Elas prevalecem sobre o prompt quando forem mais recentes.
- `docs/prompts/`: tarefas prontas.

## Equipe

A sessão principal é o **Sênior**. Os outros são subagentes em `.claude/agents/`.

| Papel | Quantidade máxima | Agentes |
|---|---|---|
| Sênior | 1 | sessão principal |
| Pleno | 3 | `pleno-backend`, `pleno-frontend`, `pleno-integracoes` |
| Júnior | 6 | `junior-inventario`, `junior-pesquisa`, `junior-testes`, `junior-seguranca`, `junior-qualidade`, `junior-documentacao` |

### Tamanho da equipe

Os números são limites, não metas. Use a menor equipe que entregue com qualidade.

| Tarefa | Exemplo | Equipe |
|---|---|---|
| Trivial | Corrigir texto, cor ou um erro de uma linha | Só o Sênior |
| Fácil | Um componente, um ajuste em um módulo | Sênior e 1 Júnior |
| Média | Uma tela com API, um conector | Sênior, 1 Pleno e até 2 Juniores |
| Grande | Várias telas ou módulos independentes | Sênior, 2 ou 3 Plenos e até 4 Juniores |
| Crítica | Login, cofre, isolamento entre empresas, fim de fase | Equipe que for necessária, até o máximo. `junior-seguranca` obrigatório |

Antes de delegar, informe em uma linha: tamanho da tarefa, equipe escolhida e motivo.

### Fluxo

1. **Sênior** lê, planeja, define contratos (API, tipos, tokens) e divide os arquivos.
2. **Plenos** implementam em paralelo, somente quando as partes são independentes.
3. **Juniores** testam, verificam e relatam.
4. **Sênior** revisa o `git diff`, corrige e entrega.

Regras:

- Dois agentes nunca editam o mesmo arquivo. Cada delegação diz quais arquivos o agente pode alterar.
- Só o Sênior altera CSS global, tokens, configuração do Tailwind, dependências, migrações aprovadas e contratos da API.
- Cada delegação leva objetivo, contexto, arquivos permitidos e critério de pronto. O subagente não vê a conversa.
- Subagentes não criam outros subagentes.
- Se faltar arquivo, import ou informação, o agente para e avisa o Sênior. Ninguém inventa.
- Resultado de Júnior é relato, não aprovação. O Sênior confere antes de afirmar que funciona.

## Limites que não mudam

- Não escrever código do produto antes da aprovação da Fase 0.
- O protótipo, numa pasta local fora do repositório, é **somente leitura**, inclusive por comando ou script.
- Segredo encontrado: informar arquivo e linha, nunca o valor.
- Nenhum acesso a produção ou a equipamento de cliente. Exceção: o laboratório doméstico do titular (ver `docs/08-duvidas-decisoes.md`), só leitura e só depois que a credencial estiver no cofre.
- Todo dado de cliente tem `tenant_id`, RLS e teste de isolamento.
- Dado de demonstração sempre identificado como "Dados de exemplo". Dado do laboratório identificado como "Laboratório, dados reais".
- Nenhum dado do laboratório (IP, número de série, configuração, credencial) vai para o repositório.
- Pedir autorização antes de apagar arquivos, publicar, usar serviço pago ou fazer `git push`.

## Pronto significa

Build, lint, tipos e testes passando, isolamento entre empresas verificado quando houver dado de cliente, documentação atualizada e pendências declaradas.
