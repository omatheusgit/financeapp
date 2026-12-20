# Runbook: desempenho

> **Atualizado:** 2026-12-20 · **Decisões em vigor:** ADR-0001, ADR-0002

Como medir e proteger a velocidade do financeapp, principalmente no iPhone. Três coisas: orçamento de tamanho do bundle, Lighthouse manual e tempo da API.

## 1. Orçamento do bundle (`npm run perf:budget`)

Depois de `npm run build`, o script `scripts/perf/bundle-budget.mjs` lê `dist/` e mede, em bytes gzip:

| Métrica | O que é |
|---|---|
| `mobileInitialJsGzip` | JS que `mobile.html` carrega no início (scripts e modulepreload) |
| `totalCssGzip` | soma de todos os `.css` |
| `largestChunkGzip` | maior arquivo JS (fora o service worker) |

Os limites ficam em `scripts/perf/budget.json` (medido em 2026-12-20 + 10%). O script imprime uma tabela e sai com código 1 se algo passar do limite.

Medido em 2026-12-20 (commit desta mudança):

| Métrica | Medido | Limite |
|---|---|---|
| `mobileInitialJsGzip` | 917,9 KiB | 1009,7 KiB |
| `totalCssGzip` | 246,2 KiB | 270,8 KiB |
| `largestChunkGzip` | 979,8 KiB | 1077,8 KiB (`monaco-editor`, só abre no editor de código) |

Se o crescimento for intencional, rode `node scripts/perf/bundle-budget.mjs --update` e explique o motivo no PR. Não suba o limite só para o CI passar.

Linha a adicionar no job de frontend do CI, depois do passo de build (o arquivo de workflow é do dono):

```yaml
      - run: npm run perf:budget
```

## 2. Lighthouse manual (perfil mobile)

Suba o app (`docs/runbooks/local-wsl.md`) e rode, com Chrome instalado:

```sh
npx lighthouse http://localhost:8080/mobile --form-factor=mobile --screenEmulation.mobile \
  --throttling-method=simulate --only-categories=performance,pwa --view
```

Sem linha de comando: Chrome DevTools > Lighthouse > Mobile > Performance. Use janela anônima e sem extensões.

Meta: **LCP < 2,5 s** no perfil mobile padrão (4x CPU slowdown, 4G lento). Anote o resultado no PR quando mexer em bundle, fontes, imagens ou na tela inicial. A tela de login e a tela inicial (já logado) dão números diferentes; meça as duas.

## 3. Tempo da API

Meta: **p95 < 300 ms** por endpoint no notebook, com os dados de teste de `scripts/seed/`.

O app registra cada requisição quando `log_request = true` (padrão). Cada linha termina com o tempo, no formato `status errorCode uid ip método caminho Nms`. Para o p95 por caminho a partir do log:

```sh
grep -E ' [0-9]+ms$' log/ezbookkeeping.log \
  | awk '{ms=$NF; sub(/ms$/,"",ms); print $(NF-1), ms}' \
  | sort -k1,1 -k2,2n \
  | awk '{p[$1]=p[$1]" "$2; n[$1]++} END {for (k in n) {split(p[k],a," "); i=int(n[k]*0.95); if (i<n[k]*0.95) i++; print k, n[k]" req, p95="a[i]"ms"}}' \
  | sort -t= -k2 -n -r | head -15
```

No Docker: `docker compose logs app | ...` no lugar de `grep` sobre o arquivo. A resposta fica sem gzip se `enable_gzip = false`; se houver proxy na frente, ligue a compressão lá.

## 4. Consultas no PostgreSQL (EXPLAIN)

Verificado em 2026-12-20 com PostgreSQL 16, esquema criado por `ezbookkeeping database update` (inclui as migrações de `pkg/finance/migrations`) e dados fictícios gerados por SQL: 2 usuários, 60 mil lançamentos cada (cerca de 3 anos, ~1.700 por mês), 16 contas, 30 parcelamentos, 20 contas recorrentes com 36 meses de ocorrências, 15 limites.

| Consulta (tela) | Plano | Tempo |
|---|---|---|
| Lançamentos de um mês, 50 mais recentes (início, Detalhes) | index scan `IDX_transaction_uid_deleted_time` | 0,08 ms |
| Totais de despesa por categoria no mês (Estatísticas) | index scan `..._uid_deleted_time` + HashAggregate | 0,5 ms |
| Lançamentos de uma conta (Contas) | index scan `..._account_id_time` | 0,04 ms |
| Gasto por categoria no mês (Limites) | index scan `..._category_id_time` | 0,2 ms |
| Ocorrências de contas recorrentes do mês | bitmap scan `idx_..._uid_period` | 0,12 ms |
| Parcelamentos e parcelas | seq scan (30 linhas) e bitmap scan `uqe_..._plan_number` | < 0,03 ms |
| Contas, limites | seq scan (8 e 15 linhas) | < 0,06 ms |
| Relatório do histórico inteiro (3 anos, um usuário) | seq scan em `transaction` (59 mil linhas) + HashAggregate | 19 ms |

Seq scans: só em tabelas minúsculas (o planejador prefere varrer 8 a 30 linhas) e no relatório sem filtro de período, que lê o histórico todo por definição. Nenhuma tabela de `pkg/finance` ficou sem índice para a consulta principal de listagem, então **nenhum índice novo foi criado**. Se uma tela nova filtrar por outra coluna, repita o teste antes de decidir; índices novos entram como migração aditiva (ADR-0003).

Para repetir: suba um PostgreSQL local, rode `ezbookkeeping database update` com `EBK_DATABASE_TYPE=postgres` e as variáveis `EBK_DATABASE_*`, popule volume com SQL próprio (ou `scripts/seed/` para um volume pequeno) e use `EXPLAIN (ANALYZE, BUFFERS)`. Nunca rode contra dados reais.

## Cache offline da API (PWA)

O service worker guarda respostas GET de uma lista fixa de endpoints no cache `financeapp-api-v1` (200 entradas, 35 dias) e limpa o cache ao sair, ao trocar de usuário e em qualquer 401. Ver `src/sw.ts` e `src/lib/offline_cache.ts`. Escritas offline não são enfileiradas: falham com aviso (a fila depende de idempotência de requisição, issue #175).
