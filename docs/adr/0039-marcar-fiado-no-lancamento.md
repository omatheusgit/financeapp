# ADR-0039: "É fiado" no próprio lançamento

- **Status:** aceita
- **Data:** 2026-12-30T12:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** formulários de gasto e de compra parcelada, no computador e no celular

## Contexto

Para anotar um fiado era preciso lançar o gasto e depois abrir "Fiado". O caso mais comum é a viagem ou o eletrodoméstico pago no cartão para outra pessoa.

## Decisão

1. Gasto novo e compra parcelada nova têm a chave "É fiado". Ligada, mostra só "Quem? (pode deixar em branco)" e a dica de que o resto se completa em Fiado.
2. O app salva o lançamento como sempre e depois cria o fiado ligado a ele, pelo valor todo.
3. Se o fiado falhar, o lançamento fica e não é refeito: a pessoa é avisada.
4. Sem conexão a chave não aparece.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Juros, parcelas e dia de cobrar no lançamento | O formulário de gasto deve continuar rápido |
| Guardar o fiado no aparelho quando offline | Risco de duplicar ou perder a ligação |

## Consequências

O nome e as condições são completados depois, no cartão do Fiado.
