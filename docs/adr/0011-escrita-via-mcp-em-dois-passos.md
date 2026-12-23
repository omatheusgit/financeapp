# ADR-0011: Escrita via MCP em dois passos

- **Status:** aceita
- **Data:** 2026-12-23T12:00-03:00
- **Decidido por:** dono do projeto (pedido de lançar gastos conversando), registrado por Claude
- **Substitui:** o item 3 e parte das consequências do ADR-0008 (o resto do ADR-0008 continua valendo)
- **Afeta:** `pkg/mcp`, `src/consts/mcp.ts`

## Contexto

O dono quer lançar gastos conversando com um cliente de IA. O `add_transaction` da base salvava direto (`dry_run` opcional), sem proteção contra repetição e sem trilha de auditoria, e havia `delete_transaction`.

## Decisão

1. `add_transaction` **nunca salva**: valida e devolve uma prévia (com possíveis duplicatas no mesmo dia) e um `confirmation_id` que expira em 15 minutos.
2. `confirm_transaction` recebe só o `confirmation_id` e salva **uma única vez**: o id é a chave de idempotência (#175), gravada na mesma transação do banco, e o lançamento vai para a auditoria com `source: mcp` (#177). Usa a mesma permissão de `add_transaction`.
3. A IA **não apaga**: `delete_transaction` deixa de ser registrado. O bit de permissão fica reservado.
4. Prévias pendentes ficam só em memória (limite por usuário): reiniciar o app as descarta.

**Limite:** o servidor não tem como provar que uma pessoa disse "sim". Um modelo pode chamar as duas ferramentas seguidas. A trava real é o cliente de IA pedir permissão antes de `confirm_transaction`. A ferramenta é marcada com `_meta["anthropic/requiresUserInteraction"]`, e o Claude Code pergunta em toda chamada, mesmo com regra de liberação ou modo automático. Outros clientes ignoram a marca: **nunca libere essa ferramenta automaticamente** neles.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| `dry_run` opcional | O padrão salvava; bastava o modelo esquecer o parâmetro. |
| Prévias em tabela no banco | Migração e limpeza para dados que valem 15 minutos. |
| Permissão nova para confirmar | Preparar sem confirmar não serve para nada. |

## Consequências

- Tokens MCP com `add_transaction` passam a ter `confirm_transaction`, sem gerar de novo.
- Compra parcelada não é suportada pela IA; é lançada no app.
- Editar ou apagar um lançamento é só no app.
