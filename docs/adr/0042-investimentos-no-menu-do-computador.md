# ADR-0042: Investimentos no menu do computador

- **Status:** aceita
- **Data:** 2026-12-31T12:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** time (agente), com a aprovação delegada por Matheus em 2026-12-30
- **Substitui:** nenhuma
- **Afeta:** `src/lib/menu_sections.ts`, menu do computador, `/finance/investments`

## Contexto

O módulo de investimentos (ADR-0041) ganha telas no computador (#625). O menu só muda com decisão do dono. Sobre o protótipo, com item próprio no menu, Matheus disse que achou que ficou bom e deixou a decisão final com o time.

## Decisão

1. "Investimentos" é um item do menu do computador, no grupo Planejamento, logo depois de "Guardar".
2. Duas abas: "Resumo" e "Carteira". Outras abas só com a função pronta.
3. No celular, o caminho é decidido nas telas da #626.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Aba dentro de "Guardar" | O protótipo aprovado separa o que se guarda do que se investe |

## Consequências

"Guardar" não muda.
