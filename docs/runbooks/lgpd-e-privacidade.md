# Runbook: LGPD e privacidade

> **Atualizado:** 2026-12-20 · **Decisões em vigor:** ADR-0001, ADR-0002

Checklist mínimo. Só cita o que existe no código.

## Enquadramento

- Uso pessoal, sem fins econômicos, fica fora da LGPD (art. 4º, I). O repositório é público e outras pessoas podem rodar o app, então valem as boas práticas abaixo.
- Quem rodar o app para terceiros passa a ser agente de tratamento. Para pequenos agentes existe a Resolução CD/ANPD nº 2/2022; leia o texto oficial, este documento não o resume.
- O repositório nunca recebe dados reais (veja `AGENTS.md`, "Data and secrets").

## Exportar e apagar os dados

O ezBookkeeping upstream oferece:

| Ação | Como |
|---|---|
| Exportar transações (CSV/TSV) | Interface: Configurações do usuário > Gerenciamento de dados > Exportar. Depende de `data.enable_export` (ligado no `conf/ezbookkeeping.ini`). CLI: `ezbookkeeping userdata transaction-export --username X --file f.csv` |
| Apagar só as transações | Mesma tela, "Clear All Transactions" (pede a senha) |
| Apagar contas, categorias, tags, transações, modelos, ícones, presets de importação, taxas e explorações | Mesma tela, "Clear All Data" (pede a senha) |
| Marcar o usuário como excluído | CLI: `ezbookkeeping userdata user-delete --username X`. É exclusão lógica: a linha do usuário continua no banco e as sessões são revogadas. Não há exclusão de conta pela interface. |

Para apagar de verdade tudo o que existe (banco e anexos), use "Clear All Data" e depois remova os volumes `financeapp_db-data`, `financeapp_app-storage`, `financeapp_app-data` e `financeapp_app-log` à mão, depois de conferir com `docker volume ls`. Apague também os backups antigos e a cópia no Google Drive.

O export não cobre fotos, agendamentos e tabelas dos módulos `pkg/finance`; o backup completo é o de `docs/runbooks/backup.md`.

## O que o app registra em log

- Cada requisição vira uma linha (`log_request = true`, `pkg/middlewares/request_log.go`): status, código de erro, id do usuário (número), IP do cliente, método, caminho com a query string e tempo.
- O corpo das requisições não é registrado por esse middleware, então valores e descrições de lançamentos enviados por POST não aparecem. A query string aparece: filtros e buscas feitos por GET (por exemplo uma palavra-chave) podem ficar no log. Não auditei cada chamada de log do código; trate o log como dado pessoal.
- Destinos: console (`docker compose logs`) e arquivo `log/ezbookkeeping.log` no volume `app-log` (`[log] mode = console file`).
- Retenção: o log do Docker (`docker compose logs`) usa a rotação padrão do daemon; confira o limite em `/etc/docker/daemon.json`. O arquivo da aplicação não rotaciona por padrão (`log_file_rotate = false`); `log_file_max_days = 7` e `log_file_max_size` só valem com a rotação ligada (`EBK_LOG_LOG_FILE_ROTATE=true`).

## Disco do notebook

- O banco e os anexos não são criptografados em repouso. O disco virtual do WSL (`ext4.vhdx`) fica no disco do Windows, então o BitLocker precisa estar ligado no notebook.
- Bloqueio de tela e senha de login no Windows.

## Backups

- Só saem do notebook criptografados com age (`BACKUP_AGE_RECIPIENT`). Veja `docs/runbooks/backup.md`.
- A chave privada do age não fica no notebook nem no Drive.

## Notebook perdido ou roubado

1. Em outro computador, gere novo `EBK_SECURITY_SECRET_KEY`. Isso invalida sessões e os segredos de 2FA gravados com a chave antiga; configure o 2FA de novo.
2. Revogue todas as sessões (interface: sessões do usuário, ou `ezbookkeeping userdata user-session-clear --username X`).
3. Troque a senha do app (`userdata user-modify-password`) e a `POSTGRES_PASSWORD`.
4. No Google, revogue o acesso do rclone em Conta Google > Segurança > Apps de terceiros, e troque a senha da conta.
5. Remova o dispositivo do Tailscale no painel de administração.
6. Restaure o último backup criptografado em outra máquina e confira com `ezbookkeeping userdata transaction-check`.
