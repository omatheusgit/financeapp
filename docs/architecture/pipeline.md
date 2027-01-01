# Pipeline e segurança

> Atualizado em 2027-01-01 · ADR-0005, 0010, 0040, 0050

## Etapas

| Quando | O que roda | Barra o quê |
|---|---|---|
| Todo PR | Segredos (gitleaks), documentação, formatação | merge |
| PR com código | Build, testes, lint, tipos, testes no navegador | merge |
| PR com servidor | Testes de migração e dados também no PostgreSQL | merge |
| PR com código | Vulnerabilidades: `govulncheck` e `npm audit` (produção, alta ou crítica) | merge |
| PR com código | CodeQL (Go, TypeScript, workflows) | merge, se houver alerta novo alto ou crítico (regra dos agentes, não do ruleset) |
| PR em `deploy/` ou no Dockerfile | Sobe o Compose ou a imagem e confere a saúde | só avisa |
| `main` | CI de novo e CodeQL; só com o CI verde, imagem `:main` no GHCR com atestado | publicação |
| Antes de publicar imagem (`main` e release) | Varredura da imagem (grype): alta ou crítica com correção | publicação |
| Notebook | Backup, troca de versão, volta sozinho se não subir | versão com defeito |
| Diário | Release com tag e imagem, se entrou `feat` ou `fix` e o CI está verde | |
| Semanal | CI completo (testes no navegador sobre PostgreSQL), CodeQL, teste de carga, relatório de CVEs do notebook | |

"CI result" é o único check obrigatório. Os workflows usam só ações do GitHub fixadas por commit, com a menor permissão por job, sem runner próprio e sem chave paga.

## Ambientes

| Ambiente | Dados | Como recebe versão |
|---|---|---|
| Notebook (o de verdade) | reais | puxa a imagem `:main` e confere o atestado |
| Amplify (teste, nunca publicado) | fictícios | branch `amplify-test`, build da própria AWS (`docs/runbooks/amplify.md`) |
| Produção na nuvem | não existe | ver abaixo |

## Antes de publicar fora da rede privada

Nenhum item abaixo está pronto. Cada um vira issue quando a publicação for decidida; a hospedagem decidida hoje é notebook e depois OCI (ADR-0017), então ir para a AWS pede uma ADR nova do dono.

- **Acesso:** duas etapas obrigatória, cadastro fechado, limite de tentativas de login conferido atrás do proxy.
- **Borda:** HTTPS com domínio, filtro de requisições (WAF) e registro de acesso.
- **Deploy:** credencial temporária por OIDC do GitHub (nunca chave da AWS guardada no repositório), ambiente `production` com aprovação do dono, mesma imagem já testada (por digest).
- **Infraestrutura em código**, revisada por PR como o resto.
- **arm64:** a imagem só é gerada para amd64; Graviton (AWS) e Ampere (OCI) pedem arm64, em runner ARM do GitHub.
- **Segredos** num cofre do provedor; chave do app nova, diferente da do notebook.
- **Dados:** banco sem endereço público, criptografado, backup com restauração testada fora da máquina; apagar conta de verdade (hoje só marca como apagado).
- **Vigia:** alerta de queda, de erro e de custo.
- **Privacidade:** revisar `docs/runbooks/privacy-lgpd.md` para outras pessoas.

## Limites conhecidos

- Ferramentas de build do npm e a cópia do Amplify ficam fora do portão (a do Amplify tem uma falha alta sem correção publicada); só aparecem no relatório semanal do notebook quando ele usa o osv-scanner.
- Cada build atualiza os pacotes do Alpine. Uma falha grave com correção fora deles para a publicação até ser resolvida; o notebook segue na versão anterior.
- Alertas e correções automáticas do Dependabot estão desligados nas configurações do repositório; só o dono liga.
