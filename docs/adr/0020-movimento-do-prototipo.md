# ADR-0020: Movimento do computador nos tempos do protótipo

- **Status:** substituída por ADR-0022
- **Data:** 2026-12-27T18:15-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** em parte a ADR-0015 (limite de 400 ms no computador)
- **Afeta:** `src/` (computador)

## Contexto

O dono não percebia no computador os efeitos que aprovou no protótipo. O app usava metade dos tempos e das distâncias (240 ms, 30 ms, 14 px), e o Início só se montava uma vez por abertura.

## Decisão

No computador valem os tempos do protótipo: blocos sobem 28 px em 500 ms, com 80 ms entre eles; barras crescem em 900 ms; abas deslizam em 380 ms. O Início se monta de novo sempre que é aberto pelo menu. A tela continua tocável desde o primeiro quadro e "reduzir movimento" continua desligando tudo.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Manter o limite de 400 ms | o dono não vê o efeito que aprovou |
| Uma opção de intensidade | mais uma escolha na tela sem pedido |

## Consequências

A entrada completa leva até cerca de 0,9 s. O celular segue a ADR-0015 até nova decisão.
