# ADR-0022: No computador as telas abrem na hora

- **Status:** aceita
- **Data:** 2026-12-27T19:30-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** ADR-0020 e, no computador, a montagem das telas da ADR-0015
- **Afeta:** `src/` (computador)

## Contexto

Com os tempos do protótipo, o app pareceu lento e travando no notebook do dono. Medido lá: o notebook faz o mesmo efeito a 60 quadros por segundo numa página simples, mas o app engasga ao montar as telas e a espera fica de 2 a 6 vezes maior (abrir: 2,8 s com efeito, 1,25 s sem; Movimentações: 2,2 e 0,77 s).

## Decisão

No computador não há montagem de telas, abertura animada, contagem de valores nem animação de gráficos. Ficam as respostas leves (botão, mouse, linha recém-salva, troca de tema) e as comemorações. O celular não muda.

Só voltar a animar a chegada das telas depois de medir no notebook que a navegação não fica mais lenta que sem efeito.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Animar só depois dos dados | atrasa ainda mais a tela |
| Encurtar os tempos | o engasgo ao montar continua por baixo |

## Consequências

O computador fica diferente do protótipo. Reduzir o peso das telas é trabalho à parte.
