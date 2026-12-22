# Registrar gasto pelo celular (captura por atalho)

Criado em 22/12/2026 (issue #182). Um atalho no celular manda o texto da notificação do banco para o app, que cria o lançamento. Ele aparece em **Revisar** para você ajustar categoria e conta.

## Endpoint

`POST /api/v1/finance/capture/add.json`

- Cabeçalhos: `Authorization: Bearer <token de API>`, `Content-Type: application/json`, `X-Timezone-Offset: -180`.
- Corpo: `{"text": "Compra aprovada R$ 25,90 em PADARIA", "accountId": "opcional"}`.
- Resposta: `transactionId`, `amount` (centavos), `income`, `comment`, `replayed`.
- Mesmo texto no mesmo minuto vira um lançamento só. Para controlar, envie `Idempotency-Key` (8 a 64 letras, números, `_` ou `-`).
- Sem valor `R$` no texto: erro 400 e nada é criado.

## Token

Gere um token de API em Configurações (ou `POST /api/v1/tokens/generate/api.json` logado) e guarde só no atalho. Quem tem o token lança gastos na sua conta: trate como senha.

## iPhone (Atalhos)

1. Automação pessoal, gatilho "Mensagem" ou "Notificação" do app do banco, executar imediatamente.
2. Ação "Obter conteúdo de URL": URL do app + `/api/v1/finance/capture/add.json`, método POST, corpo JSON com `text` = texto da notificação, cabeçalhos acima.

## Android (Tasker/MacroDroid)

Perfil "Notificação" do app do banco, tarefa "HTTP Request" POST com o mesmo corpo e cabeçalhos; use `%antext` como `text`.

## Limites

- A categoria é genérica ("Outros" ou a primeira): ajuste em Revisar.
- Só reais (moeda padrão). Cartão de crédito não é escolhido sozinho; passe `accountId` para usá-lo.
- O app precisa estar alcançável do celular (Tailscale ou domínio, ver `remote-access-tls.md`).
