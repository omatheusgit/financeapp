# ADR-0034: Relatórios com Pessoal, Empresa ou Tudo junto

- **Status:** aceita
- **Data:** 2026-12-29T02:30-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** em parte a ADR-0026 (a empresa fora vira o padrão, não a única visão)
- **Afeta:** `src/` (Relatórios, computador e celular)

## Contexto

Um gasto do dono pago pelo CNPJ (convênio médico) faz parte do custo de vida, mas a visão pessoal o esconde.

## Decisão

Com uma conta da empresa marcada, Relatórios oferece:

- **Pessoal** (abre sempre aqui): como na ADR-0026.
- **Empresa:** só as contas da empresa. O que foi transferido para contas pessoais (pró-labore, lucro) não é saída; aparece à parte, por categoria da transferência, com quanto ficou na empresa (no mês e no bloco Empresa).
- **Tudo junto:** os dois somados. Transferências entre eles (pró-labore, lucro) não são entrada nem saída.

A conta usada define o lado, não a categoria. A escolha não é gravada. "Ver pelo mês do pagamento" só existe em Pessoal. O bloco Empresa ganha essas retiradas. Início, limites, sobra e Gráficos não mudam.
