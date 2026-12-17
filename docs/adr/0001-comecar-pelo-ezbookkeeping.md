# ADR-0001: Começar pelo ezBookkeeping

- **Status:** aceita
- **Data:** 2026-12-17T00:28-03:00

## Contexto

O objetivo é trocar a planilha por um sistema simples até 31/12/2026, com custo extra zero, em repositório público. O ezBookkeeping (MIT, Go + Vue 3) já tem contas, categorias, lançamentos, transferências, recorrência, gráficos, PWA, português e MCP. Faltam parcelas, metas, caixinhas e limites.

## Decisão

Começar pelo ezBookkeeping v2.2.0, importado com histórico neste repositório (não fork), e estender em `pkg/finance/*`. A permanência na base depende do teste da ADR-0002.

## Teste (até 19/12/2026, com dados fictícios)

1. Lançar 10 gastos pelo iPhone na base sem alterações.
2. Protótipo: meta "geladeira, 10 de 18" gera a parcela 11 e mostra o progresso.
3. Ler o código de saldos e de usuários para estimar o custo da conta conjunta.

| Pergunta | Passa se |
|---|---|
| Lançar é rápido? | Cada gasto leva menos de 15 segundos e seria usado todo dia |
| Os números batem? | Saldos e gastos conferem nos 10 lançamentos e no protótipo |
| O código aceita extensão? | O protótipo fica em pacote próprio, altera poucos arquivos da base e não quebra os testes dela |
| O visual serve? | O dono aceita usar, mesmo querendo melhorar depois |

## Alternativas consideradas

| Alternativa | Por que não agora |
|---|---|
| Começar do zero (Go, PostgreSQL, Vue 3 + TypeScript) | Não garante o MVP até 31/12 |
| Fork no GitHub | Actions desligado por padrão, pior busca e vínculo permanente com o original |

## Consequências

- Atualizações da base entram pelo remote `upstream` ([runbook](../runbooks/upstream-sync.md)).
- Se uma função exigir reescrever o núcleo da base, paramos e reavaliamos.
