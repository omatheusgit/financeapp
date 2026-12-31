# ADR-0022: Menu do celular e direção do "Guardar"

- **Status:** aceita; o Menu do celular ganhou "Investimentos" (ADR-0043)
- **Data:** 2026-12-27T12:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** a parte de celular da ADR-0016 (menus) e as seções 8.1 e 8.2 de `docs/design/direcao-visual.md`
- **Afeta:** `src/`

## Contexto

No celular, "Planejar" e "Mais" dividiam os destinos, com nomes e desenho diferentes do computador. O dono aprovou um protótipo clicável.

## Decisão

- Barra: Início, Movimentações, "+", Guardar, Menu.
- "Menu" reúne, a partir de toda tela com barra, o que o menu do computador tem e todos os ajustes: Bancos e cartões; Planejamento (Contas a pagar, Limites de gastos, Guardar); Análises (Relatórios); Configurações (Organizar, Aplicativo, Você); Fazer o tour e Sair. A tela de Planejar deixa de existir.
- "Guardar" (metas e caixinhas) é uma lista só.
- Direção aprovada para a issue #489: ao criar uma meta, poder criar ou escolher uma caixinha no mesmo formulário; meta ligada mostra o saldo da caixinha como progresso, sem contar o dinheiro duas vezes. Revisa a ADR-0007, em ADR própria.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Metas e Caixinhas na barra, Menu no topo | Menu longe do polegar e disputando o topo |
| Manter Planejar e Mais | "Planejar" não diz o que há dentro |

## Consequências

Cada destino fica a dois toques. Removido sem nova decisão: qualquer item do Menu.

**Nota (2026-12-28, protótipo v3 aprovado):** o computador também ganhou a tela única: o item do menu "Metas e caixinhas" virou "Guardar", com a aba Conquistas. `/finance/goals` e `/finance/savings` continuam abrindo.
