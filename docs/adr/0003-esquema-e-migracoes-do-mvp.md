# ADR-0003: Esquema do MVP e migrações numeradas com goose

- **Status:** proposta
- **Data:** 2026-12-17T18:05-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Claude (thread "Criar migrações do banco do MVP"), a partir do plano aprovado por Matheus; aguarda revisão dele no PR
- **Substitui:** nenhuma (formaliza a linha "migrações numeradas com goose" do plano e do `pkg/finance/AGENTS.md`)
- **Afeta:** `pkg/finance/migrations`, `pkg/finance/*`, `cmd/database.go`, `pkg/datastore/database.go`

## Contexto

O ezBookkeeping cria e atualiza as próprias tabelas com `Sync2` do xorm, a partir das structs Go. Isso serve para a base, mas não registra versão, não tem volta e esconde o que muda em cada release.

O plano pede, para os módulos novos, arquivos SQL numerados por data, com ida e volta, aplicados em ordem e registrados no banco, com `goose`. Também pede que o esquema só cresça: nada é apagado ou renomeado sem uma decisão própria.

O MVP precisa guardar o que a base não tem: banco de cada conta, fechamento e vencimento de cada cartão e a fatura do mês, parcelas, contas fixas com "Pago?", limites por categoria, metas e caixinhas. Contas (Nubank, Itaú, Bradesco), vários cartões e as caixinhas continuam sendo contas da base, para não duplicar saldo.

Produção usa PostgreSQL. O teste local e os testes automáticos usam SQLite.

## Decisão

1. As tabelas dos módulos financeiros vêm de migrações `goose` em `pkg/finance/migrations/sql/`, embutidas no binário. A base continua com `Sync2`. A tabela de controle é `finance_schema_version`.
2. As migrações rodam dentro do `updateAllDatabaseTablesStructure` (`cmd/database.go`), logo depois do sync da base. Ou seja, rodam:
   - ao subir o servidor, quando `auto_update_database = true` (padrão);
   - no comando `ezbookkeeping database update`, que é o passo recomendado antes de trocar a versão em produção.
3. **A cada versão nova:** faça o backup, suba o binário ou a imagem nova e rode `database update` (ou só reinicie). O goose aplica, em ordem, só os arquivos que ainda não constam em `finance_schema_version`. Rodar de novo não faz nada. Com PostgreSQL, uma trava de sessão (advisory lock) garante que só uma cópia do app aplica as migrações quando várias sobem juntas.
4. **Só adicionar.** A seção `Up` de uma migração só cria tabela, coluna ou índice. Coluna nova `NOT NULL` precisa de `DEFAULT`. Apagar, renomear ou mudar tipo exige uma ADR própria, citada no arquivo com `-- finance:allow-destructive ADR-NNNN`, e só acontece numa versão posterior à que parou de usar o dado. Um teste (`TestMigrationFilesAreAdditive`) barra o PR que não seguir isso.
5. **Um SQL só para PostgreSQL e SQLite.** Tipos portáveis (`BIGINT`, `INTEGER`, `SMALLINT`, `VARCHAR`, `BOOLEAN`), sem autoincremento: as chaves são geradas no app com `uuid.Container.GenerateUuid`, como a base faz. MySQL não é suportado pelos módulos financeiros e o app avisa com erro claro.
6. A seção `Down` existe para desenvolvimento e para desfazer uma versão que acabou de falhar. Em produção, o caminho normal é corrigir para frente com uma migração nova.
7. Nome dos arquivos: `<AAAAMMDDHHMMSS>_<módulo>_<descrição>.sql`. Cada módulo só lê as próprias tabelas.

## Esquema do MVP

Dinheiro sempre em centavos (`BIGINT`). Todas as tabelas têm `uid` e as datas são Unix em segundos, como na base. Não há chave estrangeira, como na base; a ligação é feita no código do módulo.

