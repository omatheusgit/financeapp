# deploy

> Docker Compose stack for the owner's notebook (WSL). Skip unless you touch deploy, backup, update or monitoring.
> Operation detail is in `docs/runbooks/`.
> Updated 2026-12-27 · ADR-0001, 0005

- No port open to the internet; remote access only through Tailscale, ending in TLS (`remote-access-tls.md`).
- Secrets come from an ignored `.env`; `.env.example` has fake values only.
- Data lives in named volumes; no script deletes one. Never `down -v` without `-p financeapp-drill`.
- Backups are encrypted before leaving the machine and valid only after a restore test (`backup.md`).
- Images are pinned `tag@sha256`; bump tags by hand. `app` and `db` are read-only with dropped capabilities: a new write path needs a volume or tmpfs.
- `db` stays only on the internal network `backend`.
- Migrations stay additive or the update rollback breaks (`update.md`).
- Alerts and the public CVE issue carry no financial data (`monitoring.md`, `cve-report.md`).
- `amplify/` is a public test copy with fake data, outside the first rule above (ADR-0040); it has its own `AGENTS.md`.
