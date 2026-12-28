# ADR-0030: Só guardar exige saldo

- **Status:** aceita
- **Data:** 2026-12-28T15:37-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus (escolha "Travar só ao guardar")
- **Substitui:** nenhuma
- **Afeta:** `pkg/finance/{savings,goals}`, lançamentos, telas de Guardar e Contas

## Contexto

Dava para depositar numa meta um valor que a conta de origem não tinha: criar a caixinha direto conferia o saldo, a meta não. Travar todo lançamento obrigaria a registrar a entrada antes do gasto.

## Decisão

1. Guardar (meta ou caixinha) exige conta de ativo com saldo. Cartão não é origem.
2. Caixinha nunca fica negativa: saída ou transferência acima do saldo lançado é recusada.
3. Gasto e transferência nas outras contas passam; conta de ativo negativa mostra "Saldo negativo, conferir". Não há tela de aprovação.
4. Ao faltar dinheiro, o app pergunta: informar o saldo de hoje, lançar uma entrada ou transferir.
5. "Conferir" da caixinha registra o que já aconteceu no banco e não é travado.

## Consequências

- O saldo usado é o lançado, sem o rendimento estimado: para tirar o rendimento, confira o valor antes.
- Importação, edição em lote e apagar uma entrada ainda podem deixar uma caixinha negativa.
