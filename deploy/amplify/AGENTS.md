# deploy/amplify

> Test copy of the app on the AWS Amplify free plan, fake data only. Skip unless you touch that environment.
> Steps in the AWS account: `docs/runbooks/amplify.md`.
> Updated 2026-12-30 · ADR-0040

- Never put real financial data here; the notebook stays the only real instance.
- Amplify runs Node.js only: a Next.js catch-all (`lib/proxy.mjs`) forwards every request to the Go server (`lib/backend.mjs`).
- Postgres only: the server is built without cgo, so SQLite does not work.
- The database password expires in 1 hour; the server is replaced every 45 minutes.
- `migrations/` stays empty: the app runs its own goose migrations (ADR-0003).
- The `anon` and `authenticated` roles keep no right on our tables; Amplify would publish them through its REST API.
- Tests: `node --test` in this folder (no install needed).
