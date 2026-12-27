# AGENTS.md

> Root rules for `financeapp`, a personal finance app on the ezBookkeeping core (MIT). Every agent reads this.
> Then read only the `AGENTS.md` nearest to the files you change; its first lines say whether it is the one you need.
> Updated 2026-12-27 · ADR-0001, 0002, 0010 (CI), 0011 (MCP writes)

**Mandatory for every change:** issue, labels, changelog entry, docs true in the same branch, tests; a new screen or function also needs its "i" and tour step (`docs/domain/screen-help.md`).
Before editing, read each `AGENTS.md` from the root down to the file's folder; the first lines say whether it applies.

## Map

- `src/` frontend (screens in `src/views/`; **visual decisions that must not change are in `src/AGENTS.md`**).
- `pkg/` backend (`pkg/finance/` is ours). `e2e/`, `scripts/`, `deploy/`, `docs/`, `.github/`.

## Context and decisions

- The branch you are on describes itself: its `AGENTS.md`, `docs/` and `changelog.d/`. Read those, not other branches.
- Old branch? `git log origin/main --since=<branch date> -- docs/ '*AGENTS.md'`. Newer on `main` wins: merge it first.
- Decisions, with date and reason, are in `docs/adr/` (index in `docs/README.md`); read one only if the task touches it.
- What the owner decides gets an ADR, a rule in the folder's `AGENTS.md` and, where possible, a test, in the same PR.
- Never change a decision on your own; a new one is a new ADR. Unclear? Ask. Do not guess against an ADR.

## Writing .md files (saves tokens)

- `AGENTS.md`: starts with a quote of 3 to 5 lines (what it is, when to skip, date, ADRs), then rules only, under 4 KB.
- Details go to `docs/domain/` or a runbook (under 6 KB); ADRs under 3 KB. No `AGENTS.md` for folders without own code.

## Languages

- English: code, comments, commits, branches, issues, PRs, labels and every `AGENTS.md`.
- Portuguese (pt-BR): user interface text, `README.md` and ADRs.
- Plain, direct text. No marketing tone, no emoji, no filler.

## Workflow

- Every PR has an issue. None fits? Open it first (`proposal` if the owner did not ask for the work). Set `in-progress`.
- One issue, one branch. A large issue may take several PRs: each says `Part of #N`, the last `Closes #N`.
- Branch `<type>/<issue-number>-<short-slug>` (a session with a fixed branch keeps it); Conventional Commits.
- Labels on issues and PRs: one type (`feature`, `bug`, `documentation`, `type:change`), one `area:*`; PRs also `risk:*`.
- User-visible change: add a file in `changelog.d/`. Never edit `CHANGELOG.md` directly.
- Versions are tags and GitHub releases cut by `release.yml`; never tag by hand.
- Metrics go in the PR's "Metrics" line. Do not append to `docs/metrics/log.md`.
- Credit agents as co-authors (`Co-Authored-By`); a commit fixing a Gemini finding also carries Gemini's.
- After three failed attempts at one problem, stop, comment the cause on the issue and set `blocked`.
- Never weaken, skip or delete a test or a check to make a PR pass.

## Merge policy

- The agent merges its own PR when "CI result" is green. Gemini review is advisory.
- `risk:high`: workflows, `CODEOWNERS`, auth and permissions, reference cases (`testdata/finance/`, `docs/domain/reference-cases.md`).
- Never change an expected value of a reference case without the owner's agreement.
- PRs from people outside the project are merged by the owner.

## Data and secrets

- Never commit real financial data, spreadsheets, invoices, statements, backups or secrets. The repository is public.
- Tests and seeds use fictitious data only (`testdata/`). Secrets come from the environment or an ignored `.env`.

## Code

- Comments in English, only to explain why. Every behavior change has a test.
- Upstream code (`cmd/`, `pkg/` outside `pkg/finance/`, `src/`) changes as little as possible; list touched files in the PR.
- New backend code lives in `pkg/finance/<module>`. A module uses another's Go interface, never its tables.
- Money is an integer in centavos. Never floats.
- Backend: `go build ./...`, `go vet ./...`, `go test ./...`. Frontend: `npm ci`, `npm run lint`, `npm test`, `npm run build`.
- Browser tests (`e2e/`, `docs/runbooks/e2e.md`) change in the same PR as the screen flow.
- CI (ADR-0010) runs on every PR push and on `main`. The owner's notebook is never an Actions runner.
