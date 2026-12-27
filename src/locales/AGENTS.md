# src/locales

> Translation files. `pt_BR.json` is what the owner sees, `en.json` is the base. Skip if no text changes.
> Most files are upstream languages.
> Updated 2026-12-27 · ADR-0002

- Every new key goes to `en.json` and `pt_BR.json`, in the same PR.
- Plain words: "Entradas", "Saídas", no accounting jargon.
- Do not reword existing text that the task did not ask about; browser tests read it.
