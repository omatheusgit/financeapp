# ADR-0032: Assistente livre e arrastável também no computador

- **Status:** aceita
- **Data:** 2026-12-29T01:20-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** ADR-0024, só o "no computador nada muda"
- **Afeta:** `src/components/common/FinanceCompanion.vue`

## Contexto

A faixa da cor do fundo que o ADR-0024 tirou do celular continuava no pé da janela no computador, e o dono pediu a correção.

## Decisão

Não há faixa em nenhuma plataforma. No computador o assistente também é arrastado para qualquer lugar da janela e fica onde for solto. Ele começa no canto inferior direito.

As reações sorteadas continuam só no celular.
