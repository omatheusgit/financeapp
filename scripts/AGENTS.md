# scripts

> Operation and tooling scripts, one folder per subject: `backup`, `update`, `monitor`, `security`, `load`, `perf`, `seed`, `i18n`, `brands`, `changelog`, `ci`.
> Skip for app features.
> Updated 2027-01-01 · ADR-0005, 0050

- `ci/scan_image.sh` gates image publishing (ADR-0050); treat as `risk:high`.
- `changelog/collect.py` needs the full history and the tags; see `docs/runbooks/release.md`.
- Runbooks are in `docs/runbooks/`; keep them true in the same PR.
- `backup`, `update` and `monitor` run on the owner's notebook: never delete a Docker volume, never print secrets or amounts.
- Run the `test_*.sh` next to a script you change.
- A new volume or data path must be added to `backup/`.
