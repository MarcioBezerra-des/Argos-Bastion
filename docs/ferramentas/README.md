# Ferramentas do Argos

O que cada ferramenta faz, por que foi escolhida e como operar no dia a dia. Escrito para quem não conhece a ferramenta. Os detalhes técnicos de instalação ficam em `docs/05-infraestrutura.md`.

| Ferramenta | Para que serve no Argos | Guia |
|---|---|---|
| OpenBao | Cofre de senhas e segredos das empresas (credenciais de equipamentos, chaves de API) | [openbao.md](openbao.md) |
| PostgreSQL | Banco de dados, com isolamento entre empresas | [postgresql.md](postgresql.md) |
| Go | Linguagem do servidor Argos | — |
| GitHub Actions | Roda build, testes, lint e verificações de segurança a cada envio ao GitHub | — |
| gitleaks | Procura senhas e chaves esquecidas no código e no histórico do git | — |
| golangci-lint | Aponta erros e práticas inseguras no código Go | — |
| govulncheck | Avisa quando uma biblioteca usada tem falha de segurança conhecida | — |

Novas ferramentas ganham um guia aqui quando entram no projeto.
