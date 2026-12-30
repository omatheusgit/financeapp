# ADR-0040: Módulo de investimentos e um só cálculo da reserva

- **Status:** aceita
- **Data:** 2026-12-30T12:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `pkg/finance/reserve`, `pkg/finance/investments` (futuro), "Guardar" e Conquistas

## Contexto

O dono quer investir depois de ter reserva de emergência e anotar o que comprar para contar no patrimônio. A análise e o protótipo foram aprovados por ele em 2026-12-30, condicionados à aprovação dos analistas. "Guardar" e Conquistas calculavam a reserva com regras diferentes.

## Decisão

1. Na v1 os investimentos são anotados à mão e contam no patrimônio. O app nunca ranqueia nem recomenda produtos.
2. Reserva: 6 meses é o sinal verde para começar a investir parte; 12 meses é a reserva completa (o dono é MEI). Os dois podem ser ajustados depois.
3. Um só cálculo no servidor (`pkg/finance/reserve`): caixinhas de reserva na moeda padrão, fora as da empresa e as de meta existente, só o que dá para sacar hoje (sem regra informada conta), líquido de IOF e IR; sem estimativa, o saldo anotado. Custo mensal: a média da projeção dos últimos 3 meses; "confirmado" com 3 meses fechados com gasto. Meses com uma casa, arredondados para baixo. Conquistas só com custo confirmado; as já dadas ficam.
4. Um investimento será uma conta de investimento da base mais dados em `pkg/finance/investments` (PRs seguintes). Caixinhas continuam caixinhas.
5. Os investimentos terão um assistente novo, o "Broto".

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Buscar e indicar os melhores produtos | Vira recomendação de investimento, sem fonte que o app garanta |
| Manter dois cálculos | A tela e a conquista mostravam números diferentes |
| Reserva como um tipo novo de caixinha | As caixinhas já têm a classe reserva |

## Consequências

A tela e a conquista dizem o mesmo número, que pode ser menor que o de antes. A meta de 12 meses, o ajuste pelo usuário e as telas ficam para a #621 e as seguintes.
