# ADR-0019: "i" em toda tela e em todo bloco do Início

- **Status:** aceita
- **Data:** 2026-12-27T14:31-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `src/`

## Contexto

Os primeiros "i" explicavam só cinco números. Testando o app, o dono achou telas e menus sem explicação: "todo menu tem que ter o informação"; quem chega não sabe, por exemplo, o que é "Meu mês".

## Decisão

Toda tela a que um menu leva e todo bloco do Início têm um "i" que diz em palavras simples o que é. No computador, o da tela fica sempre na barra do topo. Acaba o limite de três por tela.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Só nos números difíceis | Foi o que o dono recusou |
| Um "i" em cada item do menu lateral | Vira dois alvos de toque no mesmo item |

## Consequências

Cada tela ou bloco novo precisa de uma linha em `src/lib/screen_help.ts`; um teste falha sem ela. O celular segue a mesma regra depois do menu novo.