| Módulo | Tabela | Para quê | Regras no banco |
|---|---|---|---|
| accounts | `finance_account_profile` | Banco da conta (`institution_code`: `nubank`, `itau`, `bradesco`...) e se é pessoal ou da empresa (`owner_scope`) | 1 linha por conta da base |
| cards | `finance_card_settings` | Dia de fechamento e de vencimento de cada cartão | dias entre 1 e 31 |
| cards | `finance_card_statement` | Fatura de um cartão num mês: datas, valor fechado, pago, transferência de pagamento | 1 fatura por cartão por mês |
| installments | `finance_installment_plan` | Compra parcelada: total, quantidade (`count`), já pagas, entrada, cartão ou conta, categoria, meta | total > 0, já pagas ≤ quantidade |
| installments | `finance_installment_entry` | Cada parcela criada como lançamento da base | parcela N de um plano existe 1 vez só |
| bills | `finance_recurring_bill` | Conta fixa: valor previsto, dia, início e fim | dia entre 1 e 31 |
| bills | `finance_recurring_bill_occurrence` | A conta fixa num mês, com "Pago?", valor pago e lançamento | 1 por conta por mês |
| limits | `finance_category_limit` | Limite mensal por categoria, válido a partir de um mês | valor > 0 |
| goals | `finance_goal` | Meta: alvo, já guardado antes, data, separar dinheiro (opcional, desligado) | alvo > 0 |
| goals | `finance_goal_contribution` | Pix, boleto ou compra ligado a uma meta | um lançamento conta para 1 meta só |
| savings | `finance_savings_box` | Configuração da caixinha (que é uma conta da base): tipo de rendimento, taxa em pontos-base, tributação, liquidez | taxa ≥ 0 |

Exemplos com dados fictícios:

- Geladeira de R$ 3.599,00 em 18x com 10 pagas: um `finance_installment_plan` (`total_amount = 359900`, `count = 18`, `already_paid = 10`). A parcela 11 vira um `finance_installment_entry` de `19994`; rodar o job de novo esbarra no índice único e não cria outra.
- Limite de Mercado de R$ 500: `finance_category_limit.amount = 50000`. Se mudar para R$ 600 em março, entra uma linha nova válida a partir de março; os meses anteriores continuam com R$ 500.
- Caixinha a 100% do CDI: conta da base + `finance_savings_box` com `yield_kind = 'cdi_percent'` e `yield_rate_bp = 10000`. Rendimento diário, IOF e IR ficam para depois do MVP, em migrações novas.

Valores de tipo e situação (`status`, `yield_kind`, `tax_kind`, `owner_scope`) são validados no Go, não com `CHECK` no banco, porque no SQLite mudar um `CHECK` exige recriar a tabela, o que quebraria a regra de só adicionar.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| `Sync2` do xorm também nos módulos (como o protótipo de parcelas) | Sem versão nem volta; o que muda fica implícito na struct |
| SQL separado por banco (PostgreSQL e SQLite) | Dobra cada arquivo; com tipos portáveis e chave gerada no app um arquivo serve |
| `golang-migrate` | Funciona, mas o plano já escolheu `goose`, que tem trava no PostgreSQL e roda embutido |
| Colunas novas na tabela `account` da base | Mexe no core do upstream e complica atualizar a base |

## Consequências

- Quem atualizar a versão só precisa rodar `database update` (ou reiniciar com o padrão). O log mostra quais versões entraram.
- O protótipo de parcelas (PR #18) deixa de criar tabela com `SyncTables` e passa a gerar `PlanId` e `EntryId` no app.
- Bancos de teste em que o protótipo já criou `finance_installment_plan` precisam apagar essas duas tabelas (dados fictícios) antes de atualizar; a migração falha de propósito em vez de aceitar uma tabela com formato antigo.
- Um arquivo só de SQL limita o uso a recursos comuns aos dois bancos. Se um dia precisar de algo exclusivo do PostgreSQL, isso pede uma ADR.
- Toque no upstream: `cmd/database.go` (chamada das migrações) e `pkg/datastore/database.go` (método `SqlDB` para entregar a conexão ao goose).
