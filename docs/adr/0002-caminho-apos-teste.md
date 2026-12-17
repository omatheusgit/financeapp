# ADR-0002: Caminho após o teste da base

- **Status:** aceita
- **Data:** 2026-12-17T16:58-03:00
- **Decidido por:** Matheus (card de decisão)
- **Substitui:** nenhuma
- **Afeta:** `src/`, `pkg/finance/`

## Contexto

Resultado do teste descrito na [ADR-0001](0001-comecar-pelo-ezbookkeeping.md), feito em 17/12/2026 com dados fictícios no WSL.

| Pergunta | Resultado | Evidência |
|---|---|---|
| Lançar é rápido? | Sim, com ressalva | 10 despesas lançadas pela web no notebook (navegador automatizado), de 4 a 13 cliques e de 2,7 a 6,1 s cada. O teste no iPhone com cronômetro não foi feito, porque o acesso externo (#13) foi adiado; fica pendente para quando o acesso pelo celular existir |
| Os números batem? | Sim | Base: corrente 2.430,07 → 2.028,75 após a fatura; cartão 401,32 → 0; total 971,25; saldo gravado igual ao recalculado no banco. Protótipo de parcelas (PR #18) num build local com SQLite, não no notebook: só a parcela 11/18 de 199,94 foi criada, o cartão ficou em -199,94 e uma segunda execução não duplicou |
| O código aceita extensão? | Sim | Protótipo de parcelas (PR #18) entra como pacote próprio, com tabelas, rotas e job, sem mexer no núcleo |
| O visual serve? | Parcialmente | Base boa (tema claro/escuro, mobile, gráficos, ícones), mas com cara corporativa, termos de contabilidade, despesa em verde, nome do upstream e falta de metas e relatórios comparativos |

Análise do feedback item a item: documento "financeapp: o que a base aguenta do seu feedback" (17/12/2026).

## Opções

| Resultado | Caminho |
|---|---|
| Passa em tudo | **A.** Segue com a base |
| Só o visual reprova | **B.** Usa a base no MVP e depois refaz as telas sobre o mesmo back |
| Números ou extensão reprovam | **C.** Começa do zero |

## Decisão

**B.** O core do ezBookkeeping fica (back-end, login, temas, mobile, gráficos, ícones). Nome, textos e visual passam a ser nossos, em duas etapas:

- **Até 31/12 (MVP):** nome próprio, glossário simples (Entradas/Saídas), cor de saída corrigida, painel sem mapa de calor, ícones nas categorias, logos de banco via ícones personalizados, botão grande de lançar, cartões Hoje/Esta semana, e os módulos do plano (cartão e fatura, parcelas, recorrentes, limites, metas se couber, backup e restauração).
- **Janeiro:** menu lateral, painel sem rolagem, relatórios prontos (comparar dias e períodos), lista de transações nova, estatísticas com ícones e o visual completo, depois de um protótipo aprovado.

## Consequências

- O protótipo de parcelas (PR #18) vira a base do módulo de parcelas.
- Mudanças de tela vão divergir do upstream; o sincronismo passa a focar no back-end ([runbook](../runbooks/upstream-sync.md)).
- O crédito ao ezBookkeeping fica no `NOTICE` (licença MIT), não nas telas.
- Logos de bancos não entram no Git: são marcas de terceiros e o repositório pode ser público. Entram como ícones personalizados, guardados no banco de dados da instância.
- A ordem de corte do plano continua: metas, depois limites.
