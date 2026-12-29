# ADR-0036: Vale-refeição/alimentação é um tipo de conta à parte

- **Status:** aceita
- **Data:** 2026-12-29T02:19-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus ("Sim", com o nome Vale-refeição/alimentação ou VR/VA)
- **Substitui:** nenhuma
- **Afeta:** tipos de conta, "Quanto sobra", patrimônio, metas, categorias de entrada

## Contexto

O vale é pré-pago e só compra comida. Como "Conta Virtual", um vale de R$ 600 parecia R$ 600 livres. Cartão de crédito geraria fatura e dívida.

## Decisão

1. Um só tipo de conta para refeição e alimentação (categoria 11): "Vale-refeição/alimentação", "VR/VA" onde faltar espaço.
2. A recarga é uma entrada (categoria "VR/VA") e cada compra é uma saída.
3. Fora do "Quanto sobra", da projeção, do patrimônio e dos lugares de uma meta.
4. Dentro dos limites e dos relatórios de entradas e saídas: o gasto é real.

## Consequências

- Gastar no vale consome o limite de alimentação sem mexer no "Quanto sobra".
- Sem bandeira, operadora ou data de recarga; a recarga pode ser uma entrada programada.
