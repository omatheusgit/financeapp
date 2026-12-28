# ADR-0025: Ordem do Resumo de Relatórios e "Monte o seu"

- **Status:** aceita
- **Data:** 2026-12-28T04:40-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** em parte a ADR-0015 (ordem dos blocos desta tela) e a ADR-0016 (retirada de "Comparar dias")
- **Afeta:** `src/` (Relatórios, aba Resumo)

## Contexto

O que o dono queria já existia, mas era difícil de achar e de entender. Ele aprovou um protótipo com perguntas guiadas.

## Decisão

Ordem dos blocos: 1) Entradas e saídas (bloco próprio, com o mês e uma frase), 2) Onde foi o dinheiro, 3) Monte o seu, 4) Mês a mês, 5) Empresa, 6) Dia contra dia.

"Comparar dias" passa a fazer parte do "Monte o seu" (ver por dia da semana). O montador é guiado, não livre: o quê, quando, quais dias, como ver, "Sem contas fixas", uma frase e um gráfico. Por dia da semana usa média por dia do calendário, sem hoje nem dias antes do primeiro lançamento.

Vale no computador e no celular, com a mesma lógica (`src/lib/finance_report_builder.ts`). No celular a resposta fica logo abaixo das perguntas prontas, antes dos filtros.

Conta da empresa no "Monte o seu" segue como no resto de Relatórios; mudar isso é outra decisão, pendente.
