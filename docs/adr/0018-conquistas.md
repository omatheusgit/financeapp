# ADR-0018: Conquistas só por quitar, guardar e cumprir

- **Status:** aceita
- **Data:** 2026-12-27T14:35-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `pkg/finance/achievements`, telas de conquistas

## Contexto

Comemorar pode incentivar o que o app quer evitar: comprar, gastar ou lançar por lançar.

## Decisão

Conquistas existem só por terminar de pagar, guardar dinheiro e cumprir compromissos. Nada premia gastar, comprar ou volume de lançamentos. Compra quitada é um registro e não entra no total de conquistas. Não há pontos, níveis nem itens bloqueados.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Pontos e níveis | Premiam uso e volume, não o resultado |
| Contar compras quitadas | Comprar parcelado viraria caminho para ganhar conquista |
| Itens bloqueados | Pressionam a cumprir o que talvez não sirva à pessoa |

## Consequências

O total cresce devagar e só com fatos que o app consegue conferir. Cada conquista nova precisa caber nesta regra. Regras em `docs/domain/achievements.md`.
