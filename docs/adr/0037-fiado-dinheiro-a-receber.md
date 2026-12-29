# ADR-0037: Fiado, o dinheiro que devem ao usuário

- **Status:** aceita
- **Data:** 2026-12-29T18:11-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `pkg/finance/loans`, parcelas, "De terceiros"

## Contexto

A etiqueta "De terceiros" só separava o gasto: não dizia quem deve, quando cobrar nem quanto já voltou.

## Decisão

1. Cada fiado fica na lista até ser recebido por inteiro. Aceita pagamento parcial e parcelas próprias, independentes das do cartão.
2. Juros são simples, nunca compostos, e podem ser somados a qualquer momento. O app só calcula: sem aviso nem bloqueio legal.
3. Dinheiro emprestado sai como gasto "De terceiros" e o principal volta como entrada "De terceiros": não é gasto nem renda. O principal é quitado primeiro; os juros são renda.
4. Venda a receber não lança nada ao criar; cada pagamento é renda.
5. Desistir ("calote"): se o dinheiro saiu de uma conta, o principal não recebido vira gasto do mês, sem mudar saldos. Juros não recebidos somem.
6. Apagar o registro nunca apaga lançamentos.
7. O que devem não entra no "Quanto sobra" nem no patrimônio.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Só a etiqueta na entrada e na saída | O dono achou fraco: não há lembrete nem acompanhamento |

## Consequências

- Compra parcelada no cartão ligada a um fiado marca também as parcelas futuras.
- O lançamento ligado fica inteiro fora dos gastos, mesmo se o principal for menor que ele.
