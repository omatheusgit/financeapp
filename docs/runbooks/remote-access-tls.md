# Runbook: acesso remoto e TLS

> **Atualizado:** 2026-12-23 · **Decisões em vigor:** ADR-0001, ADR-0005

O app escuta em HTTP puro dentro do container e o `deploy/compose.yaml` publica a porta só em `127.0.0.1`. Qualquer acesso de fora do notebook (celular, outro computador) **deve terminar TLS antes de chegar ao app**. Senha, token de sessão e dados financeiros nunca podem trafegar em HTTP por uma rede que não seja o próprio notebook.

## Opções aceitas

1. **Tailscale Serve** (preferida): `tailscale serve --bg --https=443 http://127.0.0.1:8080`. O Tailscale cria o certificado e o HTTPS vale só dentro da tailnet. Não use `tailscale funnel` (expõe à internet).
2. **Proxy reverso** (Caddy, nginx) no notebook, com certificado válido, fazendo proxy para `127.0.0.1:8080`. O proxy é quem fica na rede; a porta do app continua em `127.0.0.1`.

Depois, preencha `EBK_SERVER_MOBILE_URL` (no `deploy/.env`) com o endereço `https://…ts.net/` e rode `docker compose up -d`: é o que o QR Code "usar no celular" mostra. Sem isso, ele usa o endereço aberto no navegador e, em `localhost`, só explica o que falta.

Não mude `FINANCEAPP_PORT` nem o bind `127.0.0.1` do compose para "abrir" o acesso: isso publicaria HTTP puro na rede local.

## Postgres e `SSL_MODE=disable`

`EBK_DATABASE_SSL_MODE: disable` é aceitável **só porque** o Postgres fica numa rede Docker `internal: true` (`backend`), acessível apenas pelo container `app`, sem porta publicada e sem rota para fora. Se o banco um dia sair dessa rede (outro host, porta publicada), troque para `require` (ou `verify-full`) e configure o certificado no Postgres.

## HSTS

O app envia `Strict-Transport-Security` quando ele mesmo serve HTTPS (`EBK_SERVER_PROTOCOL=https` com `EBK_SERVER_CERT_FILE` e `EBK_SERVER_CERT_KEY_FILE`) ou quando a conexão chega com TLS. O cabeçalho `X-Forwarded-Proto` é ignorado de propósito, porque um cliente pode forjá-lo. Atrás de Tailscale Serve ou de um proxy, o app continua em HTTP, então **o proxy é quem deve adicionar o HSTS** (no Caddy, `header Strict-Transport-Security "max-age=31536000"`). Só ative HSTS depois de confirmar que o HTTPS funciona, pois o navegador passa a recusar HTTP no domínio.

## Aviso na inicialização

Se `server.http_addr` for um endereço específico que não é loopback, privado nem da faixa do Tailscale (`100.64.0.0/10`) e o protocolo for `http`, o app registra um aviso (`pkg/finance/security`). `0.0.0.0` não gera aviso, pois é o padrão dentro do container e quem decide o que é publicado é o compose.
