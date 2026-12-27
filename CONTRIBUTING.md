# Contributing

This is a personal project developed mostly by coding agents under the owner's supervision. Outside contributions are welcome as issues; PRs from outside the project are never merged automatically.

1. Open an issue or pick one labeled `ready`. Every PR has an issue.
2. Create a branch `<type>/<issue-number>-<short-slug>`.
3. Commit with Conventional Commits.
4. Run the checks locally:
   - `go build ./... && go vet ./... && go test ./...`
   - `npm ci && npm run lint && npm test && npm run build`
5. Add a `changelog.d/` entry for user-visible changes.
6. Open a PR that links the issue, has type, area and risk labels and fills the template.

Use fictitious data only. See [AGENTS.md](AGENTS.md) for the full rules.
