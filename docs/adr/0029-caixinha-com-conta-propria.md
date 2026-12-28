# ADR-0029: Caixinha tem conta própria, ligada à conta de origem

- **Status:** aceita
- **Data:** 2026-12-28T03:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus (teste das caixinhas); detalhes pelos analistas de produto, UX e financeiro
- **Substitui:** nenhuma (revisa o item 6 da ADR-0023 para a caixinha com conta de origem)
- **Afeta:** `pkg/finance/{savings,goals,forecast}`, categorias de conta, "Guardar", Contas

## Contexto

A caixinha era uma conta comum com rendimento por cima. Criar "tomava" o saldo todo, excluir não dizia para onde ia o dinheiro e Contas não separava o que era caixinha.

## Decisão

1. Criar uma caixinha cria a conta dela, na classe nova "Caixinhas" (categoria 10), e o valor sai da conta escolhida por uma transferência. Não existe "manter junto": para isso há a meta na própria conta.
2. A caixinha guarda a conta de origem. Adicionar e Retirar já vêm com ela. Dinheiro que já estava guardado fora do app entra como saldo inicial, sem origem.
3. Excluir devolve o saldo lançado à origem e oculta a conta esvaziada (o histórico fica). Sem origem, o app pergunta: deixar na conta ou transferir. Rendimento estimado, IOF e IR não viram lançamento.
4. Contas de poupança, investimento e CDB podem virar caixinha e passam para a classe "Caixinhas". Conta corrente não.
5. Caixinhas antigas não mudam de saldo nem de classe sozinhas.

## Consequências

- Transferência não é gasto nem entrada. "Quanto sobra" cai quando o dinheiro é separado.
- A categoria de conta é da base ezBookkeeping: `pkg/models/account.go`, `pkg/api/accounts.go`, `src/core/account.ts`.
