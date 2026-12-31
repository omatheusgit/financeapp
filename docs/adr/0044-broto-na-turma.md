# ADR-0044: O Broto entra na turma

- **Status:** aceita
- **Data:** 2026-12-31T03:00-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** time (agente), com a aprovação delegada por Matheus em 2026-12-30
- **Substitui:** nenhuma (completa o ADR-0014 e o item 5 do ADR-0041)
- **Afeta:** `src/lib/assistant_art.ts`, abertura, login, desbloqueio, `/finance/investments`

## Contexto

O ADR-0041 pede um assistente novo para os investimentos. O ADR-0014 lista uma turma de cinco.

## Decisão

1. O Broto, um vaso com um broto, é o sexto da turma, com o desenho do protótipo aprovado e a mesma técnica dos outros.
2. Ele é o assistente solto de "Investimentos" e aparece com os outros na abertura, no login e no desbloqueio.
3. Ao toque, diz só o que está na tela. Nunca indica, ordena ou compara produto.
4. Os cinco do ADR-0014 não mudam.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Broto só em "Investimentos" | A turma inteira aparece junta na abertura e no login |

## Consequências

A abertura, o login e o desbloqueio mostram seis, um pouco menores no celular estreito.
