# ADR-0047: Evolução de 12 meses contra CDI e IPCA

- **Status:** aceita
- **Data:** 2027-01-01T15:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** time (agente), aprovação delegada por Matheus em 2026-12-30
- **Substitui:** nenhuma (completa a 0041)
- **Afeta:** `pkg/finance/investments` (#666)

## Contexto

O dono quer ver o patrimônio investido mês a mês, comparado com CDI e IPCA. Hoje o dinheiro dele está num CDB dentro de uma caixinha. O saldo passado da base inclui rendimentos anotados depois (#638).

## Decisão

1. Contam os investimentos e as caixinhas das classes reserva e renda fixa, na moeda padrão, sem contas da empresa, cada conta uma vez. O conjunto é o de hoje.
2. **Valor:** cada rendimento, perda, movimento de fora e reavaliação de cotas volta ao dia em que foi anotado. **Investido:** a regra do módulo (ADR-0046) e, nas caixinhas, os depósitos ainda abertos.
3. **CDI:** o mesmo dinheiro, nos mesmos dias, a 100% do CDI bruto, do dia da entrada até a véspera do ponto. Retirada sai pelo valor recebido e nunca deixa saldo negativo. Transferência entre contas contadas se anula.
4. **IPCA:** correção por mês inteiro depois do mês da entrada; o mês corrente não conta. Só o mês recém-encerrado pode faltar (ainda não publicado): o ponto fica corrigido até o anterior e marcado como parcial.
5. Sem histórico para calcular, o número é nulo e marcado. Operação de cotas anterior a esta versão não tem a reavaliação gravada: o valor antes dela é nulo.
6. Só contas: nada ranqueia nem recomenda.

## Consequências

- O que foi anotado só com o valor de hoje não aparece antes desse dia.
- Rendimento aparece no mês em que o valor foi confirmado, não espalhado.
- O histórico de taxas começa 5 anos antes da primeira busca; dinheiro mais antigo fica sem comparação.
