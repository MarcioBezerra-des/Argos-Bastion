# ADR 0005: mapa hospedado no próprio servidor

- Status: aceita
- Data: 2026-12-19

## Contexto

O componente de mapa sugerido (mapcn) busca o estilo padrão nos servidores da CARTO, que exigem chave e limitam o uso comercial gratuito. O PROMPT proíbe recursos externos não aprovados e exige CSP restrita.

## Decisão

Usar MapLibre com tiles em PMTiles (Protomaps), servidos pelo próprio Argos. Fontes e sprites do mapa ficam no projeto.

## Consequências

- Nenhuma chamada externa e compatível com a CSP.
- O arquivo de tiles da região ocupa disco e precisa ser atualizado periodicamente.
- Confirmar a licença dos dados (OpenStreetMap, ODbL, com atribuição) na Tarefa 01.
