# ADR-0038: "Me devem" vira "Fiado", com a cara do "Guardar"

- **Status:** aceita
- **Data:** 2026-12-29T18:52-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** o nome "Me devem" de `docs/design/direcao-visual.md` (menus)
- **Afeta:** `src/`

## Contexto

A tela "Me devem" só listava gastos com a etiqueta "De terceiros". A ADR-0037 passou a guardar quem deve, quanto e quando.

## Decisão

1. A aba de "Contas a pagar" se chama "Fiado". O título da tela no computador é "Fiado - agiotagem", com o subtítulo "Empréstimos a conhecidos".
2. A tela usa os cartões do "Guardar": mesmo cartão, selo, barra e assistente, para manter a identidade.
3. Sem aviso legal sobre juros. "Cobrar" só monta um texto para copiar.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Manter "Me devem" | O dono preferiu o nome novo |

## Consequências

O nome vem da mesma chave no computador e no celular, então o celular já mostra "Fiado"; a tela do celular segue a lista antiga até a sua PR.
