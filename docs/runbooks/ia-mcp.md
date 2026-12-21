# Runbook: IA pelo servidor MCP (consulta no celular)

> **Atualizado:** 2026-12-21 · **Decisões em vigor:** ADR-0001, ADR-0002, ADR-0008

O app tem um servidor MCP (Model Context Protocol) que deixa um cliente de IA, como o app do Claude no celular, consultar seus dados em linguagem natural. Nesta entrega as ferramentas são **só de leitura**; nada é lançado, alterado ou apagado pela IA (ADR-0008). O modelo fica no cliente de IA: o app não usa nem exige chave de API paga.

## Ferramentas disponíveis

| Ferramenta | Responde |
|---|---|
| `query_finance_safe_to_spend` | Quanto ainda posso gastar neste mês (saldo menos contas, faturas e parcelas a pagar) e quanto por dia. |
| `query_finance_category_limits` | Limites por categoria no mês (ano e mês opcionais): limite, gasto, restante e nível. |
| `query_finance_card_statements` | Para cada cartão, a fatura que vence neste mês e a do mês seguinte: fechamento, vencimento, total e se está paga. |
| `query_finance_goals` | Metas: alvo, guardado, falta, percentual, valor mensal necessário e parcelas ligadas à meta. |

Também continuam disponíveis as ferramentas da base (contas, saldos, categorias, tags, cotações, consulta, inclusão e exclusão de transações). Ao criar o token você escolhe quais ficam ativas; para uso só de consulta, deixe **desmarcadas** `add_transaction` e `delete_transaction`.

## 1. Ligar o MCP

O MCP vem desligado. No `deploy/.env` (ou no ambiente do container) defina:

```
EBK_MCP_ENABLE_MCP=true
# opcional: lista de IPs que podem chamar o MCP (vazio = qualquer IP)
EBK_MCP_MCP_ALLOWED_REMOTE_IPS=100.64.*
```

Sem o Docker, no `conf/ezbookkeeping.ini`:

```
[mcp]
enable_mcp = true
mcp_allowed_remote_ips = 100.64.*
```

- `mcp_allowed_remote_ips` é uma lista separada por vírgula; `*` vale como curinga (`192.168.1.*`). Com o acesso pelo Tailscale, use a faixa da tailnet (`100.64.*`) ou o IP do Tailscale do celular. Atrás de um proxy no mesmo notebook, o IP visto pelo app é o do proxy: confira o log antes de restringir.
- Depois de mudar, reinicie o app (`docker compose up -d` em `deploy/`).

## 2. Gerar o token MCP

1. Entre no app pelo navegador (HTTPS, veja a seção 3) e abra as configurações do usuário, na parte de sessões e tokens (botão **Gerar Token**).
2. Em **Tipo de Token** escolha **Token MCP**, escolha as ferramentas que ele pode usar (marque as quatro `query_finance_*` e as de consulta da base) e confirme com a senha.
3. Copie o token na hora; ele não é mostrado de novo. Guarde-o só no gerenciador de senhas ou direto no cliente de IA. Nunca em repositório, mensagem ou print.

Tokens MCP criados antes da versão que trouxe as ferramentas `query_finance_*` não as habilitam: gere um token novo.

## 3. Acesso de fora do notebook

O MCP não deve ser exposto em HTTP puro. Use o Tailscale Serve, como em `docs/runbooks/remote-access-tls.md`:

```
tailscale serve --bg --https=443 http://127.0.0.1:8080
```

O endereço do MCP fica `https://<nome-do-notebook>.<tailnet>.ts.net/mcp`. Não use `tailscale funnel`. O celular precisa estar na mesma tailnet (app do Tailscale ligado).

## 4. Conectar no app do Claude (celular)

O Claude no celular usa os conectores já cadastrados na sua conta; o cadastro de um conector personalizado costuma ser feito no Claude pelo navegador ou pelo app desktop, em **Configurações > Conectores > Adicionar conector personalizado**. Os nomes de menu mudam com as versões do app, então confira a ajuda atual do Claude.

1. Endereço do servidor: `https://<nome-do-notebook>.<tailnet>.ts.net/mcp`.
2. Autenticação: envie o token MCP como `Authorization: Bearer <token>`. Se o cliente só aceitar OAuth, ele não serve para este servidor.
3. Se o cliente rodar nos servidores do provedor (e não no celular), ele não alcança a tailnet. Nesse caso use um cliente que chame o MCP a partir do próprio celular ou do notebook; não abra o MCP para a internet só para isso.
4. Abra uma conversa nova, ative o conector e pergunte.

## 5. Perguntas de exemplo

- "Quanto posso gastar este mês?"
- "Como estão meus limites por categoria? Algum estourou?"
- "Como estavam os limites em novembro?" (usa ano e mês)
- "Quando vencem as faturas dos meus cartões e quanto é cada uma?"
- "Como estão minhas metas? Alguma está atrasada?"
- "Quanto preciso guardar por mês para a meta da viagem?"

## 6. Privacidade

- **Os dados consultados vão para o provedor de IA que você conectou** (por exemplo a Anthropic, no Claude), dentro da conversa. Cada resposta de ferramenta inclui nomes de contas, cartões, categorias e metas e os valores. Leia a política do provedor e a conta que você usa (plano, retenção, treino) antes de ligar.
- O app não envia nada por conta própria: só responde quando o cliente chama o MCP com o seu token.
- Consulte só o necessário e evite colar documentos ou extratos na conversa. Veja `docs/runbooks/privacy-lgpd.md` (o que o app guarda e registra; o log de requisição registra o IP e o caminho da chamada, não o corpo).
- O token MCP vale como uma senha de leitura dos dados liberados. Se vazar, desligue-o (seção 7).

## 7. Desligar e revogar

- Revogar um token: nas configurações do usuário (sessões e tokens), apague o token MCP. O cliente perde o acesso na hora.
- Desligar o servidor: `EBK_MCP_ENABLE_MCP=false` (ou `enable_mcp = false`) e reinicie. A rota `/mcp` deixa de existir.
- Troque também o segredo se suspeitar de vazamento do `.env` (`openssl rand -hex 32`, veja `deploy/.env.example`).

## Limites desta entrega

- Só leitura. Lançar gastos pela IA virá depois, com confirmação, `Idempotency-Key` e auditoria (ADR-0008).
- Limites e metas aparecem em reais (BRL). O fuso usado é o enviado pelo cliente (`X-Timezone-Name`); sem ele, o do servidor.
