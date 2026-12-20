# Runbook: backup e restauração

> **Atualizado:** 2026-12-18 · **Decisões em vigor:** ADR-0001, ADR-0002

Scripts em `scripts/backup/`. Um backup é um único arquivo `.tar.gz` (ou `.tar.gz.age`, se criptografado) com:

- o banco de dados, num retrato consistente tirado com o servidor ligado (`pg_dump` no PostgreSQL do `deploy/`; backup online do SQLite quando o binário roda direto);
- a pasta `storage` (fotos de transações, ícones personalizados) e, no Docker, a pasta `data`;
- a configuração (`deploy/.env` e `deploy/compose.yaml` no Docker; `conf/ezbookkeeping.ini` no binário);
- `MANIFEST` (data, modo, commit) e `SHA256SUMS`, conferidos na restauração.

Os arquivos ficam fora do repositório (padrão `~/financeapp-backups`). O script recusa uma pasta dentro do repositório, e o `.gitignore` bloqueia `*.db`, `*.tar.gz`, `*.age` e `*.dump`.

O `deploy/.env` vai junto porque sem o `EBK_SECURITY_SECRET_KEY` sessões e 2FA param de funcionar. Por isso todo backup que sai do notebook precisa estar criptografado (veja abaixo).

## O que o ezBookkeeping já oferece

| Recurso | Onde | Serve como backup? |
|---|---|---|
| Exportar transações (CSV/TSV) | Configurações do usuário > Dados, ou `ezbookkeeping userdata transaction-export --username X --file f.csv` | Não. Só transações de um usuário; ficam de fora fotos, modelos, agendamentos, configurações e as tabelas dos módulos `pkg/finance`. Bom como cópia legível extra. |
| Importar transações | Tela de importação (vários formatos) ou `userdata transaction-import` | Só recoloca transações. |
| `ezbookkeeping database update` | `cmd/database.go` | Atualiza a estrutura do banco; não faz backup. |
| Verificar saldos | `ezbookkeeping userdata transaction-check --username X` | Útil depois de uma restauração. |

Não existe comando de backup completo no upstream v2.2.0, por isso estes scripts.

## Uso

Na raiz do repositório:

```sh
scripts/backup/backup.sh                       # cria um backup, imprime o caminho do arquivo
scripts/backup/restore.sh ~/financeapp-backups/financeapp-backup-20261218T013000Z.tar.gz
```

- `backup.sh` termina com código diferente de zero em qualquer falha (banco parado, dump ilegível, `integrity_check` diferente de `ok`, disco cheio).
- `restore.sh` confere o arquivo (tar, `SHA256SUMS`, `MANIFEST`, `integrity_check`) antes de mexer em qualquer coisa. Recusa se o app estiver rodando; com `--force`, no Docker ele para o serviço `app`, restaura e liga de novo. Antes de sobrescrever, salva os dados atuais em `~/financeapp-backups/pre-restore/` (essa pasta não é rotacionada: apague à mão quando não precisar mais).
- `--with-config` também restaura `deploy/.env` (o atual fica em `deploy/.env.pre-restore-<data>`). Sem a opção, a configuração atual é mantida.

### Variáveis

| Variável | Padrão | Para quê |
|---|---|---|
| `BACKUP_DIR` | `~/financeapp-backups` | Pasta dos arquivos |
| `BACKUP_KEEP` | `14` | Quantos backups manter (`0` desliga a rotação) |
| `BACKUP_MODE` | `compose` | `compose` (stack do `deploy/`, PostgreSQL) ou `local` (binário com SQLite) |
| `BACKUP_AGE_RECIPIENT` | vazio | Chave pública `age1...`; se definida, o arquivo sai criptografado |
| `BACKUP_AGE_RECIPIENTS_FILE` | vazio | Arquivo com várias chaves públicas |
| `BACKUP_AGE_IDENTITY` | vazio | Chave privada, usada só na restauração de arquivos `.age` |
| `BACKUP_COMPOSE_FILE` | `deploy/compose.yaml` | Modo `compose` |
| `BACKUP_ENV_FILE` | `deploy/.env` | Modo `compose` |
| `BACKUP_APP_DIR` | pasta atual | Modo `local`: raiz da instalação do binário |
| `BACKUP_SQLITE_PATH` | `data/ezbookkeeping.db` | Modo `local`, relativo a `BACKUP_APP_DIR` |
| `BACKUP_STORAGE_DIR` | `storage` | Modo `local` |
| `BACKUP_CONFIG_FILE` | `conf/ezbookkeeping.ini` | Modo `local` |

