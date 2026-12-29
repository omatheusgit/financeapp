# src/views/base/finance/loans

> Logic of the "Fiado" screen shared by the computer and the phone. Skip unless that screen changes.
> Templates are in `views/{desktop,mobile}/finance`; pure rules in `lib/finance/loans.ts`.
> Updated 2026-12-29 · ADR-0037, 0038

- One composable per form, plus `loanList.ts` and `loanCard.ts`; change behavior and texts here, so both apps follow.
- `ui.ts` is what each app gives them (toasts, confirmation, formats); never import a platform component.
- Amounts are kept as typed text (`principalText`); the computer converts with `useCentsModel`.
- No legal warning or limit on interest (ADR-0037).
- "Cobrar" only builds a text to copy; the app sends nothing.
