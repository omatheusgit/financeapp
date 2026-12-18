# ADR-0005: Imagem própria no GHCR e atualização automática com rollback

- **Status:** proposta
- **Data:** 2026-12-18T05:30-03:00
- **Decidido por:** Claude, seguindo o plano aprovado (seções 9 e 10); aguarda o merge do Matheus
- **Substitui:** nenhuma
- **Afeta:** `.github/workflows/image.yml`, `scripts/update/`, `deploy/systemd/`, `deploy/compose.yaml` (via `FINANCEAPP_IMAGE`)

## Contexto

O plano pede: uma imagem e um deploy; "tudo verde: entra sozinho e gera a imagem assinada"; e "atualização com defeito volta à versão anterior com os dados intactos". Até aqui o `deploy/compose.yaml` usava a imagem do upstream (`mayswind/ezbookkeeping:2.2.0`), que não tem nenhum módulo do financeapp. O notebook nunca roda runner do GitHub, então o build tem que acontecer no Actions e o notebook só puxa.

As migrações do financeapp são aditivas (ADR-0003) e rodam quando o servidor sobe (`auto_update_database`). Logo, a versão anterior continua funcionando num banco que já recebeu as migrações da nova.

## Decisão

1. Cada push na `main` (fora docs) gera `ghcr.io/omatheusgit/financeapp:main` e `:sha-<commit>`, com atestado de proveniência do GitHub (`actions/attest-build-provenance`). Só a `main` publica (o job recusa outra branch, inclusive num disparo manual); código de PR nunca chega ao registro.
2. No notebook, `scripts/update/update.sh` (timer diário às 03:30) resolve a tag para um digest, confere o atestado com `gh attestation verify`, faz backup, troca o `FINANCEAPP_IMAGE` do `deploy/.env` para o digest e recria só o container `app`, esperando o healthcheck. Se não ficar saudável, volta ao digest anterior. Se nem o anterior subir, para e mostra o comando de restauração do backup feito antes.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Watchtower | Atualiza sem backup, sem verificar atestado e sem rollback; o projeto também foi arquivado. |
| Build no notebook | Vai contra "o notebook nunca é runner" e deixa o notebook lento. |
| Cosign com chave própria | Exige guardar mais uma chave. O atestado do GitHub é keyless e o `gh` já está no notebook. |
| Restaurar o backup automaticamente no rollback | Restaurar apaga o banco atual. Como as migrações são aditivas, voltar a imagem basta; a restauração fica manual e só para o caso raro de a versão anterior também falhar. |

## Consequências

- O app no notebook passa a ter os módulos do financeapp assim que o Matheus ativar o timer (ou rodar o script uma vez).
- O build da imagem roda os testes de novo dentro do Dockerfile (cerca de 15 a 25 minutos por merge). No repositório público os minutos são grátis; se ele voltar a ser privado, trocar o gatilho para `workflow_dispatch` ou um agendamento diário (ver ADR-0004).
- Toda migração precisa continuar aditiva; uma migração destrutiva quebraria o rollback e exige ADR própria.
- Os backups de antes da atualização usam o prefixo `financeapp-preupdate` e têm rotação própria: o `backup.sh` guarda os `BACKUP_KEEP` mais novos de cada prefixo, então um backup diário nunca apaga um de atualização, nem o contrário.
