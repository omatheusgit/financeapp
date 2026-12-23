# Browser tests

> **Updated:** 2026-12-23 · **Decisions in force:** ADR-0010
> **Summary:** Playwright drives the built app on desktop and on a phone, with a new fictitious user per test. CI runs it on every PR that changes code.

## Run

```sh
npm ci && npm run build && go build -o ezbookkeeping .
npx playwright install chromium   # once
npm run test:e2e                  # --project=desktop or mobile to run one side
```

`e2e/server.sh` starts the app on port 18090 with an empty SQLite database in a temporary directory.
`E2E_BINARY` points to a binary elsewhere.

## In CI

Three shards, each with its own app. Pull requests test an unminified build (`BUILD_SKIP_MINIFY`); runs on `main` test the minified one.
Only runs on `main` save the Go and `node_modules` caches.

## When a test fails

The screenshot of the failing step is in `test-results/`; in CI download the `e2e-report-N` artifact.
Every test also fails on an uncaught page error or an HTTP 5xx answer.

## Writing tests

- Page actions live in `e2e/desktop/app.ts` and `e2e/mobile/app.ts`; tests read like what the person does.
- `routine-*.e2e.ts` are whole routines: stages chained with `test.step`, each building on the one before. A new feature joins the routine where a person would use it.
- Sign up a new user in each test. Use invented names and amounts only.
- Check the effect on another screen (balance, limit, report), not only the message of the form.
- One worker: parallel users make SQLite answer "database table is locked".
- Files end in `.e2e.ts`, so vitest does not collect them.
- Never skip or weaken a test to get CI green.
