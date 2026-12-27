# src/stores

> Pinia state and server calls per subject (`finance*.ts` are ours). Skip for layout changes.
> Screens read data only through these.
> Updated 2026-12-27 · ADR-0002

- A save that changes money invalidates the stores that show it (balance, limits, "Quanto sobra").
- Keep upstream stores' edits small and list them in the PR.
