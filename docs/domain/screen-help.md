# Ajuda das telas: "i" e tutorial

> Texto do "i" e passo do tutorial de cada tela ou função nova. Leia ao criar ou mudar uma.
> Atualizado 2026-12-27 · issues #418 a #422

Toda tela ou função nova traz o "i" (o que é, como funciona, a regra que confunde) e um passo do tutorial guiado, no computador e no celular. No mesmo PR ou em outro com issue própria.

## O "i" no código

Componente único: `ExplainTip` (`src/components/desktop` e `src/components/mobile`), com `title` e `text` já traduzidos (textos gerais em `explain.*` nos locales). Regras de uso em `docs/design/ux-vida.md`.

| Tela | "i" no computador (#419) e no celular (#420) |
|---|---|
| Início | "Quanto sobra no mês" |
| Contas a pagar | "Falta pagar no mês" e faturas dos cartões (no celular, ao lado de "Total de todos os cartões") |
| Limites | título da tela |
| Metas | título da tela |
| Caixinhas | "Quando posso sacar?" em cada caixinha |

## Enquanto o tour (#421, #422) não estiver na `main`

Acrescente aqui uma seção para a tela, no formato abaixo. A issue do tour usa este texto; depois disso o passo vai direto no código.

```
## Nome da tela (rota)
- Tutorial: o que o passo aponta e o que diz.
```

## Caixinhas (finance/savings)

- i: já no código, ao lado de "Dá para sacar hoje" (`ExplainTip.vue` em `components/desktop` e `components/mobile`; texto em `getWithdrawalHelp`, `src/lib/finance/savings.ts`).
- Tutorial: aponta a linha "Dá para sacar hoje" e diz: "Aqui está quanto sai hoje, já sem IOF e IR estimados. Informe em Editar quando o dinheiro pode sair."
