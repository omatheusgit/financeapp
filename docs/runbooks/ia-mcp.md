# Runbook: IA pelo servidor MCP (consultar e lançar gastos)

> **Atualizado:** 2026-12-23 · **Decisões em vigor:** ADR-0001, ADR-0002, ADR-0008, ADR-0011

O app tem um servidor MCP (Model Context Protocol) para um cliente de IA consultar seus dados e lançar gastos em conversa. A IA não edita nem apaga. O modelo fica no cliente de IA: o app não usa chave de API paga.

## Ferramentas

| Ferramenta | O que faz |
|---|---|
| `add_transaction` | **Só prepara**: mostra a prévia, avisa possíveis duplicatas e devolve um `confirmation_id` (15 min). Não salva. |
| `confirm_transaction` | Salva a prévia, uma única vez, e registra na auditoria. |
| `query_finance_safe_to_spend` | Quanto ainda posso gastar neste mês. |
| `query_finance_category_limits` | Limites por categoria no mês. |
| `query_finance_card_statements` | Faturas deste mês e do próximo. |
| `query_finance_goals` | Metas. |

Há também as consultas da base (contas, saldos, categorias, tags, cotações, transações). Ao criar o token você escolhe o que fica ativo: marcar `add_transaction` libera também `confirm_transaction`; para só consultar, deixe desmarcada.

Compra **parcelada** não é suportada: lance no app.

## 1. Ligar o MCP

O MCP vem desligado. No ambiente do container (no seu caso, o compose em `~/teste-ezbk`) defina e suba de novo (`docker compose up -d`):

```
EBK_MCP_ENABLE_MCP=true
```

Sem Docker: `[mcp] enable_mcp = true` no `ezbookkeeping.ini`. A opção `mcp_allowed_remote_ips` (vazio = qualquer IP) restringe quem chama; atrás do Docker ou de um proxy o IP visto não é o do cliente, então confira o log antes.

## 2. Gerar o token MCP

No app: configurações do usuário, sessões e tokens, **Gerar Token**, tipo **Token MCP**, escolha as ferramentas e confirme com a senha. O token aparece uma vez só. Nunca o coloque em repositório, mensagem ou print.

## 3. Claude Code no notebook (funciona hoje)

No WSL, com o app rodando:

```
claude mcp add --transport http financeapp http://localhost:8080/mcp --header "Authorization: Bearer <token>"
```

O cadastro vale para a pasta em que foi feito (`--scope user` vale em todas) e o token fica em texto no `~/.claude.json`. Confira com `claude mcp list`.

**Trava:** o servidor não sabe se você disse "sim", por isso marca `confirm_transaction` como ferramenta que exige você na tela: o Claude Code pergunta em toda chamada, mesmo em modo automático, sem a opção "não perguntar de novo" ([docs](https://code.claude.com/docs/en/mcp#require-approval-for-a-specific-tool)). Antes de aprovar, confira a prévia (valor, conta, data, duplicatas). Em outro cliente de IA, não libere essa ferramenta automaticamente.

Exemplo: "gastei 25,90 no mercado hoje, conta corrente" → a IA mostra a prévia → você responde "pode salvar" → aprova o pedido de permissão.

## 4. Pelo celular

Use o [Remote Control](https://code.claude.com/docs/en/remote-control): na sessão do Claude Code do notebook, rode `/remote-control` e abra a sessão no app do Claude do celular. O pedido de permissão também chega lá. Exige login com plano do claude.ai (chave de API não serve) e o notebook ligado, acordado, com a sessão e o app rodando.

Conectores personalizados do app do Claude e do claude.ai conectam **a partir da nuvem da Anthropic**: precisariam de uma URL HTTPS pública. O Tailscale sozinho **não** os faz funcionar, e não exponha o MCP à internet (nada de `tailscale funnel`).

## 5. Perguntas de exemplo

- "Quanto posso gastar este mês?"
- "Algum limite por categoria estourou?"
- "Quando vencem as faturas e quanto é cada uma?"
- "Como estão minhas metas?"

## 6. Privacidade

- **Os dados consultados vão para o provedor de IA que você conectou** (por exemplo a Anthropic, no Claude), dentro da conversa. Cada resposta de ferramenta inclui nomes de contas, cartões, categorias e metas e os valores. Leia a política do provedor e a conta que você usa (plano, retenção, treino) antes de ligar.
- O app não envia nada por conta própria: só responde quando o cliente chama o MCP com o seu token.
- Consulte só o necessário e evite colar documentos ou extratos na conversa. Veja `docs/runbooks/privacy-lgpd.md` (o que o app guarda e registra; o log de requisição registra o IP e o caminho da chamada, não o corpo).
- O token MCP vale como uma senha: lê os dados liberados e, com `add_transaction`, lança movimentações. Se vazar, revogue-o (seção 7).

## 7. Desligar e revogar

- Revogar um token: nas configurações do usuário (sessões e tokens), apague o token MCP. O cliente perde o acesso na hora.
- Desligar o servidor: `EBK_MCP_ENABLE_MCP=false` (ou `enable_mcp = false`) e reinicie. A rota `/mcp` deixa de existir.
- Troque também o segredo se suspeitar de vazamento do `.env` (`openssl rand -hex 32`, veja `deploy/.env.example`).
