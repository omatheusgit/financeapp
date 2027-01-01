# Runbook: GitHub repository settings

Settings that make automatic merge safe. They need admin rights, so they are applied with the owner's `gh` in WSL. The ruleset is versioned in `.github/rulesets/main.json`.

## Applied

| Setting | Value | Applied |
|---|---|---|
| Visibility | public | 2026-12-17 |
| Allow auto-merge | on | 2026-12-17 |
| Delete branch after merge | on | 2026-12-17 |
| Secret scanning + push protection | on | 2026-12-17 |
| Private vulnerability reporting | on | 2026-12-17 |
| Actions | GitHub-owned actions only, read-only token, cannot approve PRs | 2026-12-17 |
| Ruleset `main` (id 29774789) | see below | 2026-12-17 |

## Ruleset `main`

- No deletion, no force push.
- Changes only through PRs, squash merge.
- Required check: `CI result` (it covers build, tests and dependency vulnerabilities). CodeQL runs on PRs and is not required by the ruleset.
- Required approvals: 0 for now. PRs are opened with the owner's account, and GitHub does not let an author approve their own PR. When agents open PRs with the `financeapp-agent-pwmj` GitHub App, raise this to 1 and turn on CODEOWNERS review.
- `risk:high` marks workflow, permission and reference-case changes; the agent still merges them on green CI (see `AGENTS.md`).

Apply or update:

```sh
cd ~/github/financeapp && git pull
id=$(gh api repos/omatheusgit/financeapp/rulesets --jq '.[] | select(.name=="main") | .id')
if [ -z "$id" ]; then
  gh api -X POST repos/omatheusgit/financeapp/rulesets --input .github/rulesets/main.json
else
  gh api -X PUT "repos/omatheusgit/financeapp/rulesets/$id" --input .github/rulesets/main.json
fi
```

Check: `gh api repos/omatheusgit/financeapp/rules/branches/main`.

## Confirmed on a free public repository

- Rulesets with required checks and auto-merge: yes.
- Push rules by file path: no (private or internal repositories only).
- Author approving their own PR: not allowed.
