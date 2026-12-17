# AGENTS.md

> **Updated:** 2026-12-17 · **Decisions in force:** ADR-0001, ADR-0002
> **Summary:** Personal finance app built on the ezBookkeeping core (path B). Keep the backend, add finance modules in `pkg/finance/`, replace name, texts and look in stages. Read `docs/README.md` for how decisions and context are kept.

Rules for every coding agent (Claude Code, Antigravity, Herdr, Duet or others) working in this repository.
This file is the only versioned agent instruction file. `CLAUDE.md`, `GEMINI.md` and similar files are ignored by Git; locally they may only point here.

## Project

`financeapp` is a personal finance system built on top of [ezBookkeeping](https://github.com/mayswind/ezbookkeeping) (MIT).
It replaces a spreadsheet: manual entries, installments, recurring bills, cards, monthly limits and goals.
The approved plan and the decision records live in `docs/adr/`.

## Context and decisions

Branches can live for days, so decisions may change while you work. Before starting and whenever in doubt:

1. Read the `AGENTS.md` nearest to the files you change. Its first lines say when it was last updated and which ADRs are in force.
2. Read the ADRs it lists in `docs/adr/`.
3. Compare with the latest `main`: `git fetch origin main && git log origin/main --since=<your branch date> -- docs/ AGENTS.md ':(glob)**/AGENTS.md'`. If `main` has a newer ADR or `AGENTS.md`, **`main` wins**. Rebase or merge `main` before continuing.
4. If something is still unclear, stop and ask in the issue. Do not guess against an ADR.

When your change alters a decision, write a new ADR (never edit an accepted one; mark the old one `substituída por ADR-NNNN`) and update the header of every affected `AGENTS.md` in the same PR.

## Languages

- English: code, comments, commits, branches, issues, PRs, labels and every `AGENTS.md`.
- Portuguese (pt-BR): user interface text, `README.md` and ADRs.
- Plain, direct text. No marketing tone, no emoji, no filler.

## Workflow

- Pick only issues labeled `ready`. Set `in-progress` when you start.
- One issue, one branch, one PR. Branch names: `<type>/<issue-number>-<short-slug>`, for example `feat/11-installment-prototype`.
- Commits follow Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:`, `test:`, `refactor:`, `ci:`).
- Agents are credited as co-authors. Commits by Claude carry its `Co-Authored-By` trailer. A commit that fixes a Gemini review finding also carries the `Co-Authored-By` trailer printed at the end of that review.
- A PR links its issue (`Closes #N`) and fills the PR template.
- You may open issues labeled `proposal`. Only the owner moves an issue to `ready`.
- After three failed attempts at the same problem, stop, comment the cause on the issue and set `blocked`.
- Never weaken, skip or delete a test or a check to make a PR pass.

## Merge policy

- A PR merges automatically when every required check is green and another agent (not the author) reviewed it.
- These PRs never merge automatically; the owner merges them:
  - changes under `.github/workflows/` or to `CODEOWNERS`;
  - changes to financial reference cases (`testdata/finance/` and `docs/domain/reference-cases.md`);
  - changes to authentication, authorization or permissions;
  - PRs from people outside the project.
- Label those PRs `risk:high`.

## Data and secrets

- Never commit real financial data, spreadsheets, invoices, bank statements, backups or secrets.
- Tests and seeds use fictitious data only. Fixtures live in `testdata/`.
- Secrets come from environment variables or an ignored `.env` file. Commit only `.env.example` with fake values.

## Code layout

- Upstream code (`cmd/`, `pkg/` outside `pkg/finance/`, `src/`) is changed as little as possible. Every upstream file you touch is listed in the PR description.
- New backend code lives in `pkg/finance/<module>` (`installments`, `cards`, `goals`, `savings`, `limits`).
- A module never reads another module's tables. It calls that module's Go interface.
- Money is an integer in the smallest currency unit (centavos). Never use floats for money.
- Read the nearest `AGENTS.md` in the folder you change: `pkg/finance/AGENTS.md`, `src/AGENTS.md`, `deploy/AGENTS.md`.

## Running

- Backend: `go build ./...`, `go vet ./...`, `go test ./...`.
- Frontend: `npm ci`, `npm run lint`, `npm test`, `npm run build`.
- The owner's notebook is never a GitHub Actions runner. Heavy builds run on GitHub-hosted runners.
- CI cost gate (ADR-0004): heavy CI runs only after the Gemini reviewer adds `gemini:ok`, or when someone adds `ci:run`. Do not add `ci:run` just to skip a review; use it when the reviewer is offline. The only required check is "CI result".

## Metrics

Record each merged or rejected PR in `docs/metrics/log.md` (one line: date, PR, result, CI failures caught, rework).