No modo `compose`, os serviços `db` e `app` precisam existir (`docker compose ... up -d`). O banco precisa estar rodando; o app pode estar parado. O modo `compose` com SQLite não é suportado, porque a imagem não traz o `sqlite3`; o `deploy/` usa PostgreSQL.

O modo `local` precisa de `sqlite3` ou `python3`.

### Volume de storage

O `deploy/compose.yaml` agora monta `app-storage` em `/ezbookkeeping/storage`. Antes, fotos e ícones enviados ficavam dentro do container e sumiam quando ele era recriado. Se você já enviou fotos, salve-as antes do próximo `up -d`:

```sh
docker compose -f deploy/compose.yaml --env-file deploy/.env cp app:/ezbookkeeping/storage ~/financeapp-storage-antes
```

Depois do `up -d`, copie de volta com `docker compose ... cp ~/financeapp-storage-antes/. app:/ezbookkeeping/storage`.

## Criptografia com age

Uma vez:

```sh
sudo apt install age
mkdir -p ~/.config/financeapp && chmod 700 ~/.config/financeapp
age-keygen -o ~/.config/financeapp/backup-key.txt       # imprime a chave pública age1...
```

Guarde o conteúdo de `backup-key.txt` no gerenciador de senhas. Sem ele, nenhum backup criptografado pode ser lido. Depois crie `~/.config/financeapp/backup.env` (fora do repositório):

```sh
BACKUP_AGE_RECIPIENT=age1...sua-chave-publica...
```

Restaurar um `.age`:

```sh
BACKUP_AGE_IDENTITY=~/.config/financeapp/backup-key.txt scripts/backup/restore.sh ~/financeapp-backups/financeapp-backup-....tar.gz.age
```

## Agendamento diário

O WSL só roda enquanto a distribuição está aberta, e o notebook pode estar desligado na hora marcada. O timer do systemd com `Persistent=true` roda o backup perdido assim que o WSL volta; por isso é a opção recomendada.

O job diário é `scripts/backup/daily.sh`: roda `backup.sh` (criptografado, obrigatório) e depois `offsite.sh`, que copia o arquivo para o Google Drive (seção seguinte). Se qualquer passo falhar, termina com código diferente de zero e o erro aparece no `journalctl`. Para backup só local, sem Drive, use `backup.sh` direto no lugar de `daily.sh`.

### systemd (recomendado)

Confira se o systemd está ligado no WSL: `/etc/wsl.conf` deve ter

```ini
[boot]
systemd=true
```

(depois rode `wsl --shutdown` no Windows e abra o Ubuntu de novo). As unidades estão no repositório, em `deploy/systemd/`: `financeapp-backup.service` (roda `daily.sh` com as variáveis de `~/.config/financeapp/backup.env`) e `financeapp-backup.timer` (todo dia às 21:30, `Persistent=true`). Elas supõem o repositório em `~/github/financeapp`; se estiver em outro lugar, ajuste os dois caminhos do `.service` depois de copiar.

```sh
mkdir -p ~/.config/systemd/user
cp deploy/systemd/financeapp-backup.service deploy/systemd/financeapp-backup.timer ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now financeapp-backup.timer
sudo loginctl enable-linger "$USER"        # roda mesmo sem terminal aberto
systemctl --user list-timers               # próximo horário
```

Rodar agora, sem esperar o horário, e ver o resultado:

```sh
systemctl --user start financeapp-backup.service
systemctl --user status financeapp-backup.service      # "status=0/SUCCESS" = deu certo
journalctl --user -u financeapp-backup -n 50           # log da última execução
journalctl --user -u financeapp-backup --since today
```

### cron (alternativa)

```sh
sudo apt install cron && sudo service cron start
crontab -e
```

```cron
30 21 * * * cd /home/cabelim/github/financeapp && set -a && . ~/.config/financeapp/backup.env && set +a && scripts/backup/daily.sh >> ~/financeapp-backups/backup.log 2>&1
```

O cron não recupera execuções perdidas e no WSL não inicia sozinho sem systemd. Confira o `backup.log` de vez em quando.

## Google Drive

