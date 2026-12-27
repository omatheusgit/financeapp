# Ajuda das telas: "i" e tutorial

> Texto do "i" e passo do tutorial de cada tela ou função nova. Leia ao criar ou mudar uma.
> Atualizado 2026-12-27 · issues #418 a #422 · atualize o tutorial no mesmo PR da função

Toda tela ou função nova traz o "i" (o que é, como funciona, a regra que confunde) e um passo do tutorial guiado, no computador e no celular. No mesmo PR ou em outro com issue própria.

## O "i" no código

Componente único: `ExplainTip` (`src/components/desktop` e `src/components/mobile`), com `title` e `text` já traduzidos (textos gerais em `explain.*` nos locales). Regras de uso em `docs/design/ux-vida.md`.

**Computador (ADR-0019):** o "i" da tela fica na barra do topo (`ScreenHelp.vue`) e o de cada bloco do Início no título do bloco. Os textos são escolhidos em `src/lib/screen_help.ts` (rota ou tipo de bloco). Tela ou bloco novo: uma linha lá e o texto nos dois locales.

**"i" de um número dentro da tela:** Contas a pagar ("Falta pagar no mês" e faturas), Caixinhas ("Quando posso sacar?").

**Celular:** "Quanto sobra no mês", Contas a pagar, Limites, Metas e Caixinhas; o resto entra com o menu novo.

## O tutorial no código

Passos em `TOUR_STEPS` (`src/lib/tour.ts`), tela em `components/common/GuidedTour.vue`, resposta guardada no servidor (`pkg/finance/tour`). Vale no computador e no celular.

Passo de uma função nova: uma entrada em `TOUR_STEPS`, o mesmo valor em `data-tour` no elemento, o texto em `tour.step.*` nos dois locales e, se o teste conta os passos, o `e2e`. O tutorial só aponta para o Início e a navegação; função que mora dentro de outra tela entra no texto do passo do menu. Passo cujo alvo não está na tela é pulado. `TOUR_VERSION` sobe só quando o tutorial muda muito.

| Passo | Computador | Celular |
|---|---|---|
| 1 | bloco "Quanto sobra no mês" | o mesmo bloco |
| 2 | botão "Adicionar gasto" do Início | "+" da barra |
| 3 | menu Movimentações | aba Movimentações |
| 4 | menu Contas a pagar | aba Planejar |
| 5 | menu Limites e Metas e caixinhas | aba Mais |

## Caixinhas (finance/savings)

- i: já no código, ao lado de "Dá para sacar hoje" (`ExplainTip.vue` em `components/desktop` e `components/mobile`; texto em `getWithdrawalHelp`, `src/lib/finance/savings.ts`).
- Tutorial: aponta a linha "Dá para sacar hoje" e diz: "Aqui está quanto sai hoje, já sem IOF e IR estimados. Informe em Editar quando o dinheiro pode sair."
