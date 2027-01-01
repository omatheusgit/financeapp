# ADR-0050: Portões de segurança em todo PR

- **Status:** aceita
- **Data:** 2027-01-01T17:35-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Claude (thread de pipeline), a partir do pedido do Matheus de deixar pipeline e segurança bem definidos
- **Substitui:** nenhuma (completa a 0010; encerra o "CodeQL só na main" da 0004)
- **Afeta:** `.github/workflows/ci.yml`, `codeql.yml`

## Contexto

O app pode ir para a AWS. Dependências vulneráveis só apareciam num relatório semanal do notebook, e o CodeQL rodava depois do merge. O repositório é público: minutos do Actions são grátis.

## Decisão

1. Todo PR com código roda `govulncheck` (falha só em código vulnerável que o app chama) e `npm audit` das dependências de produção (falha em alta ou crítica). Faz parte do "CI result".
2. O CodeQL roda em todo PR. Não é obrigatório no ruleset, mas alerta novo alto ou crítico impede o merge.
3. As etapas, os portões e o que falta para publicar ficam em `docs/architecture/pipeline.md`.

## Consequências

Uma vulnerabilidade publicada hoje pode reprovar um PR que não mexeu em dependência. A saída é atualizar a dependência (ou o Go). Aceitar um risco exige ADR nova; não se desliga o portão.
