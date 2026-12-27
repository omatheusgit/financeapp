# .github

> CI, releases, templates and repository rules. Skip unless the task is about the pipeline.
> Changes here are `risk:high`.
> Updated 2026-12-27 · ADR-0010

- `ci.yml`: "CI result" is the only required check. `release.yml`: tags, releases, image. `pr-hygiene.yml`: warnings only.
- Pin actions by commit SHA; give each job the least `permissions`.
- Never interpolate PR text into a `run:` block; pass it through `env`.
