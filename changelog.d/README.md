# changelog.d

> One file per change, so parallel PRs never conflict. Read only when writing or collecting a changelog entry.

- Add `changelog.d/<issue>-<slug>.md` in the same PR as the change. Never edit `CHANGELOG.md` directly.
- First line is `### Added`, `### Changed` or `### Fixed`; then `- ` bullets in plain English, saying what the user notices.
- Docs-only, test-only and CI-only PRs need no entry.
- After a release, `python3 scripts/changelog/collect.py` writes its section in `CHANGELOG.md` and deletes the released entries. The first PR with an entry after a release runs it; CI asks for it (`docs/runbooks/release.md`).
