# Runbook: sync with ezBookkeeping upstream

The repository was imported from `mayswind/ezbookkeeping` tag v2.2.0. `upstream` points to the original repository.

```sh
git remote add upstream https://github.com/mayswind/ezbookkeeping.git   # once
git fetch upstream --tags
git switch -c chore/upstream-vX.Y.Z
git merge vX.Y.Z            # a release tag, never upstream/main
```

- Conflicts in `README.md`, `.gitignore`, `.github/` and `NOTICE`: keep ours, then review upstream's change by hand.
- Run the full checks. Upstream tests must pass unchanged.
- Update the tag in `NOTICE` and add a line to `CHANGELOG.md`.
- Open the PR with `risk:high` when it touches workflows or authentication.
