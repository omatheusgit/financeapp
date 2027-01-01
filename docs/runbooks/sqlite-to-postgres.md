# Runbook: levar o banco SQLite para o PostgreSQL

> **Atualizado:** 2027-01-01 · **Decisões em vigor:** ADR-0003, ADR-0017
> **Resumo:** `database copy-from-sqlite` copia todas as tabelas para um PostgreSQL vazio. O arquivo SQLite só é lido.

Use ao mudar o app do notebook (SQLite) para a montagem do `deploy/compose.yaml` (PostgreSQL), no notebook ou na nuvem.

Testado direto no binário, com dados fictícios, comparando as respostas do app nos dois bancos. **Dentro do Docker ainda não foi testado:** faça um ensaio com uma cópia antes.

## Antes

- Faça um backup (`backup.md`) e **pare o app antigo**, para nada entrar depois da cópia.
- No `deploy/.env` do destino, use a mesma `EBK_SECURITY_SECRET_KEY` do app antigo.
- `FINANCEAPP_IMAGE` tem de ser a imagem deste repositório (`update.md`), na mesma versão do app antigo ou mais nova.
- Numa pasta `~/importar`, deixe o `ezbookkeeping.db` e a pasta `storage`, legíveis pelo usuário 1000.

## Copiar

Na raiz do repositório, com o banco de destino ainda sem uso:

```bash
run="docker compose -f deploy/compose.yaml --env-file deploy/.env run --rm -v $HOME/importar:/import:ro app"
$run /ezbookkeeping/ezbookkeeping database copy-from-sqlite --source /import/ezbookkeeping.db
$run cp -r /import/storage/. /ezbookkeeping/storage/
docker compose -f deploy/compose.yaml --env-file deploy/.env up -d --wait
```

O comando mostra quantas linhas copiou por tabela. Ele não copia nada se o destino já tiver dados, se faltar uma tabela ou coluna no destino, ou se uma linha falhar.

## Conferir

Entre no app e compare saldos, faturas, metas e o "Quanto sobra" com o app antigo. Guarde o SQLite até ter certeza: voltar é ligar o app antigo, e o que foi lançado no novo não volta junto.
