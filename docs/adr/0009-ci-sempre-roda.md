# ADR-0009: CI sempre roda; Gemini vira consultivo; versões com tag

- **Status:** aceita
- **Data:** 2026-12-21T20:00-03:00
- **Decidido por:** Claude (thread de pipeline), a partir do pedido do Matheus
- **Substitui:** ADR-0004 (o gate do `gemini:ok`)
- **Afeta:** `.github/workflows/ci.yml`, `release.yml`

## Contexto
O check obrigatório "CI result" ficava vermelho em todo PR de código até chegar `gemini:ok` ou `ci:run` (todas as falhas recentes eram esse passo "Decide"). O repositório é público, então minutos do Actions são grátis, e o motivo de custo do ADR-0004 não vale mais. O Matheus também liberou o merge sem o ok do Gemini. Não havia tags de versão.

## Decisão
1. Todo push em PR (inclusive rascunho) roda o CI completo, só nas partes alteradas. "CI result" só fica vermelho se algo falhar de verdade.
2. O Gemini continua como revisor consultivo, rodando no notebook com o plano do Matheus (sem chave de API paga, sem runner no notebook). Ele comenta e põe `gemini:ok`/`gemini:contested`, mas nada disso bloqueia o merge. Um workflow com `GEMINI_API_KEY` foi descartado por cobrar por uso.
3. `release.yml` (manual) cria tag `vX.Y.Z`, release e imagem `X.Y.Z` e `latest` no GHCR com atestado. Rollback em `docs/runbooks/release.md`.

## Consequências
Se o repositório voltar a ser privado, reavaliar o custo. O label `ci:run` deixa de ter efeito.
