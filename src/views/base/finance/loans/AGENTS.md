# src/views/base/finance/loans

> Logic of the "Fiado" screen shared by the computer and the phone. Skip unless that screen changes.
> Templates are in `views/{desktop,mobile}/finance`; pure rules in `lib/finance/loans.ts`.
> Updated 2026-12-30 · ADR-0037, 0038, 0039

- One composable per form, plus `loanList.ts` and `loanCard.ts`; change behavior and texts here, so both apps follow.
- `loanReminder.ts` is the card on the home (`finance/LoanReminderCard.vue` of each app): at most two loans, hidden on any load failure, amounts follow the "eye"; it reuses the receive and charge forms.
- `fiadoMark.ts` is "É fiado" on the expense and installment purchase forms (`components/*/FiadoMarkFields.vue`): only the switch and the optional name, new expenses only, hidden without connection; the entry is never created again when the loan fails (ADR-0039).
- `ui.ts` is what each app gives them (toasts, confirmation, formats); never import a platform component.
- Amounts are kept as typed text (`principalText`); the computer converts with `useCentsModel`.
- No legal warning or limit on interest (ADR-0037).
- "Cobrar" only builds a text to copy; the app sends nothing.
