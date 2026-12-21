# Runbook: run financeapp locally in WSL

Everything runs in Docker inside WSL (Ubuntu). Go and Node are not needed on the machine.

## First start

```sh
cd ~/github/financeapp
git pull
cp deploy/.env.example deploy/.env
sed -i "s/^POSTGRES_PASSWORD=.*/POSTGRES_PASSWORD=$(openssl rand -hex 32)/" deploy/.env
sed -i "s/^EBK_SECURITY_SECRET_KEY=.*/EBK_SECURITY_SECRET_KEY=$(openssl rand -hex 32)/" deploy/.env
sed -i "s/^EBK_USER_ENABLE_REGISTER=.*/EBK_USER_ENABLE_REGISTER=true/" deploy/.env
chmod 600 deploy/.env
docker compose -f deploy/compose.yaml --env-file deploy/.env up -d
```

Open http://localhost:8080 in the Windows browser and create your user. Then close registration:

```sh
sed -i "s/^EBK_USER_ENABLE_REGISTER=.*/EBK_USER_ENABLE_REGISTER=false/" deploy/.env
docker compose -f deploy/compose.yaml --env-file deploy/.env up -d
```

Keep a copy of `deploy/.env` in a password manager. Without `EBK_SECURITY_SECRET_KEY` sessions and tokens stop working; without `POSTGRES_PASSWORD` the database cannot be reached.

## Daily commands

| Action | Command |
|---|---|
| Status | `docker compose -f deploy/compose.yaml --env-file deploy/.env ps` |
| Logs | `docker compose -f deploy/compose.yaml --env-file deploy/.env logs --tail 100 app` |
| Stop (keeps data) | `docker compose -f deploy/compose.yaml --env-file deploy/.env stop` |
| Start | `docker compose -f deploy/compose.yaml --env-file deploy/.env up -d` |
| Health | `curl -s http://127.0.0.1:8080/healthz.json` |

## Reset

Deleting the named volumes erases all data. Do it only with fictitious data, by hand, after checking the volume names with `docker volume ls`.

## Notes

- The port is bound to `127.0.0.1`, so nothing is exposed to the local network. Remote access (Tailscale) is postponed.
- Data lives in the named volumes `financeapp_app-data`, `financeapp_app-storage` and `financeapp_db-data`.
- Backup and restore: `docs/runbooks/backup.md` (`scripts/backup/backup.sh`, `scripts/backup/restore.sh`).

## Allow more people to create an account

The login page only shows "Criar uma conta" while `EBK_USER_ENABLE_REGISTER=true`; otherwise it says sign-ups are closed. For an app that already runs (for example `~/teste-ezbk`), add `EBK_USER_ENABLE_REGISTER: "true"` under `environment:` of the app service in its `compose.yaml`, then `docker compose up -d`. The server logs a warning while sign-ups are open; set it back to `false` when done.
