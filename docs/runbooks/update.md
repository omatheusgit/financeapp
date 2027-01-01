# Runbook: atualização automática

> **Atualizado:** 2026-12-18 · **Decisões em vigor:** ADR-0003, ADR-0005

Cada merge na `main` com o CI verde e sem falha grave na varredura publica a imagem `ghcr.io/omatheusgit/financeapp:main` (workflow `CI`, job `Image`). No notebook, `scripts/update/update.sh` puxa essa imagem e troca o app com segurança:

1. resolve `:main` para um digest fixo (`ghcr.io/omatheusgit/financeapp@sha256:...`);
2. se o `deploy/.env` já aponta para esse digest, não faz nada;
3. confere o atestado de build do GitHub (`gh attestation verify`); se falhar, não muda nada;
4. faz um backup com `scripts/backup/backup.sh` (prefixo `financeapp-preupdate`, com rotação própria de `BACKUP_KEEP` arquivos); se falhar, não muda nada;
5. grava o novo digest em `FINANCEAPP_IMAGE` no `deploy/.env` e recria só o container `app`, esperando o healthcheck (padrão 180 s). As migrações aditivas rodam quando o app sobe;
6. se o app não ficar saudável, volta o digest anterior e recria de novo. Como as migrações são aditivas, a versão anterior funciona com o banco novo;
7. se nem a versão anterior subir, para e mostra o comando `restore.sh` do backup do passo 4.

O histórico fica em `~/.local/state/financeapp/update-history.log` e o log de uma atualização que falhou em `~/.local/state/financeapp/failed-update.log`.

## Uso manual

```bash
cd ~/github/financeapp
scripts/update/update.sh --check   # 0 = em dia, 10 = tem versão nova
scripts/update/update.sh           # atualiza
```

Códigos de saída: `0` atualizado ou já em dia; `1` erro antes de mudar qualquer coisa; `2` voltou para a versão anterior (saudável); `3` o rollback também falhou (restaurar à mão); `10` `--check` achou versão nova.

## Configuração

Variáveis de ambiente (opcionais), por exemplo em `~/.config/financeapp/update.env`:

| Variável | Padrão | Para que serve |
|---|---|---|
| `UPDATE_IMAGE` | `ghcr.io/omatheusgit/financeapp` | Repositório da imagem |
| `UPDATE_TAG` | `main` | Tag acompanhada |
| `UPDATE_VERIFY` | `attestation` | `none` pula a conferência do atestado (não recomendado) |
| `UPDATE_ATTESTATION_REPO` | `omatheusgit/financeapp` | Repositório que precisa ter gerado a imagem |
| `UPDATE_HEALTH_TIMEOUT` | `180` | Segundos para o app ficar saudável |
| `UPDATE_STATE_DIR` | `~/.local/state/financeapp` | Histórico, logs e trava |

O script carrega sozinho `~/.config/financeapp/backup.env` e `~/.config/financeapp/update.env` (se existirem), também quando roda à mão. Assim o backup de antes da atualização sai criptografado se `BACKUP_AGE_RECIPIENT` estiver definido. Variáveis já definidas no ambiente têm prioridade.

## Pacote público no GHCR (uma vez)

O primeiro push cria o pacote `financeapp` no GHCR como privado. Como o código já é público e a imagem não leva segredo nenhum, deixe o pacote público para o notebook puxar sem login: GitHub > seu perfil > Packages > `financeapp` > Package settings > Change visibility > Public. Se preferir manter privado, faça login uma vez no WSL com um token que tenha `read:packages`: `docker login ghcr.io -u omatheusgit`.

## Ativar o timer (uma vez)

Pré-requisitos: o backup do runbook `backup.md` já funcionando, `gh` autenticado no WSL e systemd ligado no WSL (`systemd=true` em `/etc/wsl.conf`).

```bash
cd ~/github/financeapp
scripts/update/update.sh            # primeira troca: da imagem do upstream para a do financeapp
mkdir -p ~/.config/systemd/user
cp deploy/systemd/financeapp-update.service deploy/systemd/financeapp-update.timer ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now financeapp-update.timer
systemctl --user list-timers financeapp-update.timer
```

O timer roda às 03:30 (depois do backup das 21:30). Com `Persistent=true`, uma checagem perdida roda assim que o notebook ligar.

## Voltar uma versão à mão

Cada linha do histórico tem o digest anterior. Para fixar uma versão:

```bash
sed -i 's|^FINANCEAPP_IMAGE=.*|FINANCEAPP_IMAGE=ghcr.io/omatheusgit/financeapp@sha256:<digest>|' deploy/.env
docker compose -f deploy/compose.yaml --env-file deploy/.env up -d --no-deps --wait app
systemctl --user stop financeapp-update.timer   # enquanto investiga, para não atualizar de novo
```

## Testes

`scripts/update/test_update.sh` roda o script com `docker`, `gh` e backup falsos e cobre (13 casos): já em dia, `--check`, atualização normal, ordem atestado → backup → troca, rollback, rollback que falha, atestado ruim, backup que falha, pull que falha, primeira troca a partir da imagem do upstream, `UPDATE_VERIFY=none`, duas execuções ao mesmo tempo e leitura do `backup.env` numa execução manual.
