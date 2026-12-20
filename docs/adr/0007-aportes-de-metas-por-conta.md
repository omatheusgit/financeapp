# ADR-0007: Aportes de metas por conta e parcelas ligadas a uma meta

- **Status:** proposta
- **Data:** 2026-12-20T12:00-03:00
- **Decidido por:** Claude, a partir do retorno do dono sobre a tela de metas
- **Substitui:** nenhuma
- **Afeta:** `pkg/finance/goals`, `pkg/finance/installments`, `pkg/finance/migrations`, telas de metas e parcelas

## Contexto

Em "Guardar dinheiro" a meta exigia escolher uma movimentação já lançada. O dono quer dizer só quanto e em qual conta o dinheiro está (cofrinho, conta corrente, poupança). Uma compra parcelada também deve poder pertencer a uma meta: cada parcela lançada aumenta a meta.

## Decisão

1. `finance_goal_contribution` ganha `account_id` (0 = nenhuma). `transaction_id` pode ser 0 para um aporte só de conta.
2. O índice único `(uid, transaction_id)` vira parcial (`WHERE transaction_id > 0`): uma movimentação continua contando para uma meta só, e vários aportes de conta convivem. Isso exige apagar e recriar o índice, por isso a migração cita esta ADR (`allow-destructive`). A seção Down recria o índice antigo e apaga os aportes sem movimentação.
3. Sem movimentação, o aporte exige conta, valor diferente de zero e dentro do limite. Retirada pode ir para uma conta ou ligar uma movimentação já lançada.
4. `finance_installment_plan.goal_id` (já existente) passa a ser usado. O gerador de parcelas, depois de criar e ligar a movimentação de cada parcela, soma o valor da parcela à meta. Se a meta foi arquivada ou apagada, a parcela é criada mesmo assim e o erro vai para `Result.Errors`.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Manter o índice total e usar um id falso por aporte de conta | Mistura ids de movimentações com ids inventados. |
| Falhar a parcela quando a meta não aceita aporte | A despesa real aconteceu; o dinheiro não pode deixar de ser lançado por causa da meta. |

## Consequências

- Reexecutar a geração não conta duas vezes: a parcela é única por (plano, número) e o aporte é único por movimentação.
- Parcelas geradas antes de ligar o plano a uma meta não entram na meta (sem retroativo).
