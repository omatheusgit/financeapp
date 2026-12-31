# ADR-0043: Investimentos no menu do celular

- **Status:** aceita
- **Data:** 2026-12-31T12:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** time (agente), com a aprovação delegada por Matheus em 2026-12-30
- **Substitui:** nenhuma (completa o item 3 do ADR-0042)
- **Afeta:** `src/lib/menu_sections.ts`, Menu do celular, `/finance/investments`

## Contexto

O ADR-0042 deixou o caminho do celular para a #626. A barra de baixo e o Menu do celular são decisão do dono (ADR-0022).

## Decisão

1. A barra de baixo não muda.
2. "Investimentos" é uma linha do Menu, no grupo Planejamento, logo depois de "Guardar".
3. A tela tem as mesmas duas abas do computador: "Resumo" e "Carteira".

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Item na barra de baixo | A barra está definida pelo ADR-0022 |
| Atalho dentro de "Guardar" | O protótipo aprovado separa o que se guarda do que se investe |

## Consequências

O Menu ganha uma linha. "Guardar" não muda.
