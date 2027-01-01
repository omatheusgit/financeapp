# ADR-0048: Provento em dinheiro é receita

- **Status:** aceita
- **Data:** 2027-01-01T20:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** time (agente), no desenho da issue #665
- **Substitui:** nenhuma (completa a 0041 e a 0047)
- **Afeta:** `pkg/finance/investments`

## Contexto

O dono quer anotar proventos recebidos e esperados, inclusive de meses passados. Somar pela alteração de saldo poria o dinheiro antes da data e impediria lançar entradas mais antigas na conta.

## Decisão

1. Rendimento ou perda no **valor** de um investimento continua fora de receita e despesa. Provento **pago em dinheiro** numa conta do app é receita nela, na data do provento, na categoria "Rendimentos" (a do rendimento da caixinha).
2. Provento esperado, ou pago fora do app, não move dinheiro.
3. Investido e valor do investimento não mudam. Investimento não pode ser destino. Caixinha pode: o provento é um depósito do dia.
4. Excluir o provento exclui o lançamento, mesmo que editado à mão.
5. Na comparação com CDI e IPCA, provento recebido é dinheiro retirado no dia dele, sem reduzir o investido.
6. Excluir o investimento mantém os recebidos e apaga os esperados.

## Consequências

- Proventos entram nos relatórios de receita e na média da projeção.
- Conta com saldo inicial posterior à data do provento recusa o lançamento, como qualquer outro.
- Editar o lançamento à mão não muda o que o módulo mostra como provento.
