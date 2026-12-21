# Versões e rollback

Atualizado em 2026-12-21.

## Criar uma versão
Actions > **Release** > Run workflow, na `main`, com a versão (ex.: `0.1.0`). Ou: `gh workflow run release.yml -f version=0.1.0`.
O workflow cria a tag `v0.1.0`, a release no GitHub (com notas geradas dos PRs) e publica `ghcr.io/omatheusgit/financeapp:0.1.0` e `:latest`, com atestado de origem.

## Voltar para uma versão
1. Veja as versões em Releases ou `git tag`.
2. No notebook, em `~/teste-ezbk`, troque a tag da imagem no `compose.yaml` por `:0.1.0` e rode `docker compose pull && docker compose up -d`.
3. Banco: migrações só andam para frente. Antes de voltar, restaure o backup feito antes do update (`scripts/update/update.sh` faz esse backup e o rollback).
4. Para voltar o código: `git checkout v0.1.0`.

Verificar origem: `gh attestation verify oci://ghcr.io/omatheusgit/financeapp:0.1.0 -R omatheusgit/financeapp`.
