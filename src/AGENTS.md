# src

> Vue 3 + TypeScript frontend (Vuetify on the computer, Framework7 on the phone). Skip for backend work.
> Next: screens in `views/`, shared pieces in `components/`, logic in `lib/`, colors and fonts in `styles/` and `consts/`.
> Updated 2026-12-31 · ADR-0002, 0012 to 0016, 0019 to 0022, 0025, 0033 to 0039, 0042 to 0045, 0049

## Forbidden without a new decision from the owner

- Changing the light colors or the font families (a size asked for by the owner is fine) (`docs/adr/0012-tema-claro-e-fontes.md`).
- Bright colors or pure white in the dark theme (`docs/adr/0013-tema-escuro-neutro.md`).
- Changing, boxing in or removing the assistants (`docs/adr/0014-assistentes.md`; Broto is the sixth: `docs/adr/0045-broto-na-turma.md`).
- Removing motion, or reordering the main blocks of a screen (`docs/adr/0015-movimento-e-ordem-das-telas.md`, `0021-computador-sem-montagem.md`).
- Green expenses, recolored bank logos, changed menus (`docs/adr/0016-cores-do-dinheiro-logos-e-menus.md`; phone menus and "Guardar" on both: `docs/adr/0022-menu-do-celular.md`; "Investimentos" in the phone Menu: `docs/adr/0043-investimentos-no-menu-do-celular.md`).

A small change must keep all of the above. If a request seems to need one of them, ask first.

## Rules

- Reports summary keeps its block order and the guided "Build your own" (`docs/adr/0025-relatorios-monte-o-seu.md`).
- A new account starts with the basic categories; "Add default categories" only adds what is missing (`docs/adr/0033-categorias-basicas-em-toda-conta.md`).
- Reports opens on Personal; Company and Everything together follow the account used, never the category (`docs/adr/0034-pessoal-empresa-ou-tudo-junto.md`).
- An entry asks for the day, never the time; the time stays stored and hidden, set by `lib/entry_date.ts` (`docs/adr/0035-lancamento-so-pede-o-dia.md`).
- Investments has "Resumo", "Carteira", "Proventos" and "Mercado" (`docs/adr/0044-aba-mercado-em-investimentos.md`, `0049-aba-proventos-em-investimentos.md`); nothing there ranks or recommends.
- Meal vouchers stay out of assets and goal places (`docs/adr/0036-vale-refeicao-alimentacao.md`).
- "To receive back" is "Fiado" on screen, and its screens look like "Guardar"; no legal warning on interest (`docs/adr/0038-fiado-no-lugar-de-me-devem.md`).
- Home and Reports totals leave "De terceiros" out (`excludeThirdParty`); Reports show "A receber" (`docs/adr/0037-fiado-dinheiro-a-receber.md`).
- The expense and installment purchase forms only ask "É fiado" and who; the rest is filled in on "Fiado" (`docs/adr/0039-marcar-fiado-no-lancamento.md`).
- Every menu screen and home block has its "i" (`docs/adr/0019-i-em-toda-tela.md`): add its line in `lib/screen_help.ts`; a test fails without it.
- User text is pt-BR: add keys to `locales/en.json` and `locales/pt_BR.json`, never hard-code it.
- Every screen works on the computer and on an iPhone-sized viewport.
- Code imported from `views/base/` lives in `core`, `consts`, `models`, `stores` or `lib/*.ts` (not a `lib` subfolder), or the built app fails at start with "X is not a function".
- Motion follows `docs/design/ux-vida.md` and reuses `styles/{mobile,desktop}/base/_motion.scss`; on the computer screens open at once (ADR-0021); a screen adds no durations, curves or characters of its own.
- Assistants and celebrations only through the shared pieces in `docs/domain/lively-visual.md`: a screen never draws a character or decides what to celebrate.
- Run `npm run lint` and `npm test`.
