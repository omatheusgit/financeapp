# docs/architecture

> How the system runs and how its parts connect, as of this branch. Read before touching deploy, backup, updates or hosting.
> Skip for screens and business rules.
> Updated 2027-01-01 · ADR-0005, 0017, 0040, 0049

- `pipeline.md`: CI/CD stages, security gates and what is missing before a public deployment.
- Describe what runs today. A move to another host (OCI) rewrites `README.md` in the branch that does it and adds a line to the history table.
- Never publish hostnames, addresses, keys or personal paths: the repository is public.

## Do not change without a new decision

- Ports stay on `127.0.0.1`; remote access only through Tailscale with TLS, never Funnel.
- Memory and CPU limits, read-only containers and the internal database network in `deploy/compose.yaml`.
- Data volumes: no script deletes or renames one.
- Backups leave the machine only encrypted.
- Migrations only add, or the update rollback breaks.