`scripts/backup/offsite.sh [arquivo]` copia um backup para o Google Drive com o [rclone](https://rclone.org/drive/). Sem argumento, usa o `.tar.gz.age` mais novo de `BACKUP_DIR`.

- Só envia arquivos criptografados: o nome precisa ser `financeapp-backup-<data>.tar.gz.age` e o conteúdo começar com o cabeçalho do age. Um `.tar.gz` sem criptografia é recusado (ele leva o `deploy/.env` e os dados em claro).
- Depois do envio, compara o MD5 do arquivo no Drive com o local. Se for diferente, falha.
- Mantém no Drive só os `BACKUP_OFFSITE_KEEP` (padrão 30) backups mais novos. Só apaga arquivos com o padrão de nome dos backups; qualquer outro arquivo da pasta fica intocado. O Drive manda os apagados para a lixeira, que se esvazia sozinha em 30 dias.
- O token do rclone fica em `~/.config/rclone/rclone.conf`, no notebook. Nunca vai para o Git nem para o backup.

| Variável | Padrão | Para quê |
|---|---|---|
| `BACKUP_RCLONE_REMOTE` | `gdrive:` | Remote do rclone |
| `BACKUP_RCLONE_FOLDER` | `financeapp-backups` | Pasta dentro do remote |
| `BACKUP_OFFSITE_KEEP` | `30` | Quantas cópias manter no Drive (`0` desliga a rotação) |

### Configuração (uma vez, no Ubuntu do WSL)

1. Instale o rclone. O pacote do apt costuma ser antigo; o script oficial instala a versão atual:

   ```sh
   sudo -v ; curl https://rclone.org/install.sh | sudo bash
   rclone version
   ```

   (alternativa: `sudo apt install rclone`).

2. Crie o remote `gdrive`, do tipo `drive`, com escopo `drive.file` (o rclone só enxerga os arquivos que ele mesmo criou, não o resto do seu Drive):

   ```sh
   rclone config create gdrive drive scope=drive.file
   ```

   O rclone imprime um link `http://127.0.0.1:53682/auth?...`. Abra esse link no navegador do Windows (o WSL2 repassa o `localhost`), entre com sua conta Google e autorize. A tela "Success!" encerra o passo.

   Se o link não abrir (WSL sem repasse de `localhost`), use o fluxo sem navegador: rode `rclone config`, escolha `n` (novo remote), nome `gdrive`, tipo `drive`, deixe `client_id` e `client_secret` vazios, `scope` = `drive.file`, e responda `n` em "Use web browser to automatically authenticate?". O rclone mostra um comando `rclone authorize "drive" "..."`. Rode esse comando numa máquina com navegador (no Windows: baixe o `rclone.exe` em https://rclone.org/downloads/ e rode no PowerShell), autorize, e cole de volta no WSL o token que ele imprimir.

3. Teste o acesso:

   ```sh
   rclone mkdir gdrive:financeapp-backups
   rclone lsf gdrive:financeapp-backups
   ```

4. Crie a chave do age (seção "Criptografia com age") e ponha em `~/.config/financeapp/backup.env`:

   ```sh
   BACKUP_AGE_RECIPIENT=age1...sua-chave-publica...
   ```

5. Faça um envio manual e confira no Drive (pasta `financeapp-backups`):

   ```sh
   set -a && . ~/.config/financeapp/backup.env && set +a
   scripts/backup/daily.sh
   ```

6. Ative o timer (seção "systemd" acima) e, no dia seguinte, confira com `journalctl --user -u financeapp-backup`.

### Restaurar a partir do Drive

```sh
rclone lsf gdrive:financeapp-backups | sort | tail -5                     # backups mais novos
mkdir -p ~/financeapp-restore
rclone copy gdrive:financeapp-backups/financeapp-backup-AAAAMMDDTHHMMSSZ.tar.gz.age ~/financeapp-restore/
BACKUP_AGE_IDENTITY=~/.config/financeapp/backup-key.txt \
  scripts/backup/restore.sh --force ~/financeapp-restore/financeapp-backup-AAAAMMDDTHHMMSSZ.tar.gz.age
```

Num notebook novo: instale o rclone e crie o remote `gdrive` do mesmo jeito (passo 2, com o mesmo `client_id`, ou vazio se você usou o padrão), recupere a chave privada do age do gerenciador de senhas para `~/.config/financeapp/backup-key.txt` e siga os comandos acima.

### Outras cópias

- **Pendrive ou HD externo:** `rsync -a --include='*.age' --exclude='*' ~/financeapp-backups/ /mnt/d/financeapp-backups/`, uma vez por semana.
- **Outra nuvem:** qualquer remote do rclone serve, com `BACKUP_RCLONE_REMOTE=outro:`.

A chave privada do age nunca vai junto com os backups. Fica no gerenciador de senhas.

## Exercício de restauração (automático toda semana)

Um backup só vale depois de uma restauração de teste (`deploy/AGENTS.md`). O exercício roda sozinho todo domingo às 10:00 (`scripts/backup/drill.sh --from-offsite`, unidade `financeapp-drill`). Ele baixa a cópia mais nova do Google Drive (prova que a cópia de lá é legível), sobe um stack separado (projeto `financeapp-drill`, porta 18080, arquivo de ambiente temporário), restaura nele, espera o `/healthz.json` e confere que a tabela de usuários não está vazia (conta também contas e transações). No fim derruba só o projeto `financeapp-drill` com `down -v` e apaga os temporários. Os dados reais nunca são tocados.

O exercício precisa ler os arquivos `.age`, então acrescente a chave privada ao `~/.config/financeapp/backup.env`, com caminho absoluto (o systemd não expande `~`):

```sh
BACKUP_AGE_IDENTITY=/home/<seu-usuario>/.config/financeapp/backup-key.txt
```

Sem ela o exercício falha logo no começo, antes de subir qualquer container, e avisa.

Instalar o timer (mesmos passos do backup diário):

```sh
cp deploy/systemd/financeapp-drill.service deploy/systemd/financeapp-drill.timer ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now financeapp-drill.timer
systemctl --user list-timers               # próximo horário
```

Rodar agora e ler o resultado:

```sh
systemctl --user start financeapp-drill.service   # leva alguns minutos
tail -n 5 ~/financeapp-backups/drill.log          # data, arquivo, OK/FAIL, contagens
journalctl --user -u financeapp-drill -n 50
```

Cada execução grava uma linha em `~/financeapp-backups/drill.log`. Em caso de sucesso o arquivo `~/financeapp-backups/.last-drill-ok` é atualizado (o monitor alerta se ele passar de 9 dias, veja `docs/runbooks/monitoring.md`). Em caso de falha o script sai com erro e avisa pelo `scripts/monitor/notify.sh`. Também dá para testar um arquivo específico: `scripts/backup/drill.sh [arquivo]` (sem argumento usa o mais novo de `BACKUP_DIR`). A porta muda com `DRILL_PORT`.

### Exercício manual (plano B)

Se o automático falhar e você quiser investigar, o passo a passo manual é este. Ele também não toca nos dados reais.

```sh
cd /home/cabelim/github/financeapp
cp deploy/.env /tmp/drill.env
sed -i -e 's/^FINANCEAPP_PORT=.*//' -e 's/^COMPOSE_PROJECT_NAME=.*//' /tmp/drill.env
printf 'FINANCEAPP_PORT=18080\nCOMPOSE_PROJECT_NAME=financeapp-drill\n' >> /tmp/drill.env
export COMPOSE_PROJECT_NAME=financeapp-drill
docker compose -p financeapp-drill -f deploy/compose.yaml --env-file /tmp/drill.env up -d --wait db
BACKUP_ENV_FILE=/tmp/drill.env BACKUP_DIR=/tmp/drill-backups \
  scripts/backup/restore.sh "$(ls -1 ~/financeapp-backups/financeapp-backup-*.tar.gz* | tail -1)"
docker compose -p financeapp-drill -f deploy/compose.yaml --env-file /tmp/drill.env up -d
```

Abra http://localhost:18080, entre com seu usuário e confira saldos de contas, a última transação lançada e uma foto. Se der certo, anote a data no fim deste arquivo. Para limpar (só a cópia do exercício), primeiro confira com `docker compose ls` que existe o projeto `financeapp-drill`. O comando abaixo sempre passa `-p financeapp-drill`, então nunca apaga os volumes do `financeapp`, mesmo num terminal novo:

```sh
docker compose ls
docker compose -p financeapp-drill -f deploy/compose.yaml --env-file /tmp/drill.env down -v   # apaga só os volumes financeapp-drill_*
unset COMPOSE_PROJECT_NAME
rm -rf /tmp/drill.env /tmp/drill-backups
```

Nunca rode `down -v` sem `-p financeapp-drill`.

Os testes automáticos dos scripts (dados fictícios, sem Docker nem Google Drive):

```sh
scripts/backup/test_backup.sh
scripts/backup/test_offsite.sh      # envio ao Drive, com um rclone falso
scripts/backup/test_drill.sh        # exercício de restauração, com docker/rclone/curl falsos
```

## Restauração de verdade

1. `scripts/backup/restore.sh --force <arquivo>` (com `BACKUP_AGE_IDENTITY` se for `.age`).
2. Abra o app e confira saldos. Para conferir o banco: `docker compose -f deploy/compose.yaml --env-file deploy/.env exec app ./ezbookkeeping userdata transaction-check --username <usuário>`.
3. Se algo deu errado, os dados de antes estão em `~/financeapp-backups/pre-restore/`: restaure esse arquivo do mesmo jeito.

## Registro de exercícios

| Data | Backup usado | Resultado |
|---|---|---|
