# deploy

> **Updated:** 2026-12-20 · **Decisions in force:** ADR-0001, ADR-0005
> **Summary:** Local Docker Compose stack for the owner's notebook (WSL). No public ports; remote access postponed.

Local deployment for the owner's notebook (WSL, Docker). Read the root `AGENTS.md` first.

- No port is exposed to the internet. Remote access is only through Tailscale.
- Secrets come from an ignored `.env`; `.env.example` holds fake values only.
- Data lives in named Docker volumes. Never delete a volume in a script.
- Backups are encrypted before they leave the machine. A backup is valid only after a restore test.
- Backup and restore: `scripts/backup/` (runbook `docs/runbooks/backup.md`). Any new volume or data path must be added to those scripts.
- Daily encrypted backup copied to Google Drive: `scripts/backup/daily.sh` (backup + `offsite.sh` via rclone), run by the systemd user units in `deploy/systemd/`. The rclone token stays in `~/.config/rclone` on the notebook, never in Git.
- Hardening (issues #176, #156): images are pinned as `tag@sha256:...` (Dependabot `/deploy` only refreshes the digest of the same tag; bump versions by hand and re-resolve with `docker buildx imagetools inspect`). `app` runs as 1000:1000 (the image's own user), `read_only` with tmpfs `/tmp`, `cap_drop: [ALL]`, `no-new-privileges`, 512m/1 cpu, `pids_limit`. `db` is read-only with tmpfs, drops all capabilities except CHOWN, DAC_OVERRIDE, FOWNER, SETUID, SETGID (what the postgres entrypoint needs) and sits only on the `internal: true` network `backend`; `app` is on `backend` and `frontend`. A new write path in the app must be a volume or a tmpfs. Remote access must terminate TLS: `docs/runbooks/remote-access-tls.md`.
- Updates: `scripts/update/update.sh` (runbook `docs/runbooks/update.md`, ADR-0005) pulls the image published from main, checks its attestation, backs up, switches `FINANCEAPP_IMAGE` in `deploy/.env` and rolls back if the app is not healthy. Migrations must stay additive or the rollback breaks.
