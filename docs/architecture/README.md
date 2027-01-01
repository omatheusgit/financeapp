# Arquitetura

> Como o sistema roda hoje (no notebook) e como as partes se ligam. Leia antes de mexer em deploy, backup, atualização ou hospedagem.
> Atualizado 2026-12-27 · ADR-0005, ADR-0017. Regras do que não mudar: `AGENTS.md` desta pasta.

## Partes

```
celular ──Tailscale (HTTPS)──┐
                             v
navegador do notebook ──> app (Go + Vue, porta 8080 só em 127.0.0.1) ──> banco
                             │
                             ├─> API do Banco Central (CDI e IPCA, por job)
                             └─> volumes: dados, anexos e logs

GitHub: PR ──> CI ──> main ──> workflow Image ──> GHCR (:main, com atestado)
                                release.yml ──> tag, release e imagem versionada
notebook: puxa a imagem do GHCR; backup criptografado ──> Google Drive
```

| Parte | Onde está no código |
|---|---|
| API e servidor | `cmd/webserver.go`, `pkg/api/`, `pkg/finance/<módulo>` |
| Telas | `src/views/desktop` (Vuetify) e `src/views/mobile` (Framework7), mesmo back-end |
| Tabelas | base do ezBookkeeping (sincronização automática) e tabelas `finance_*` (migrações goose) |
| Jobs a cada 15 min | lançamentos agendados e atrasados, parcelas, CDI/IPCA, fechamento de mês das caixinhas (`pkg/cron/`) |
| IA (MCP) | `pkg/mcp/`, desligado |

Mudança para a AWS, ainda não decidida: `aws.md`.

## O que roda no notebook

Existem **duas montagens**, e é preciso saber qual está em uso:

| | App em uso hoje | Montagem de produção do repositório |
|---|---|---|
| Pasta | `~/teste-ezbk` (fora do Git) | `deploy/compose.yaml` |
| Banco | SQLite | PostgreSQL, em rede interna |
| Atualização | timer próprio, a cada 12 h | `scripts/update/update.sh`, com backup e volta automática |
| Endurecimento | não conferido | usuário sem root, só leitura, limites de memória e CPU |

A coluna "em uso hoje" vem do registro das sessões até 26/12 e não foi conferida na máquina ao escrever este arquivo. Quem tiver acesso ao notebook confere e corrige aqui.

- Imagem: `ghcr.io/omatheusgit/financeapp` (`docs/runbooks/update.md`).
- Acesso pelo celular: `tailscale serve`, sem Funnel (`docs/runbooks/remote-access-tls.md`).
- Backup: criptografado, com cópia no Drive (`docs/runbooks/backup.md`). Monitor e relatório de CVE: `docs/runbooks/monitoring.md` e `cve-report.md`.
- Segredos: `deploy/.env` e arquivos em `~/.config/`, nunca no Git.

## Cópia de teste no AWS Amplify

Separada do app em uso, só com dados fictícios (ADR-0040, `docs/runbooks/amplify.md`). Um invólucro Next.js em `deploy/amplify/` inicia o servidor em Go dentro da função e usa o Postgres do Amplify. O código roda em arm64; o pacote leva o servidor para arm64 e amd64. Ainda não publicada em uma conta AWS.

## Histórico

| Data | O que mudou |
|---|---|
| 2026-12-27 | Primeiro registro: tudo no notebook. Próximo passo decidido: OCI com o mesmo Compose (ADR-0017), ainda não iniciado. |
| 2026-12-30 | Preparada a cópia de teste no AWS Amplify (ADR-0040). |
| 2027-01-01 | Preparação para a AWS: desenho proposto (`aws.md`) e cópia de SQLite para PostgreSQL. |
