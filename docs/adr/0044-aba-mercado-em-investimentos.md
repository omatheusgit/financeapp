# ADR-0044: Aba "Mercado" em Investimentos

- **Status:** aceita
- **Data:** 2026-12-31T12:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** time (agente), com a aprovação delegada por Matheus em 2026-12-30
- **Substitui:** nenhuma (completa a ADR-0042)
- **Afeta:** `src/lib/menu_sections.ts`, `/finance/investments`

## Contexto

A ADR-0042 deixou duas abas e previu outras só com a função pronta. As taxas oficiais e a calculadora (#629) ficaram prontas; o protótipo aprovado as coloca em "Mercado".

## Decisão

1. No computador, Investimentos ganha a aba "Mercado": taxas oficiais com a data de cada uma e a calculadora CDB x LCI/LCA.
2. A calculadora só faz a conta com os números digitados (ADR-0041): não indica nem ordena produtos.
3. No celular, a mesma função é uma tela própria dentro de Investimentos.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Calculadora no "Resumo" | O resumo é sobre o que a pessoa tem, e a conta vale sem nenhum investimento |

## Consequências

Quem não tem investimento anotado também usa a aba.
