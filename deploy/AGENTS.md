# deploy

> **Updated:** 2026-12-18 · **Decisions in force:** ADR-0001, ADR-0005
> **Summary:** Local Docker Compose stack for the owner's notebook (WSL). No public ports; remote access postponed.

Local deployment for the owner's notebook (WSL, Docker). Read the root `AGENTS.md` first.

- No port is exposed to the internet. Remote access is only through Tailscale.
- Secrets come from an ignored `.env`; `.env.example` holds fake values only.
- Data lives in named Docker volumes. Never delete a volume in a script.
- Backups are encrypted before they leave the machine. A backup is valid only after a restore test.
- Backup and restore: `scripts/backup/` (runbook `docs/runbooks/backup.md`). Any new volume or data path must be added to those scripts.
- Daily encrypted backup copied to Google Drive: `scripts/backup/daily.sh` (backup + `offsite.sh` via rclone), run by the systemd user units in `deploy/systemd/`. The rclone token stays in `~/.config/rclone` on the notebook, never in Git.
- Updates: `scripts/update/update.sh` (runbook `docs/runbooks/update.md`, ADR-0005) pulls the image published from main, checks its attestation, backs up, switches `FINANCEAPP_IMAGE` in `deploy/.env` and rolls back if the app is not healthy. Migrations must stay additive or the rollback breaks.
