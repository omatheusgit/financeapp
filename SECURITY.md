# Security

## Reporting a vulnerability

Please use GitHub private vulnerability reporting on this repository ("Security" tab, "Report a vulnerability"). Do not open a public issue.

Vulnerabilities in the upstream code should also be reported to [ezBookkeeping](https://github.com/mayswind/ezbookkeeping/security).

## Deployment model

- The app runs on a personal machine and is reachable only through a private Tailscale network. It is not exposed to the internet.
- User registration is closed.
- Two-factor authentication is optional during the MVP and becomes mandatory before any exposure beyond the private network or to other people.
- Backups are encrypted before leaving the machine.

## Repository rules

- No real financial data, spreadsheets, invoices, bank statements, backups or secrets in Git.
- Secret scanning and push protection are enabled.
- Every pull request runs secret scanning, a dependency vulnerability check and CodeQL (`docs/architecture/pipeline.md`).
- CI runs only on GitHub-hosted runners; no self-hosted runner is used.
