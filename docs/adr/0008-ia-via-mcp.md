# ADR-0008: IA pelo servidor MCP, só leitura primeiro

- **Status:** aceita; o item 3 (escrita) e as consequências sobre escrita foram substituídos pelo [ADR-0011](0011-escrita-via-mcp-em-dois-passos.md)
- **Data:** 2026-12-21T12:00-03:00
- **Decidido por:** dono do projeto (issue #92), registrado por Claude
- **Substitui:** nenhuma
- **Afeta:** `pkg/mcp`, `pkg/core` (tipos de ferramenta MCP), `pkg/api/model_context_protocols.go`, `pkg/finance/*` (consultados por interface), `src/consts/mcp.ts`

## Contexto

O dono quer perguntar ao celular "quanto posso gastar este mês?", "como estão os limites?", "quando vencem as faturas?" e "como estão as metas?". A base (ezBookkeeping) já traz um servidor MCP (`pkg/mcp`), desligado por padrão (`[mcp] enable_mcp`), com ferramentas de consulta e de lançamento de transações. Um cliente de IA (por exemplo o app do Claude no celular) conversa com esse servidor e faz as perguntas em linguagem natural.

Dados financeiros são sensíveis e uma ferramenta de escrita chamada por um modelo pode errar ou ser repetida.

## Decisão

1. A IA acessa o app **somente pelo servidor MCP**. Não há chamada de IA dentro do app e nenhuma chave de API paga é exigida: quem guarda o modelo é o cliente de IA que o usuário conecta.
2. As ferramentas novas são **só de leitura** (`MCP_TOOL_DATA_OPERATION_READ_ONLY`, idempotentes): `query_finance_safe_to_spend`, `query_finance_category_limits`, `query_finance_card_statements`, `query_finance_goals`. Elas chamam as interfaces Go dos módulos de `pkg/finance`, nunca as tabelas. Valores saem como texto legível (`R$ 1.234,56`); internamente continuam `int64` em centavos.
3. **Escrita fica para depois**, e só com confirmação do usuário, `Idempotency-Key` (ADR de idempotência, #175) e registro na trilha de auditoria (#177). Esta decisão não adiciona nenhuma ferramenta de escrita.
4. O MCP continua **desligado por padrão** e protegido por `mcp_allowed_remote_ips` e pelo token MCP do usuário (tipo de token próprio, com a lista de ferramentas habilitadas). O acesso de fora do notebook passa por HTTPS (Tailscale Serve, `docs/runbooks/remote-access-tls.md`).

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Chamar uma API de IA de dentro do app | Exigiria chave paga guardada no servidor, custo recorrente e envio de dados pelo próprio app. |
| Liberar ferramentas de escrita desde já | Um erro do modelo ou uma repetição altera o dinheiro do usuário; falta o fluxo de confirmação. |
| Novo servidor ou rota HTTP só para IA | Duplicaria autenticação e limite por IP que o MCP da base já tem. |

## Consequências

- O usuário escolhe o provedor de IA; os dados consultados vão para ele (ver `docs/runbooks/privacy-lgpd.md` e `docs/runbooks/ia-mcp.md`).
- Tokens MCP criados antes desta mudança não habilitam as ferramentas novas: é preciso gerar um token novo com as ferramentas novas marcadas.
- Cada ferramenta nova de `pkg/finance` precisa de uma interface pequena em `pkg/mcp/finance.go`; `pkg/mcp` importa os tipos dos módulos, os módulos não importam `pkg/mcp`.
- Os limites e as metas saem em reais (BRL), a moeda padrão do app; faturas e o "quanto posso gastar" usam a moeda de cada conta.
