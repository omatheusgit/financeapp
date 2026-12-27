# ADR-0012: Tema claro e fontes

- **Status:** aceita
- **Data:** 2026-12-26T22:39-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `src/`

## Contexto

O visual herdado parecia corporativo. O dono aprovou um protótipo clicável, mais vivo, na proporção 50/30/20.

## Decisão

Creme e branco (50), azul (30), lima (20). Títulos e números grandes em **Fredoka**; texto em **Plus Jakarta Sans**. Cartões com cantos de 24 px, botões em pílula.

| Papel | Valor |
|---|---|
| Fundo / cartão | `#f6f4ee` / `#ffffff` |
| Texto | `#1b1a2e` |
| Azul (marca, links, barras, cartão "Quanto sobra") | `#2f4cc0` |
| Azul-marinho (apoio) | `#27306b` |
| Lima (ação principal e valor que sobra), texto sobre ela | `#d6f34c`, `#1b1a2e` |

## Proibido sem uma nova decisão do dono

- Trocar estas cores ou as fontes.
- Criar cor nova direto num componente.

Teste: `src/consts/__tests__/visual_decisions.test.ts`.
