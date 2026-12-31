# ADR-0046: Cotas e preço médio em FII e ETF

- **Status:** aceita
- **Data:** 2026-12-31T12:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** time (agente), aprovação delegada por Matheus em 2026-12-30
- **Substitui:** nenhuma (completa a 0041)
- **Afeta:** `pkg/finance/investments` (#664)

## Contexto

A quantidade de cotas era só um número digitado. Ao vender, o "investido" caía pelo dinheiro recebido, então o preço médio mudava na venda.

## Decisão

1. Compra e venda de FII e ETF podem informar a quantidade. O valor é o total movido, taxas incluídas, e por isso elas entram no custo.
2. Venda usa o custo médio brasileiro: sai do investido a fração `vendidas / cotas` (arredondada meio para cima). O preço médio não muda; vender tudo zera investido e valor. O custo retirado fica gravado no evento.
3. Depois de compra ou venda com quantidade, o valor é `cotas restantes x preço da operação`. A diferença é ajuste de saldo, nunca receita ou despesa.
4. Sem quantidade, vale a regra anterior (o resgate tira primeiro o investido). Sacar todo o valor vende todas as cotas.
5. Posição com dinheiro e sem quantidade é "desconhecida": a operação só move dinheiro até o dono informar o total na edição.
6. A quantidade continua editável, para corrigir a posição sem mexer em dinheiro. Editar sem enviá-la mantém a atual.

## Consequências

- Transferência apagada na base devolve o custo ao investido, mas não as cotas: o dono corrige na edição.
- Operação com data antiga também define o valor pelo preço dela; o dono atualiza o valor em seguida se precisar.
