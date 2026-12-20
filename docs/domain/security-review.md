# Revisão de segurança antes dos dados reais

> **Atualizado:** 2026-12-18 · Issue #82 · Base: ezBookkeeping v2.2.0 neste repositório
> Plano, seção 7: "Antes de usar dados reais, conferir na base: algoritmo de senha, tokens e chave secreta. Cadastro fechado. 2FA opcional no MVP."

## Resultado

Pode usar dados reais no notebook, acessando só por `127.0.0.1` (e depois pelo Tailscale), desde que o `deploy/.env` tenha chave secreta e senha do banco geradas com `openssl rand -hex 32`. O que estava frágil e dava para corrigir sem mexer no núcleo da base foi corrigido neste PR. O resto está abaixo, com o motivo de ficar como está.

## O que foi conferido

| Item | O que a base faz | Situação |
|---|---|---|
| Senha | PBKDF2-SHA256, chave de 48 bytes, sal por usuário (`utils.EncodePasswordWithIterations`). Contagem de iterações guardada por usuário em `user.password_hash_iterations` (0 = legado, 10.000). | **Corrigido (#122):** hashes novos (cadastro, troca e redefinição de senha, CLI) usam 600.000 iterações (OWASP). Usuários antigos continuam entrando com 10.000 e são regravados com 600.000 no próximo login bem-sucedido; se a regravação falhar, o login segue e o servidor registra um aviso. Custo: cerca de 0,18 s de CPU por verificação de senha (medido em 4 vCPUs); o limite de tentativas continua checado antes do hash. |
| Tokens de login | Token textual criptografado (AES-GCM) com a `secret_key`; cada sessão tem um segredo aleatório guardado em `token_record`, então sair ou revogar no app invalida a sessão. Tokens JWT antigos só aceitam HMAC com o segredo da sessão. Validade de 30 dias. | Ok. A segurança depende da `secret_key`. |
| Chave secreta | Sem `secret_key`, a base usa o valor público `ezbookkeeping` e só mostra um aviso. A mesma chave criptografa os segredos do 2FA. | **Corrigido:** em modo produção o servidor agora se recusa a subir com chave vazia, padrão, de exemplo (`change-me`) ou com menos de 32 caracteres (`pkg/finance/security`). O compose já exigia a variável. |
| Cadastro | Aberto por padrão na base | Fechado no `deploy/compose.yaml` (`EBK_USER_ENABLE_REGISTER=false`). Se ficar aberto, o servidor avisa no log ao subir. |
| 2FA | Disponível (TOTP + códigos de recuperação) | Opcional no MVP, como no plano. Passa a obrigatório antes de qualquer acesso fora do Tailscale. Se for desligado na configuração, o servidor avisa. |
| Limite de tentativas | 5 falhas por minuto por IP e por usuário | Ok. **Corrigido:** zerar esse limite agora impede o servidor de subir em produção. |
| Recuperar senha por e-mail | Ligado por padrão, mas sem SMTP configurado | **Corrigido:** desligado no compose (`EBK_AUTH_ENABLE_FORGET_PASSWORD=false`). Sem e-mail ele não funcionava; desligado, some uma rota pública. |
| Cabeçalhos HTTP | O servidor não enviava cabeçalhos de segurança | **Corrigido (#153):** todas as respostas levam `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`, `Cross-Origin-Opener-Policy`, `Content-Security-Policy` (sem scripts inline nem `eval`) e, só em conexão HTTPS, `Strict-Transport-Security`. Se algo quebrar após uma atualização, `content_security_policy = report_only` (ou `off`) em `[server]` (`EBK_SERVER_CONTENT_SECURITY_POLICY`) e reiniciar. Efeito colateral: o gráfico personalizado e o script de importação personalizado (usam `eval` em iframe) não funcionam com a política ativa. O token de login segue em `localStorage`; a CSP é a mitigação, mover para cookie fica como proposta separada. |
| Portas | Compose publica só em `127.0.0.1` | Ok. Nada exposto na rede local nem na internet. |
| API token e MCP | Desligados por padrão; MCP desligado no compose | Ok. O servidor avisa se forem ligados. |
| Isolamento entre logins | Toda tabela tem `uid` e o `uid` vem do token (`c.GetCurrentUid()`) | Ok. Os 32 handlers de `pkg/finance` usam `GetCurrentUid()`; nenhum lê `uid` do corpo. O caso 7 dos casos de referência testa isso na base real. |
| Segredos no Git | `.env`, chaves, bancos e backups no `.gitignore`; gitleaks a cada push | Ok (auditoria de 17/12 sem achados). |
| Backup | Arquivo leva o `deploy/.env` (com a chave); cópia para o Google Drive só criptografada com `age` | Ok. Sem a chave do `age`, o backup no Drive é ilegível. |

## Fica para depois (não bloqueia o uso no notebook)

1. ~~**Iterações de senha:**~~ feito (#122), ver tabela acima.
2. **Dependências do front-end:** `npm audit` (18/12) aponta vue-i18n 11.4.17 (sanitização de HTML em traduções), dompurify via monaco-editor, e vite/terser (só afetam o build e o servidor de desenvolvimento, que não roda no deploy). Nenhum é explorável no uso atual (traduções são do próprio repo, servidor de desenvolvimento não é exposto), mas vale atualizar em PR separado. O `govulncheck` não rodou aqui por falta de acesso a `vuln.go.dev`; o CI tem CodeQL e o Dependabot cobre Go.
3. **Proxy confiável:** `trusted_proxy_ips` confia em redes privadas (inclui a rede do Docker), então o limite por IP pode ser contornado com `X-Forwarded-For` por quem já alcança a porta. O limite por usuário continua valendo. Ao configurar o Tailscale (#13), restringir `EBK_SECURITY_TRUSTED_PROXY_IPS` ao proxy usado.
4. **Imagem do deploy:** o compose ainda usa a imagem original `mayswind/ezbookkeeping:2.2.0`, que não tem os módulos financeiros nem a trava da chave. A imagem própria vem com o PR #120; até lá, a proteção da chave depende do `.env` bem preenchido.
5. **Sessão de 30 dias:** razoável para um usuário no próprio celular. Se o iPhone for perdido, encerrar as outras sessões nas configurações do usuário (lista de dispositivos e sessões).

## Checklist antes do primeiro dado real

- [ ] `deploy/.env` com `POSTGRES_PASSWORD` e `EBK_SECURITY_SECRET_KEY` gerados por `openssl rand -hex 32`, guardado no gerenciador de senhas.
- [ ] Primeiro usuário criado com `EBK_USER_ENABLE_REGISTER=true`, depois voltar para `false` e reiniciar.
- [ ] Senha longa (gerenciador de senhas).
- [ ] Backup diário criptografado rodando e uma restauração de teste feita (`docs/runbooks/backup.md`).
- [ ] 2FA: opcional agora; obrigatório antes de abrir para fora do Tailscale.
