# ADR-0006: Caixinhas: conferência do valor, aportes com data, CDI e impostos

- **Status:** proposta
- **Data:** 2026-12-19T17:40-03:00
- **Decidido por:** Claude, seguindo o plano aprovado (seções 3, 4 e 11) e as fontes oficiais pesquisadas em 17/12/2026
- **Substitui:** nenhuma
- **Afeta:** `pkg/finance/savings`, `pkg/finance/rates` (#90), `pkg/finance/taxrules` (#91), `src/views/desktop/finance/SavingsPage.vue`

## Contexto

O plano define as caixinhas assim: "você digita o valor atual; o sistema compara com o esperado e sugere rendimento ou retirada. Você confirma, porque um número sozinho não prova qual foi"; "cada aporte guarda a data, para mostrar quanto já passou dos 30 dias"; "rendimento diário é estimativa, com a taxa do Banco Central". O MVP já criou `finance_savings_box` (uma caixinha = uma conta da base + como ela rende). Faltava a conferência, os aportes, a taxa e os impostos (issues #89, #90 e #91).

## Decisão

1. **O saldo da conta da base é a verdade.** A caixinha não guarda saldo próprio. Aportes, retiradas e rendimentos são movimentações comuns da base, então o extrato, os relatórios e o painel continuam certos.
2. **Conferência (#89).** O dono digita o valor que o banco mostra. O app compara com o saldo registrado e com o esperado (saldo + rendimento estimado). Mais dinheiro sugere rendimento (a outra opção é um aporte não lançado); menos dinheiro sugere retirada. Ao confirmar, o app cria a movimentação na base: entrada na categoria "Rendimentos" para rendimento, transferência para aporte ou retirada. Cada conferência fica em `finance_savings_check`, com o valor digitado, o saldo, o esperado e o id da movimentação criada. Se o saldo mudou entre comparar e confirmar, a confirmação é recusada.
3. **Aportes com data (#89).** Os aportes são lidos das movimentações da conta (transferência de entrada, entrada que não é rendimento confirmado, saldo inicial). Retiradas saem primeiro dos aportes mais antigos (PEPS), a ordem que os bancos usam no resgate de renda fixa. O rendimento confirmado não vira aporte.
4. **Taxa (#90).** CDI diário (série 12 da API SGS do Banco Central), buscado uma vez por dia e gravado no banco; a tela nunca consulta a API. Sem resposta do BC, vale o último valor gravado, com a data dele. A série só tem dias úteis e serve de calendário.
5. **Impostos (#91).** Tabelas no código, com norma e vigência: IOF regressivo do Decreto 6.306/2007 (96% no 1º dia até 0% no 30º); IR regressivo da Lei 11.033/2004 (22,5%, 20%, 17,5%, 15%); poupança isenta; LCI, LCA, CRI, CRA e LIG com 5% de IR só para títulos emitidos e integralizados a partir de 01/01/2027 (Lei 15.588/2026, arts. 36, 38 e 40). LCA, CRA e CRI têm alíquota zero de IOF (Decreto 6.306/2007, art. 32, §2º, V e VI). Cada aporte conta como um título emitido na data do aporte.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Saldo próprio da caixinha, separado da conta | Dois números para o mesmo dinheiro; o extrato e os relatórios ficariam errados. |
| Lançar o rendimento sozinho, sem confirmação | O plano pede confirmação: a diferença pode ser um aporte ou uma retirada não lançados. |
| Consultar a API do BC ao abrir a tela | Tela lenta e quebrada quando o BC cai; a pesquisa de 17/12 recomenda gravar uma vez por dia. |
| Pedir a data de emissão de cada título | Mais um campo em cada aporte. Nas caixinhas e CDBs de liquidez diária cada aporte é um título novo; renovação automática ainda espera regulamentação da Receita. |

## Consequências

- O valor estimado e os impostos são estimativas e a tela diz isso. O valor que vale é o que o dono confirma.
- Uma retirada maior que os aportes restantes é tratada como saída de rendimento.
- Quando a Receita regulamentar a Lei 15.588/2026 (renovação automática, compensação), entra uma regra nova na tabela, sem apagar a antiga.
- Se o dono apagar uma movimentação criada por uma conferência, o registro da conferência fica, mas o saldo volta.

## Atualização 2026-12-20: saldo inicial da caixinha

- Ao criar a caixinha, o dono pode informar o saldo inicial ("valor que eu já tinha antes de usar o app") e, opcionalmente, a data. Os campos `initialBalance` (centavos) e `initialUnixTime` (0 = agora) só valem na criação; ao editar uma caixinha existente com `initialBalance > 0` a API recusa.
- O valor vira uma transação base de ajuste de saldo (`MODIFY_BALANCE`, sem categoria, comentário "Saldo inicial da caixinha <nome>"). Não tem conta de origem. O ajuste de saldo não entra nas estatísticas de receita e despesa, então os relatórios não mudam.
- Na base, `Amount` do ajuste é o novo saldo e `RelatedAccountAmount` é a diferença; `Movements` lê `RelatedAccountAmount`, então o ajuste conta como primeiro aporte (lote), com data `initialUnixTime`, e alimenta IOF, IR e a estimativa de rendimento.
- `initialBalance` é o valor a somar: o saldo novo é o saldo atual da conta mais o valor informado. A base só aceita o ajuste em conta sem transações; se falhar, a linha da caixinha é apagada e o erro volta (sem caixinha pela metade).
- Um aporte posterior pela conferência continua perguntando de qual conta o dinheiro saiu; essa pergunta vale só para dinheiro colocado depois da criação.

## Atualização 2026-12-27: quando o dinheiro pode sair (#423)

- A caixinha guarda a regra de resgate: não informada (padrão), liquidez diária, carência (dias contados de cada aporte) ou vencimento (data única). O app não presume: sem a regra, não afirma que dá para sacar.
- O IOF e o IR do resgate são calculados sobre o valor estimado menos o principal, dividido entre os aportes abertos, para a conta fechar com o número da tela.
- Poupança sai a qualquer momento (Lei 8.177/1991, art. 12), mas o rendimento desde o último aniversário de cada depósito não é pago e fica fora do valor para sacar.
