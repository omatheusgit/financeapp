# Runbook: carga e consistência

> **Atualizado:** 2026-12-23 · **Decisões em vigor:** ADR-0001, ADR-0002
> **Resumo:** usuários fictícios lançam, editam e apagam ao mesmo tempo; depois saldos, totais, limites, faturas, parcelas, contas fixas e metas são refeitos a partir da lista de lançamentos e comparados com o app.

## Rodar

```sh
npm run build && go build -o ezbookkeeping .
e2e/server.sh &                      # instância descartável na porta 18090, SQLite vazio
python3 scripts/load/load_test.py    # ~2 min; só biblioteca padrão
```

Opções: `--users` (8), `--ops` (150 por usuário), `--volume` (5000 lançamentos extras de um usuário), `--seed`. Só aceita `localhost`: nunca aponte para a instância com dados reais.

No GitHub: **Actions > Load test** (semanal e sob demanda), com 20.000 lançamentos no usuário pesado. Não faz parte do CI dos PRs.

## O que ele confere

- Saldo de cada conta e patrimônio iguais à soma dos lançamentos; nada some, volta ou duplica.
- Totais do mês, limites, faturas, parcelas (soma exata em centavos), contas fixas, metas, caixinha e viagem.
- Dois aparelhos no mesmo usuário: toque repetido paga, cria e apaga uma vez só.
- Um usuário não lê nem altera nada de outro.
- Apagar o lançamento de um pagamento desfaz o pagamento; "limpar todos os dados" não deixa resto.
- Nenhuma resposta HTTP 5xx. Os tempos saem em duas tabelas (sob carga e telas com muito volume); são informativos, não reprovam.

Exceção conhecida: dois aparelhos trocando o **tipo** do mesmo lançamento ao mesmo tempo podem receber "sistema ocupado" (503) em um deles, sem salvar nada.

## Quando falhar

Cada linha `FAIL` diz a regra e os dois valores. Repita com a mesma `--seed`; o log do servidor fica na pasta temporária criada por `e2e/server.sh`. Corrija o app, não a conferência.
