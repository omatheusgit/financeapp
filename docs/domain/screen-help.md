# Ajuda das telas: "i" e tutorial

> Texto do "i" e passo do tutorial de cada tela ou função nova. Leia ao criar ou mudar uma.
> Atualizado 2026-12-31 · issues #418 a #422 · atualize o tutorial no mesmo PR da função

Toda tela ou função nova traz o "i" (o que é, como funciona, a regra que confunde) e um passo do tutorial guiado, no computador e no celular. No mesmo PR ou em outro com issue própria.

## O "i" no código

Componente único: `ExplainTip` (`src/components/desktop` e `src/components/mobile`), com `title` e `text` já traduzidos (textos gerais em `explain.*` nos locales). Regras de uso em `docs/design/ux-vida.md`.

**Computador (ADR-0019):** o "i" da tela fica na barra do topo (`ScreenHelp.vue`) e o de cada bloco do Início no título do bloco. Os textos são escolhidos em `src/lib/screen_help.ts` (rota ou tipo de bloco). Tela ou bloco novo: uma linha lá e o texto nos dois locales.

**"i" de um número dentro da tela:** Contas a pagar ("Falta pagar no mês" e faturas), Caixinhas ("Quando posso sacar?").

**Celular:** o "i" fica na barra do topo, ao lado do título (`components/mobile/ScreenHelp.vue`, `<screen-help path="...">`), e o de cada bloco do Início no título do bloco (`overview/widgets/WidgetHelp.vue`). Os textos saem do mesmo `src/lib/screen_help.ts` (`MOBILE_SCREEN_HELP`, rotas do celular); o teste falha se uma tela ou bloco ficar sem. Bloco de lista com o título escondido pelo usuário fica sem "i".

No celular, o Menu e suas telas Organizar, Aplicativo e Você também têm o seu (ADR-0022). "Guardar" (lista única de metas e caixinhas) e Conquistas (#473) têm nos dois.

## O tutorial no código

Passos por tela em `TOUR_PAGES` (`src/lib/tour.ts`), desenho em `components/common/GuidedTour.vue`, resposta, modo e telas já explicadas no servidor (`pkg/finance/tour`).

Passo de uma função nova: acrescente à tela dela em `TOUR_PAGES` (tela nova: uma entrada com `key`, `title`, `path`), o mesmo valor em `data-tour` no elemento, o texto em `tour.step.*` nos dois locales e, se mudar o número de telas, o `e2e`. Aponte para algo que exista com a conta vazia (botão do topo ou texto fixo da tela); passo sem alvo é pulado. `TOUR_VERSION` sobe só quando o tutorial muda muito.

- Computador (#475): todas as telas do menu, com as abas, e Configurações.
- Celular: 18 telas, do Início ao Menu (#476), com Guardar numa só (#488), como no computador (#489). Prefira apontar para algo pequeno: lista que cresce com o uso deixa o cartão sem lugar.

## Caixinhas (no cartão de "Guardar")

- i: já no código, ao lado de "Dá para sacar hoje" (`ExplainTip.vue` em `components/desktop` e `components/mobile`; texto em `getWithdrawalHelp`, `src/lib/finance/savings.ts`).
- Tutorial: sem passo próprio (com a conta vazia não há cartão); a tela Guardar explica a caixinha.

## Guardar (finance/goals)

- i: na barra do topo (`explain.screen.save`); nas caixinhas, o "i" de "Dá para sacar hoje" continua no cartão. O "i" e o passo dizem a regra: o dinheiro sai da conta escolhida e volta ao retirar ou excluir (ADR-0029). O "i" também explica a reserva de emergência: meses cobertos, sinal verde aos 6, completa aos 12 e onde conferir o custo por mês (ADR-0041).
- Tutorial: tela própria em `TOUR_PAGES`, no computador e no celular, aponta "Novo" (`tour.step.savePage`).

## Conquistas (finance/achievements)

- i: barra do topo, no computador e no celular (`explain.screen.achievements`).
- Tutorial: tela própria em `TOUR_PAGES`, no computador e no celular (`tour.step.achievements`); no celular aponta o topo da lista, ou o quadro vazio.

## Relatórios: Monte o seu (computador e celular)

- i: no título do bloco (`explain.reportBuilder`): média por dia do calendário, sem hoje; cartão no dia da compra.
- Tutorial: segundo passo da tela Relatórios, aponta o título do bloco (`data-tour="report-builder"`, `tour.step.reportBuilder`).

## Relatórios: Pessoal, Empresa ou Tudo junto

- i: o da tela (`explain.screen.reports`). Só aparece com conta da empresa marcada (ADR-0034).
- Tutorial: passo da tela Relatórios que aponta a escolha (`data-tour="report-scope"`, `tour.step.reportScope`); é pulado sem conta da empresa.

## Patrimônio: disponível e preso (#624)

- i: ao lado de "Preso ou oscila" (`explain.netWorthSplit`, em `NetWorthSplit.vue`), onde o total aparece: Patrimônio, Saldos e o bloco do Início no celular. Só aparece com dinheiro preso.
- Tutorial: sem passo próprio (com a conta vazia não há o que apontar); o passo do Patrimônio fala dele.

## Aviso de vencimento de investimento (#628)

- i: no cartão do Início, no computador e no celular (`explain.investmentMaturity`).
- Tutorial: sem passo próprio (o cartão só existe perto do vencimento).

## Investimentos (finance/investments, #625)

- i: barra do topo (`explain.screen.investments`) e, ao lado de "Quando o dinheiro sai", o de "Disponível" e "Preso ou oscila" (`investments.lockedHelp`).
- "i" por tipo (#627): no escolher o tipo, no formulário e no detalhe (`investments.typeTip.*`): como o tipo funciona, sem conselho. Sem "Explicar esta tela", porque cobre a tela.
- Aba "Mercado" (#629): "i" no topo (`explain.screen.investmentsMarket`) e outro em "Compare uma oferta" (`market.compareHelp`).
- Tutorial: tela própria em `TOUR_PAGES`, depois de Guardar: as abas (`tour.step.investmentViews`, que cita "Mercado") e "Anotar" (`tour.step.newInvestment`). As taxas têm `data-tour="market-rates"`.
- "Evolução em 12 meses" e "Rendimento comparado" (#666, computador e celular): "i" em cada cartão (`investments.evolution.help` e `compareHelp`) e passo `tour.step.investmentEvolution` (`data-tour="investment-evolution"`), pulado sem conta contada.
- Aba "Proventos" (#665, computador e celular): "i" no topo (`explain.screen.investmentsDividends`) e passo `tour.step.dividends`, que aponta a aba (`data-tour="dividends-tab"`).
- Celular (#626): "i" na barra do topo (mesmo texto) e o de "Quando o dinheiro sai" no cartão. O "+" da barra tem `data-tour="new"`. O tutorial tem os mesmos passos. A aba "Mercado" (#629) tem os dois "i" do computador.

## Fiado (finance/third-party)

- i: na barra do topo, com o título "Fiado - agiotagem" (`explain.screen.fiado`). Diz o que confunde: emprestado não é gasto nem renda; juros e venda fiado são renda; nada entra no "Quanto sobra" nem no patrimônio.
- Tutorial: no computador e no celular aponta "Novo" (`tour.step.fiado`).
- Lembrete no Início: "i" no cartão (`explain.fiadoReminder`). Sem passo do tutorial: com a conta vazia não há cartão.
- "É fiado" nos formulários de gasto e de compra parcelada: sem "i" nem passo próprio (ADR-0039: nada além da chave e do nome, com a dica embaixo); o "i" e o passo do Fiado falam dela.
