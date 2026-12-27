# Agent development log

One line per PR, for the article on agent-driven development.

| Date | PR | Author | Result | CI failures caught | Rework | Notes |
|---|---|---|---|---|---|---|
| 2026-12-19 | #135 | Claude | merged | 0 | 0 | Closes #60. Gemini: 0 findings. |
| 2026-12-19 | #136 | Claude | merged | 0 | 0 | Closes #61. Gemini: 0 findings. Tested on SQLite and PostgreSQL 16. |
| 2026-12-19 | #137 | Claude | merged | 0 | 0 | Closes #53. Gemini: 1 non-blocking finding (#144). |
| 2026-12-19 | #138 | Claude | merged | 0 | 0 | Closes #50. Gemini: 0 findings. |
| 2026-12-20 | #139 | Claude | merged | 0 | 0 | Closes #65 and #111. Gemini: 0 findings. |
| 2026-12-20 | #145 | Claude | merged | 0 | 0 | Closes #144 (Gemini finding on #137). Gemini: 0 findings. |
| 2026-12-20 | #141 | Claude | merged | 1 | 1 | Closes #89. Gemini: 1 real bug (deposit rollback), fixed with a real-base test; a migration version clash with main fixed after merge. |
| 2026-12-20 | #174 | Claude | merged | 2 | 3 | Closes #90 and #91 in one PR to save review rounds. Gemini: 3 real findings (IOF-free date, redemption total without estimate, out-of-order migration), all fixed. |
| 2026-12-22 | #315 | Claude | merged | 0 | 1 | Browser tests (desktop and mobile). Found 4 app bugs, fixed in #310 and #312. |
| 2026-12-22 | #321 | Claude | merged | 0 | 0 | Browser tests for edits, deletions and transfers. |
| 2026-12-22 | #326 | Claude | merged | 0 | 0 | Browser tests for edits and deletions on the phone. |
| 2026-12-22 | #328 | Claude | merged | 0 | 0 | Browser tests as whole user routines. Found 3 app gaps, passed to the new-user thread. |
| 2026-12-22 | #327 | Claude | merged | 0 | 0 | New-user round: net worth history, first-month projection, transfer defaults, to-receive tag. |
| 2026-12-23 | #331 | Claude | merged | 0 | 0 | Trip mode: budget per trip, expenses left out of the monthly limits. |
| 2026-12-23 | #338 | Claude | merged | 0 | 0 | "Quanto sobra": only money to spend and all card debt. |
| 2026-12-23 | #340 | Claude | merged | 0 | 0 | Company accounts stay out of the personal numbers. |
| 2026-12-23 | #345 | Claude | merged | 0 | 0 | Dashboard grid that always closes, new Personalizar and daily strip. |
| 2026-12-23 | #347 | Claude | merged | 0 | 0 | Phone: bottom bar on every section screen, Plan and More screens, text tabs. |
| 2026-12-23 | #348 | Claude | merged | 0 | 0 | Phone movements: tabs, filter sheet, month summary, day cards. |
| 2026-12-23 | #346 | Claude | merged | 0 | 0 | "Contas a vencer". One browser test of the offline queue failed once (its 20 s retry timer) and passed on re-run. |
| 2026-12-23 | #349 | Claude | merged | 0 | 0 | "Meu mês", account groups and retired dashboard blocks. |
| 2026-12-23 | #351 | Claude | merged | 0 | 0 | Daily strip with the reason of the mood and missing entries. |
| 2026-12-23 | #353 | Claude | merged | 0 | 0 | Full desktop routine, limit and report tests; calendar block no longer cuts the day. |
| 2026-12-23 | #350 | Claude | merged | 0 | 0 | Phone add-movement screen with the keypad open and the effect on the limit. |
| 2026-12-23 | #356 | Claude | merged | 0 | 0 | Phone bills and accounts lists. |
| 2026-12-23 | #357 | Claude | merged | 0 | 0 | Phone home panel and Personalizar as a list. |
| 2026-12-23 | #358 | Claude | merged | 0 | 0 | No shared cache: parallel requests no longer answer HTTP 500 (#355). |
| 2026-12-23 | #359 | Claude | merged | 0 | 0 | Fixed icon colors on the remaining phone screens; new-access notice straightened. |
| 2026-12-23 | #360 | Claude | merged | 0 | 0 | Release workflow also runs daily and versions new features and fixes. |
| 2026-12-23 | #363 | Claude | merged | 0 | 0 | Reports open with where the money went; projection counts unscheduled card debt. |
| 2026-12-23 | #364 | Claude | merged | 0 | 0 | Fewer chart options in Gráficos. |
| 2026-12-23 | #362 | Claude | merged | 0 | 1 | Card statement informed by its total only; opening debt warning and days asked from the same button. |
| 2026-12-23 | #365 | Claude | merged | 0 | 0 | Late bills stay on the current month; card installments and late statements in the projection; installments out of subscriptions. |
| 2026-12-23 | #370 | Claude | merged | 0 | 0 | Screen review: readable text on phone, money colored, clipped add form and long names fixed. |
| 2026-12-24 | #371 | Claude | merged | 0 | 0 | Net worth history counts third-party spending. |
| 2026-12-24 | #373 | Claude | merged | 0 | 0 | New-user nudge waits 3 days; goal form, card hint and phone account picker clarified. |
| 2026-12-24 | #377 | Claude | merged | 0 | 0 | "Quanto sobra" counts scheduled income still to come and the monthly saving target. |
| 2026-12-24 | #376 | Claude | merged | 0 | 0 | The user informs today's balance per account and the opening balance absorbs the difference. |
| 2026-12-24 | #380 | Claude | merged | 0 | 0 | One screen to inform the statement total of every card. |
| 2026-12-24 | #379 | Claude | merged | 0 | 1 | Register an ongoing installment purchase by the installment value; one CHANGELOG conflict with #380. |
| 2026-12-26 | #382 | Dependabot | merged | 0 | 0 | upload-artifact 7.0.2. |
| 2026-12-26 | #35 | Dependabot | merged | 0 | 0 | aws-sdk-go-v2 s3 1.119.0. |
| 2026-12-26 | #383 | Claude | merged | 1 | 1 | Open Gemini findings fixed; CI caught a change that contradicted an existing bills test. No Gemini review. |
| 2026-12-26 | #385 | Claude | merged | 0 | 0 | Approved prototype motion on the dashboard. No Gemini review. |
| 2026-12-26 | #388 | Claude | merged | 0 | 0 | UX definition of the lively visual, screen by screen (docs only). |
| 2026-12-27 | #391 | Claude | merged | 0 | 0 | UX of the loose assistant companion (docs only). |
| 2026-12-27 | #393 | Claude | merged | 0 | 0 | Assistant rests on the left on the phone (docs only). |
| 2026-12-27 | #400 | Claude | merged | 0 | 0 | Estimated value as the savings box value, desktop. No Gemini review. |
