# Runbook: monitoramento e alertas

> **Atualizado:** 2026-12-20 · **Decisões em vigor:** ADR-0001, ADR-0005

Verificação leve, sem Prometheus. `scripts/monitor/check.sh` roda a cada 30 minutos (timer do systemd) e avisa quando algo falha. Também avisam, em caso de erro, o backup diário (`daily.sh`) e o exercício de restauração (`drill.sh`).

## O que é verificado

| Verificação | Falha quando |
|---|---|
| `health` | `MONITOR_HEALTH_URL` (padrão `http://127.0.0.1:8080/healthz.json`) não responde |
| `backup` | o backup local mais novo tem mais de `MONITOR_BACKUP_MAX_AGE_HOURS` (padrão 36) |
| `offsite` | a cópia mais nova no Google Drive tem mais que isso (`MONITOR_SKIP_OFFSITE=1` desliga) |
| `drill` | `~/financeapp-backups/.last-drill-ok` tem mais de `MONITOR_DRILL_MAX_AGE_DAYS` (padrão 9) |
| `disk-backup`, `disk-docker` | menos de `MONITOR_MIN_FREE_PCT` (padrão 10) livre na pasta de backup ou na raiz de dados do Docker (pulada se não der para ler) |
| `containers` | `app` ou `db` não estão rodando ou não estão saudáveis |

Cada verificação imprime uma linha `OK`, `FAIL` ou `SKIP`. `--quiet` imprime só as falhas.

Para não encher de mensagens: o aviso sai quando o conjunto de verificações com falha muda, ou a cada `MONITOR_REPEAT_HOURS` (padrão 12) enquanto continuar falhando. Quando tudo volta ao normal sai um único aviso "recovered". O estado fica em `MONITOR_STATE_DIR` (padrão `~/.local/state/financeapp`).

## Canais de aviso

`scripts/monitor/notify.sh "<título>" "<mensagem>"` usa todos os canais configurados e sempre escreve no log (`journalctl`).

**ntfy (celular).** Instale o app ntfy no celular, escolha um nome de tópico longo e aleatório (por exemplo `openssl rand -hex 16`) e assine esse tópico no app. Em `~/.config/financeapp/backup.env`:

```sh
NOTIFY_NTFY_URL=https://ntfy.sh/financeapp-<nome-aleatorio>
# NOTIFY_NTFY_TOKEN=...   # só se o tópico exigir login
```

Atenção: tópicos públicos do ntfy.sh podem ser lidos por qualquer pessoa que saiba o nome. Por isso o nome precisa ser longo e aleatório, e as mensagens levam só o nome da verificação e o status, nunca valores, contas ou outros dados financeiros. Não compartilhe o nome do tópico.

**Janela no Windows.** Se o `powershell.exe` estiver no PATH (WSL), aparece uma janela de aviso por até 20 segundos. O texto vai para o PowerShell por variáveis de ambiente, nunca dentro do comando. Desligue com `NOTIFY_WINDOWS=0`. Se a janela falhar, nada quebra.

Testar os canais:

```sh
scripts/monitor/notify.sh "teste" "mensagem de teste"
```

## Instalar o timer

```sh
cp deploy/systemd/financeapp-monitor.service deploy/systemd/financeapp-monitor.timer ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now financeapp-monitor.timer
systemctl --user list-timers
```

As variáveis `MONITOR_*` e `NOTIFY_*` ficam no mesmo `~/.config/financeapp/backup.env` do backup. A unidade fica "failed" enquanto houver verificação falhando; isso é proposital.

## Ler os logs

```sh
scripts/monitor/check.sh --no-notify          # roda agora, sem avisar
systemctl --user status financeapp-monitor.service
journalctl --user -u financeapp-monitor -n 50
```

## Silenciar

- Uma verificação específica que não se aplica (por exemplo sem Drive): `MONITOR_SKIP_OFFSITE=1` no `backup.env`.
- Tudo, por um tempo (viagem, manutenção): `systemctl --user stop financeapp-monitor.timer`; religue com `start`.
- Só o celular: apague `NOTIFY_NTFY_URL`. Só a janela: `NOTIFY_WINDOWS=0`.

Teste automático (sem Docker, rede nem Windows): `scripts/monitor/test_monitor.sh`.
