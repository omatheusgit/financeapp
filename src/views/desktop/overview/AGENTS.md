# src/views/desktop/overview

> Início on the computer: dashboard, daily strip, widgets and "Personalizar". Skip for other screens.
> Goal: know in 3 seconds how much is left and what needs action.
> Updated 2026-12-27 · ADR-0012 to 0016

- "Quanto sobra no mês" is the hero (`widgets/SafeToSpendWidget.vue`): blue card, no assistant inside; upcoming bills come next.
- Each block is `widgets/<Name>Widget.vue`, with its title in `OverviewWidgetHeader.vue`. To change one card, style it in its own file (`:deep`), not in the shared header.
- The whole panel fits without scrolling (`docs/design/direcao-visual.md`, section 3).
- The entrance plays every time the screen is opened from the menu (ADR-0020); the count-up only when the value changed. "Personalizar" has no entrance animation and no assistant.
- Assistant: coin.
