# ADR-0023: Meta diz onde está o dinheiro e pode ter uma caixinha só sua

- **Status:** aceita
- **Data:** 2026-12-27T12:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus ("aprovar e descontar", protótipo v3)
- **Substitui:** nenhuma (revisa a ADR-0007; direção na ADR-0022)
- **Afeta:** `pkg/finance/{goals,forecast,savings,achievements}`, telas de metas e "Quanto sobra no mês"

## Contexto

Meta e caixinha eram separadas, o mesmo dinheiro aparecia duas vezes e o anotado para uma meta na conta corrente continuava como dinheiro livre.

## Decisão

1. A meta tem um lugar: caixinha (existente ou criada junto), conta corrente ou poupança, ou pendente (o primeiro depósito pergunta o lugar e se o dinheiro já está lá ou será transferido).
2. Uma meta sozinha numa caixinha inteira (`whole_jar`) mostra o valor da caixinha; aportes e parcelas ficam no histórico sem somar. Ao desligar, volta o anotado.
3. Várias metas no mesmo lugar valem o anotado em cada uma, sem repartir saldo. Se o saldo for menor que a soma, avisa quanto falta, não corta valores e não marca como alcançada.
4. Em caixinha, a meta só é alcançada quando o valor líquido chega ao alvo.
5. O anotado em contas que entram em "Quanto sobra no mês" é descontado como "Reservado para metas", no máximo o saldo da conta, e conta como guardado no mês (não sai duas vezes).
6. Excluir um lado não exclui o outro nem move dinheiro. Metas antigas mantêm o valor. Mesma moeda.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Ligar sozinho as metas antigas às caixinhas | Mudaria o valor que o dono já vê |
| Repartir o saldo entre as metas | O app inventaria quanto é de cada uma |

## Consequências

O número principal do app diminui para quem já anotou metas em conta. Concluir a meta libera a reserva e congela o valor (líquido, ou o informado).
