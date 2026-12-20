# ADR 0002: servidor na rede da consultoria e web somente local

- Status: aceita
- Data: 2026-12-19

## Contexto

O PROMPT diz que a web só funciona "pela rede local da empresa". Não estava definido se isso valia para a rede da consultoria, a de cada cliente ou ambas.

## Decisão

- O servidor central roda em VM VMware na **rede da consultoria**.
- A web só aceita as redes da consultoria. O bloqueio existe no firewall e no servidor.
- Técnicos fora da rede usam os aplicativos, pelo gateway com TLS mútuo e dispositivo aprovado.
- Os clientes recebem só o coletor, que abre conexão de saída com TLS mútuo. Nenhuma porta de entrada é aberta nos clientes.

## Consequências

- Superfície de ataque menor: só o gateway de apps e o hub de coletores ficam expostos.
- Usuários de clientes, quando existirem, também usam o app ou uma rede autorizada da consultoria.
- A disponibilidade depende do link e da energia da consultoria. Avaliar redundância e site de recuperação.
