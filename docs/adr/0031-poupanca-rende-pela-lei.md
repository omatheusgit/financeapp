# ADR-0031: Poupança rende pela regra da lei, sem perguntas

- **Status:** aceita
- **Data:** 2026-12-28T20:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus (pela lembrança dele, poupança não se escolhe rendimento)
- **Substitui:** nenhuma (completa a ADR-0006)
- **Afeta:** `pkg/finance/{rates,savings}`, formulários de caixinha e de meta

## Contexto

A tela pedia "como rende" numa caixinha de poupança e a estimativa usava 100% do CDI por dia útil, bem acima do que a poupança paga.

## Decisão

1. Caixinha do tipo poupança usa a série 195 do SGS do Banco Central (rentabilidade no mês de quem depositou após 04/05/2012: TR mais 0,5% ao mês, ou mais 70% da Selic quando ela está em até 8,5% ao ano; Lei 8.177/1991, art. 12, e Lei 12.703/2012).
2. O rendimento só entra no aniversário de cada depósito (dias 29 a 31 contam a partir do dia 1º seguinte). Não há rendimento por dia.
3. A tela não pergunta taxa nem resgate: mostra uma linha dizendo a regra.
4. O que a caixinha tinha gravado como % do CDI é ignorado, inclusive nas já criadas.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Calcular com TR e Selic no app | Refaz o que o Banco Central já publica pronto |
| Manter % do CDI como aproximação | Mostra dinheiro que o banco não paga |

## Consequências

A estimativa das caixinhas de poupança diminui. Depósitos retirados antes do aniversário não rendem. O cálculo segue cada depósito, não o menor saldo do mês da conta, e depósitos anteriores a 04/05/2012 não são tratados.
