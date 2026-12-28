# ADR-0024: Assistente livre e arrastável no celular

- **Status:** aceita
- **Data:** 2026-12-28T00:05-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** ADR-0014, só o "não cobrir nada" no celular
- **Afeta:** `src/components/common/FinanceCompanion.vue`, `src/lib/companion.ts`

## Contexto

No celular o assistente tinha um corredor próprio, uma faixa da cor do fundo acima da barra. No uso real ela aparecia como uma tarja tampando a tela.

## Decisão

No celular não há faixa. O assistente fica solto por cima da tela, pode ser arrastado para qualquer lugar entre o topo e a barra, fica onde for solto e o lugar é lembrado no aparelho. Por isso ele pode ficar sobre o conteúdo: a pessoa o move ou guarda. Ele não fica sobre a barra nem sobre o "+", e some ao rolar, digitar ou abrir folha.

No computador nada muda. O resto do ADR-0014 continua valendo.
