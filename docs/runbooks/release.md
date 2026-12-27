# Versões e rollback

Atualizado em 2026-12-27.

## Criar uma versão
Automático: todo dia às 04:17 (Brasília), o workflow **Release** publica o commit mais novo da `main` com CI verde, se desde a última tag entrou algum `feat` (sobe o número do meio) ou `fix` (sobe o último). Sem isso, não faz nada.

Na mão: Actions > **Release** > Run workflow, na `main`, ou `gh workflow run release.yml` (com `-f version=1.0.0` para escolher o número).

Ele cria a tag `vX.Y.Z`, a release no GitHub ("O que mudou", tirado de `changelog.d/`, seguido da lista de PRs) e publica `ghcr.io/omatheusgit/financeapp:X.Y.Z` e `:latest`, com atestado de origem. As versões `v0.0.x`, `v0.2.0`, `v0.3.0` e `v0.4.0` são marcos registrados depois, sem imagem própria.

## Changelog por versão
A `main` é protegida e o workflow não grava nela. Por isso o `CHANGELOG.md` é atualizado por PR:

1. Cada mudança entra como um arquivo em `changelog.d/`. Enquanto não sai numa versão, fica lá.
2. Depois de uma release, o primeiro PR com entrada nova roda `git fetch --tags && python3 scripts/changelog/collect.py`. O script cria a seção `## [X.Y.Z] - data` de cada tag sem seção e apaga as entradas já publicadas.
3. Se ninguém rodar, o CI reprova o PR (regra `release-notes` em `scripts/docs_check.py`) e mostra o comando.

A data da seção é a do commit publicado. As notas da release não dependem desse passo.

## Voltar para uma versão
1. Veja as versões em Releases ou `git tag`.
2. No notebook, em `~/teste-ezbk`, troque a tag da imagem no `compose.yaml` por `:0.1.0` e rode `docker compose pull && docker compose up -d`.
3. Banco: migrações só andam para frente. Antes de voltar, restaure o backup feito antes do update (`scripts/update/update.sh` faz esse backup e o rollback).
4. Para voltar o código: `git checkout v0.1.0`.

Verificar origem: `gh attestation verify oci://ghcr.io/omatheusgit/financeapp:0.1.0 -R omatheusgit/financeapp`.
