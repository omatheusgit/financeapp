# ADR-0035: Lançamento pede só o dia

- **Status:** aceita
- **Data:** 2026-12-29T03:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `src/lib/entry_date.ts`, formulários e lista de movimentações

## Contexto

Matheus lança no domingo os gastos da semana. Saber o dia basta; a hora só atrapalha.

## Decisão

O lançamento pede só a data. A hora continua no banco e na API, escondida: hoje grava a hora atual; outro dia grava 12:00:01, o que não fica antes de um saldo inicial (meio-dia) do mesmo dia. "Salvar e Novo" mantém a data escolhida.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Tirar a hora do banco e da API | Quebraria a ordem do servidor e o lançamento por MCP |
| Manter o relógio no dia escolhido | No dia do saldo inicial, o servidor podia recusar |

## Consequências

Lançamentos do mesmo dia passado ficam na ordem em que foram digitados. Importação mantém a hora do arquivo.
