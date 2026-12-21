# ADR-0009: Conferência de fatura de cartão em PDF

- **Status:** aceita
- **Data:** 2026-12-21T12:00-03:00
- **Decidido por:** Claude, a partir da issue #93
- **Substitui:** nenhuma
- **Afeta:** `pkg/finance/statementcheck`, `cmd/webserver.go` (uma rota), telas de faturas (`src/views/*/finance/BillsPage.vue`), `go.mod`

## Contexto

O dono quer conferir o PDF da fatura do cartão com o que está lançado no app, achando compras que faltam, lançamentos que sobram e valores diferentes. Não há chave de API paga nem se quer enviar a fatura para fora da máquina. Um cliente de IA poderá chamar a conferência depois, pelo MCP.

## Decisão

1. A conferência é determinística e roda toda no servidor: leitura da camada de texto do PDF com a biblioteca Go pura `github.com/ledongthuc/pdf` (licença BSD de 3 cláusulas), um analisador de linhas e uma comparação com os lançamentos do cartão. Nenhuma API externa, nenhum arquivo gravado, nenhum conteúdo ou valor nos logs.
2. Rota `POST /api/v1/finance/cards/statement-check.json` (multipart: `accountId`, `year`, `month`, arquivo `statement`). Só lê: não cria nem altera nada. O PDF fica em memória; limite de 10 MB e verificação do cabeçalho `%PDF-`.
3. O período da fatura vem do módulo `cards` (`StatementPeriod`) e os lançamentos pela interface `Ledger` dele. Só despesas e estornos contam; transferências (o pagamento da fatura) não.
4. O analisador é genérico e tolerante: data `dd/mm`, `dd/mm/aaaa` ou `dd MMM`, descrição e valor no formato BRL (`1.234,56`; crédito com `-` antes ou depois, ou `CR`). Marcadores de parcela (`PARC 03/10`, `03/10`) viram número e total da parcela e não são lidos como data. Totais e cabeçalhos são ignorados; "pagamento recebido" vira `payment` e fica fora da comparação.
5. A comparação casa mesmo valor em centavos e data até 3 dias de diferença (data da compra contra data do lançamento). A data mais próxima decide; a semelhança da descrição só desempata. Cada lançamento casa no máximo uma vez. O que sobra com descrição parecida e valor diferente vai para "valor diferente"; o resto é "falta no app" ou "sobra no app".
6. A tela só mostra o resultado. Criar lançamentos a partir da fatura fica para outra decisão.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Enviar o PDF a um modelo de IA | Custa, exige chave e a fatura sairia da máquina. |
| Um leitor por banco | Cada banco muda o layout; o custo de manutenção é alto para um app pessoal. |
| OCR local | Pesado, depende de binário externo e erra valores. Fica como evolução. |

## Consequências

- PDFs escaneados (sem camada de texto) não são aceitos; a resposta diz "PDF sem camada de texto".
- Faturas protegidas por senha ou corrompidas dão erro claro.
- O layout varia por banco: se um banco imprimir a linha de outro jeito (valor no meio, várias colunas), a linha pode ser ignorada. A tela mostra quantas linhas foram lidas para o dono perceber.
- Descrição vazia no lançamento não ajuda a achar "valor diferente"; nesse caso a diferença aparece como falta e sobra.
- OCR ou IA podem entrar depois como camada opcional, sem mudar a rota nem o formato da resposta.
