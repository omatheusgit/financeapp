# Ajuda das telas: "i" e tutorial

> Texto do "i" e passo do tutorial de cada tela ou função nova. Leia ao criar ou mudar uma.
> Atualizado 2026-12-27 · issues #418 a #422

Toda tela ou função nova traz o "i" (o que é, como funciona, a regra que confunde) e um passo do tutorial guiado, no computador e no celular. No mesmo PR ou em outro com issue própria.

## Enquanto o componente do "i" (#419, #420) ou o tour (#421, #422) não estiver na `main`

Acrescente aqui uma seção para a tela, no formato abaixo. Quando as peças existirem, a issue delas usa este texto; depois disso, o "i" e o passo vão direto no código, e a seção registra onde.

```
## Nome da tela (rota)
- i: uma a três frases, em português simples.
- Tutorial: o que o passo aponta e o que diz.
```

## Caixinhas (finance/savings)

- i: já no código, ao lado de "Dá para sacar hoje" (`ExplainTip.vue` em `components/desktop` e `components/mobile`; texto em `getWithdrawalHelp`, `src/lib/finance/savings.ts`).
- Tutorial: aponta a linha "Dá para sacar hoje" e diz: "Aqui está quanto sai hoje, já sem IOF e IR estimados. Informe em Editar quando o dinheiro pode sair."
