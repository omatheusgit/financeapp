# src/views/base/finance/save

> Logic of the "Guardar" screen shared by the computer and the phone. Skip unless that screen changes.
> Templates are in `views/{desktop,mobile}/finance`; pure rules in `lib/finance/save.ts`.
> Updated 2026-12-28 · ADR-0022, 0023, 0030

- One composable per form, plus `saveList.ts` for the list; change behavior here, so both apps follow.
- `ui.ts` is what each app gives them (toasts, confirmation, formats); never import a platform component.
- Check `missingMoney.ts` before writing anything that saves money from an account.
