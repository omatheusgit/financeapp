# Assistente: regras de humor, texto e comemoração

> O que o assistente diz, a cara que faz e quando comemora. Leia só se mexer nisso.
> Decidido em 2026-12-27 (ADR-0014), definido pelo analista financeiro.

## 4 regras que valem sobre tudo
1. **Sem festa com problema.** Se, depois da ação, sobrar menos que zero, houver conta atrasada ou limite estourado: nada de confete nem pulo, só o cartão curto.
2. **A cara vem do app, não da tela.** No Início vale o estado mais grave do dia (ordem das linhas 1 a 8). Nas outras telas vale o estado da área. "Ótimo" (meta alcançada) usa cara normal; pular é só logo depois de uma ação.
3. **Só diz o que o app calculou.** Sem previsão, promessa ou conselho sem número. Sem frase verdadeira, fica quieto. Dado carregando ou com erro: cara normal, sem balão.
4. **Comemorar é pelo hábito ou pela dívida quitada, nunca pelo gasto.** O texto não sugere que gastar melhorou o saldo.

## Situações (a primeira que valer, de cima para baixo)
| # | Situação | Número que decide | Cara | Texto (até 60) |
|---|---|---|---|---|
| 1 | Não cobre o mês | "Quanto sobra" < 0 | Atenção | Faltam R$ X para cobrir o que já está comprometido. |
| 2 | Conta, fatura ou parcela atrasada | vencidas e não pagas ≥ 1 | Atenção | 1 conta atrasada. Abra Contas a pagar. / N contas atrasadas. Abra Contas a pagar. |
| 3 | 2+ limites estourados | gasto > limite | Atenção | N limites estourados. Veja em Limites. |
| 4 | Meta vencida | data passou sem completar | Atenção | A meta {nome} passou da data prevista. |
| 5 | 1 limite estourado | gasto > limite | Atenção | {categoria} passou R$ X do limite. |
| 6 | Limite perto | 80% a 100% (100% ainda é "perto") | Atenção | {categoria} já usou N% do limite. |
| 7 | Meta fora do ritmo ou sem aporte | regra do app; 30 dias sem aporte | Atenção | Guarde R$ X por mês para chegar em {meta}. |
| 8 | Meta alcançada (nos dias seguintes) | progresso ≥ alvo | Normal | Você alcançou a meta {nome}! |
| 9 | Nada disso, com dados | | Normal | a dica do app, se houver; senão, nada |
| 10 | Sem dados | sem lançamento, meta ou limite | Vazio | convite da tela |

Frase com nome longo que passe de 60: usar a versão sem nome ("1 limite estourado. Veja em Limites."). Valores ocultos (olho): sem número.

## Ações
| Ação | Condição | Cara e festa | Texto |
|---|---|---|---|
| 1º gasto do dia | sem os problemas da regra 1 | Comemora, cheia | Anotado! |
| 1º gasto do dia ou outro | com problema da regra 1 | Normal ou Atenção, curta, sem confete | Gasto anotado. |
| Outros gastos | sem problema | Comemora, curta | Gasto anotado. |
| Gasto estoura o limite | passou a ficar > limite | Atenção, curta | Passou R$ X do limite de {categoria}. |
| Gasto leva o limite a 80% | 80% a 100% | Atenção, curta, sem confete | {categoria} já usou N% do limite. |
| Gasto deixa a sobra negativa | "Quanto sobra" < 0 | Atenção, curta | Faltam R$ X para fechar o mês. |
| Gasto da conta da empresa ou futuro | | curta | Gasto anotado. (não falar de sobra nem limite) |
| Conta paga, ainda há atrasada | atrasadas ≥ 1 | Atenção, curta | Conta paga. Ainda falta 1 atrasada. |
| Pagou a última atrasada | atrasadas = 0, sem sobra negativa nem limite estourado | Comemora, cheia | Atrasadas em dia! |
| 1ª conta paga do dia | sem problema da regra 1 | Comemora, cheia | Conta paga! |
| Pagou a fatura que quita uma compra | 1ª vez; no lugar de "Conta paga!". Com problema da regra 1, curta e sem confete | Comemora, cheia | Compra quitada! {nome}: tudo pago. R$ X por mês deixam de pesar. |
| Conquista achada sem ação (mês fechado, parcela paga pela conta) | só computador, 1 vez | Normal, balão | Conquista nova: {nome}. |
| Guardou em meta ou caixinha | | curta | Guardado! |
| Completou a meta | 1ª vez, sem problema | Comemora, cheia | Meta completa! Você juntou o valor. |
| Entrada ou "Fiado" recebido | sem problema | curta | Entrada anotada. / Recebido. |
| Resgate de caixinha ou poupança | | Normal, sem festa | Resgate anotado. |
| Editar, apagar, importar, desfazer | | nada | |
| Sem internet | | Normal, curta | Anotado. Envio quando a internet voltar. |

"Comemora" com limite estourado vira curta sem confete, mesmo nos casos em que o `ux-vida.md` prevê a cheia (regra 1). É a única mudança pedida ao UX.

## Por tela
- **Limites, Contas a pagar, Metas:** as linhas acima, só da própria área.
- **Assinaturas:** Atenção se uma subiu: "{nome} subiu de R$ X para R$ Y."
- **Projeção:** Atenção se algum mês fica negativo: "Em {mês} o saldo previsto fica negativo."
- **Relatórios:** só comparar **meses fechados**. O mês atual contra o anterior inteiro sempre parece "menor"; sem a mesma faixa de dias, sem balão.

## Cores
Vermelho continua só para saída, dívida, estouro e atraso; verde só para entrada; âmbar só para atenção. A paleta nova não pode usar essas três como cor de enfeite.

## Broto (Investimentos, #627)
Ao toque, uma frase por vez, só com o que está na tela: quantos investimentos há (ou o convite, sem nenhum), o disponível, a data do último valor e de onde vem o valor. Com o olho fechado, sem valor. Nunca indica, ordena ou compara produto, nem fala sozinho (ADR-0041).
