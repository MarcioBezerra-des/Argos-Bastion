# ADR 0003: Zabbix e Wazuh em modo misto

- Status: aceita
- Data: 2026-12-19

## Contexto

Alguns clientes têm Zabbix e Wazuh próprios. Para os outros, a consultoria pode manter instâncias centrais.

## Decisão

Cada conector Zabbix ou Wazuh tem `mode`:
- `local`: instância do cliente, acessada pelo coletor;
- `central`: instância da consultoria, com mapeamento explícito empresa-grupo de hosts.

A versão inicial suportada do Wazuh é a 4.14.x. A 5.0, lançada em 2026-12-15 e sem atualização direta, fica para depois.

## Consequências

- No modo central, o isolamento depende do mapeamento de grupos. Testes de isolamento cobrem esse caso.
- A instância central precisa ser dimensionada para a soma dos clientes atendidos.
