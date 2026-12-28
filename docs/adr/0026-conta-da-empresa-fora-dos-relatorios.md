# ADR-0026: Conta da empresa fora dos números pessoais em Relatórios

- **Status:** aceita
- **Data:** 2026-12-28T05:10-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** resolve a pendência da ADR-0025
- **Afeta:** `src/` (Relatórios e Gráficos), `pkg/finance/cashbasis`

## Contexto

O Início já deixava a conta da empresa fora, mas Relatórios somava o dinheiro dela como se fosse do dono.

## Decisão

Em Relatórios (computador e celular) a conta da empresa fica fora dos números pessoais, como no Início, e o que ela transfere para uma conta pessoal conta como entrada. Vale para Resumo, "Monte o seu", Mês a mês (inclusive pelo pagamento e o CSV), Dia contra dia e o detalhe por categoria. O bloco Empresa continua com os dados da empresa.

Em Gráficos, sem filtro de contas, a análise de lançamentos também deixa a conta fora; com um filtro de contas, mostra exatamente o que foi escolhido. Saldos e patrimônio continuam somando tudo.
