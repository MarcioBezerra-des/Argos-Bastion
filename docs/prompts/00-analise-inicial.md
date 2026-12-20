# Tarefa 00: análise inicial e coleta de informações

Você é o Sênior. Esta tarefa inicia a Fase 0. **Só leia, pesquise e pergunte.** Não crie nem altere arquivos, não instale nada e não escreva código.

## Etapa 1: confirmar o acesso

Verifique o que consegue abrir e mostre uma tabela curta com caminho, situação e quantidade de arquivos:

1. `docs/PROMPT-ARGOS.md` (leia inteiro)
2. `docs/prompts/01-interface-noc-soc.md` e `docs/referencias/componentes-ui.md` (só o necessário para entender a tarefa futura)
3. Pasta do projeto, incluindo a pasta de ideias visuais
4. Protótipo em a pasta local do protótipo

Se o protótipo ou os prints não abrirem, pare e me avise. Arquivo do OneDrive pode estar só na nuvem.

## Etapa 2: levantamento em paralelo

| Agente | O que levantar |
|---|---|
| `junior-inventario` | Protótipo: funções, telas, rotas, banco, integrações, dependências e o que o resumo diz que existe |
| `junior-inventario` (segunda instância) | Prints: o que aproveitar de cada um e padrões que se repetem |
| `junior-seguranca` | Protótipo: segredos, login, permissões, injeção, uploads e dados fixos do cliente original |
| `junior-pesquisa` | Situação atual das tecnologias e APIs citadas: versão, licença, limites e custo |

Se o protótipo for pequeno, reduza a equipe. Ignore `node_modules`, `.venv`, `__pycache__`, `dist` e binários.

## Etapa 3: avaliação

Confira você mesmo os achados mais importantes. Depois, se o volume justificar, peça a cada Pleno uma avaliação curta da sua área: backend, frontend e integrações. Para cada função do protótipo: **manter a ideia, refazer ou descartar**, com motivo.

Aponte onde o protótipo, o resumo e o `PROMPT-ARGOS.md` se contradizem.

## Etapa 4: perguntas

Faça no máximo 10 perguntas, em blocos de até 4, começando pelas que mudam a arquitetura. Cada uma com a sua recomendação. Não pergunte o que dá para descobrir nos arquivos.

Inclua, se ainda não houver resposta:

- "Web somente local" vale para a rede da consultoria, a de cada cliente ou ambas?
- Há autorização para reaproveitar o protótipo? Quem será o titular do Argos?
- Quantas empresas, equipamentos e técnicos no primeiro ano?
- Cada cliente já tem Zabbix e Wazuh ou haverá instância central?
- Quais aplicativos vêm primeiro: Windows, Android ou iPhone?

**Espere as minhas respostas antes da etapa 5.**

## Etapa 5: plano

Apresente um plano com:

1. Resumo do que encontrou, em até uma página
2. Riscos e contradições
3. Decisões tomadas com as minhas respostas
4. Os documentos da seção 12 do `PROMPT-ARGOS.md` que vai escrever em `docs/`, com o conteúdo previsto de cada um
5. O que não conseguiu verificar

A minha aprovação deste plano autoriza **somente escrever os documentos em `docs/`**. Não autoriza código. Ao terminar os documentos, pare para a minha aprovação da Fase 0.
