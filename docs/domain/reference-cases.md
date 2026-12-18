# Casos de referência do MVP

> **Atualizado:** 2026-12-18 · Fonte: plano aprovado, seção 10 ("Verificação do MVP") · Issue #81
> Mudar este arquivo ou `testdata/finance/` muda o que é "correto": só o dono revisa e faz o merge.

Cada caso roda em `pkg/finance/referencecases` contra uma instância real da base (ezBookkeeping) num SQLite temporário, com as migrações financeiras aplicadas e os módulos ligados como em produção. Nada é simulado: lançamentos, saldos, estatísticas e faturas passam pelos mesmos serviços que a tela usa. Todos os dados são fictícios.

```
go test ./pkg/finance/referencecases/
```

| # | Caso (plano) | Resultado esperado | Teste | Situação |
|---|---|---|---|---|
| 1 | Parcela 10 de 18 | O mês seguinte cria só a 11, mesmo rodando a tarefa duas vezes | `TestCase01InstallmentTenOfEighteenCreatesOnlyEleven` | coberto |
| 2 | Compra antes e depois do fechamento | Cai na fatura certa | `TestCase02PurchaseBeforeAndAfterClosingLandsInTheRightStatement` | coberto |
| 3 | Pagar fatura | Saldo cai; total de gastos não muda | `TestCase03PayingTheStatementMovesBalanceNotSpending` | coberto |
| 4 | Salário pulado em um mês | Volta normalmente no seguinte | `TestCase04SkippedSalaryComesBackNextMonth` | coberto |
| 5 | Gasto retroativo | Aparece no mês certo e corrige o saldo | `TestCase05RetroactiveExpenseLandsInItsMonth` | coberto |
| 6 | Limite de R$ 500, gasto de R$ 450 | Mostra 90% usado | `TestCase06LimitOf500With450SpentShows90Percent` | coberto |
| 7 | Usuário Pessoal busca dado da Empresa | Negado | `TestCase07OneUserCannotReadAnotherUsersData` | coberto (ver nota) |
| 8 | Atualização com defeito | Volta à versão anterior com os dados intactos | `scripts/update/test_update.sh` (PR #120, issue #80) | aguardando o PR #120 |
| 9 | Restauração do backup | Mesmos totais em um banco vazio | `TestCase09RestoreGivesTheSameTotalsOnAnEmptyDatabase` | coberto |
| 10 | Um mês fictício na planilha e no sistema | Mesmos totais por categoria, cartão e mês | `TestCase10FictitiousMonthMatchesTheSpreadsheet` | coberto |

## Detalhes

1. Geladeira de R$ 3.600,00 em 18x com 10 já pagas antes do app. A tarefa roda duas vezes em 15/01/2027: a primeira cria a 11ª (R$ 200,00), a segunda não cria nada. Janeiro mostra R$ 200,00 de gasto e o progresso fica 11 de 18.
2. Cartão que fecha dia 3 e vence dia 10. Compra às 23h30 do dia 3 entra na fatura de janeiro; compra às 00h10 do dia 4 entra na de fevereiro; o primeiro minuto do período (04/12) também conta.
3. Compra de R$ 450,00 no cartão, paga pela conta corrente com "marcar como paga + criar transferência". A conta cai R$ 450,00, o cartão zera, os gastos de dezembro e janeiro não mudam, a fatura de janeiro continua R$ 450,00 e o pagamento não aparece como compra na fatura de fevereiro.
4. Salário fictício de R$ 4.000,00 todo dia 5, com fevereiro pulado. A tarefa agendada da base roda duas vezes por mês: janeiro e março recebem uma vez cada, fevereiro nada.
5. Gasto de 28/10 lançado depois de um gasto de dezembro: entra em outubro (total e categoria), novembro e dezembro não mudam, e o saldo da conta desconta os dois.
6. Limite de R$ 500,00 em Mercado; R$ 450,00 gastos em subcategorias de Mercado em dezembro, mais gastos em outra categoria e em janeiro que não podem contar. Status: 90%, faltam R$ 50,00.
7. **Nota:** não existe um usuário "Empresa". O dono lança as coisas do MEI no próprio login (ver `base-balances-and-users.md`). A regra que protege os dados é: um login nunca lê nem altera dado de outro. O teste cria dois usuários e tenta, com o segundo, ler, alterar ou apagar conta, lançamento, fatura, configuração de cartão, limite, meta, conta fixa e parcelamento do primeiro. Tudo é negado e o saldo do dono não muda. A separação Pessoal x Empresa dentro do mesmo login é feita por contas e categorias, não por permissão.
8. O teste de atualização com volta automática fica com o PR #120 (`scripts/update/test_update.sh`). Esta linha passa para "coberto" quando ele entrar na `main`.
9. O mês fictício do caso 10 é gravado num SQLite, salvo com `scripts/backup/backup.sh`, a pasta de dados é apagada e `scripts/backup/restore.sh` traz tudo de volta. O banco restaurado precisa bater com os mesmos totais da planilha. Precisa de `bash` e de `sqlite3` ou `python3`.
10. `testdata/finance/reference-month.json`: março de 2027 com dois cartões (fecha dia 3 e dia 25), conta corrente, salário, freela, pagamento de fatura e compras nos dias de fechamento. Os totais em `expected` foram somados à mão, como na planilha: gastos por categoria, por conta, faturas, receitas e saldos finais.

## Teste final (manual)

Um dia de uso real pelo iPhone, conferindo os saldos com os apps dos bancos. Não é automatizado.
