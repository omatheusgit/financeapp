# docs

> Living documentation of this branch. `README.md` here is the map: `adr/`, `design/`, `domain/`, `runbooks/`.
> Open only the file of your subject.
> Updated 2026-12-27 · ADR-0001

- Docs change in the same PR as the behavior they describe. CI fails otherwise (`scripts/docs_check.py`):
  product code needs `changelog.d/`; decided files need an ADR; infra needs `architecture/`; a new screen needs
  `domain/screen-help.md`; a new folder needs an `AGENTS.md`. Waive with a commit line `Docs-Skip: <rule> <reason>`.
- Never edit an accepted ADR; write a new one and mark the old one.
- `domain/reference-cases.md` is `risk:high`. `upstream/` is the original README: do not edit.
- ADRs in Portuguese with ISO 8601 date and time; size limits in the root `AGENTS.md`.
