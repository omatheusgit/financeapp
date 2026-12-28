# Ajuda das telas: "i" e tutorial

> Texto do "i" e passo do tutorial de cada tela ou função nova. Leia ao criar ou mudar uma.
> Atualizado 2026-12-27 · issues #418 a #422 · atualize o tutorial no mesmo PR da função

Toda tela ou função nova traz o "i" (o que é, como funciona, a regra que confunde) e um passo do tutorial guiado, no computador e no celular. No mesmo PR ou em outro com issue própria.

## O "i" no código

Componente único: `ExplainTip` (`src/components/desktop` e `src/components/mobile`), com `title` e `text` já traduzidos (textos gerais em `explain.*` nos locales). Regras de uso em `docs/design/ux-vida.md`.

**Computador (ADR-0019):** o "i" da tela fica na barra do topo (`ScreenHelp.vue`) e o de cada bloco do Início no título do bloco. Os textos são escolhidos em `src/lib/screen_help.ts` (rota ou tipo de bloco). Tela ou bloco novo: uma linha lá e o texto nos dois locales.

**"i" de um número dentro da tela:** Contas a pagar ("Falta pagar no mês" e faturas), Caixinhas ("Quando posso sacar?").

**Celular:** o "i" fica na barra do topo, ao lado do título (`components/mobile/ScreenHelp.vue`, `<screen-help path="...">`), e o de cada bloco do Início no título do bloco (`overview/widgets/WidgetHelp.vue`). Os textos saem do mesmo `src/lib/screen_help.ts` (`MOBILE_SCREEN_HELP`, rotas do celular); o teste falha se uma tela ou bloco ficar sem. Bloco de lista com o título escondido pelo usuário fica sem "i".

"Guardar" (Metas e Caixinhas), o Menu e suas telas Organizar, Aplicativo e Você também têm o seu (ADR-0022). Conquistas também (#473).

## O tutorial no código

Passos por tela em `TOUR_PAGES` (`src/lib/tour.ts`), desenho em `components/common/GuidedTour.vue`, resposta, modo e telas já explicadas no servidor (`pkg/finance/tour`).

Passo de uma função nova: acrescente à tela dela em `TOUR_PAGES` (tela nova: uma entrada com `key`, `title`, `path`), o mesmo valor em `data-tour` no elemento, o texto em `tour.step.*` nos dois locales e, se mudar o número de telas, o `e2e`. Aponte para algo que exista com a conta vazia (botão do topo ou texto fixo da tela); passo sem alvo é pulado. `TOUR_VERSION` sobe só quando o tutorial muda muito.

- Computador (#475): todas as telas do menu, com as abas, e Configurações.
- Celular: 15 telas, do Início ao Menu (#476). Faltam as de Guardar (Metas e Caixinhas), que ganham passos quando a tela for refeita, e Conquistas, quando existir no celular. Prefira apontar para algo pequeno: lista que cresce com o uso deixa o cartão sem lugar.

## Caixinhas (finance/savings)

- i: já no código, ao lado de "Dá para sacar hoje" (`ExplainTip.vue` em `components/desktop` e `components/mobile`; texto em `getWithdrawalHelp`, `src/lib/finance/savings.ts`).
- Tutorial: aponta a linha "Dá para sacar hoje" e diz: "Aqui está quanto sai hoje, já sem IOF e IR estimados. Informe em Editar quando o dinheiro pode sair."

## Conquistas (finance/achievements)

- i: barra do topo, no computador e no celular (`explain.screen.achievements`).
- Tutorial: no computador, tela própria em `TOUR_PAGES`. No celular, até o #476, o passo do botão Menu cita "conquistas" (`tour.step.menu`); o passo da tela apontará o topo da lista e reusará `tour.step.achievements`.
