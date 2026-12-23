# Direção visual do computador

> **Atualizado:** 2026-12-23 · **Decisões em vigor:** ADR-0002 · **Base:** paleta petróleo, ardósia e âmbar (`docs/design/paleta.md`)
> **Resumo:** cada cor tem um trabalho só, o painel é uma grade de 3 vagas por fileira que sempre fecha, e existe um só submenu, as abas no topo do conteúdo. Onde este arquivo e `paleta.md` divergirem, vale este. Celular fica de fora.

Os valores das telas propostas são fictícios. O conteúdo do painel (quais blocos e quais contas) vem do parecer do analista financeiro; aqui está como ele aparece.

## 1. Cor dos ícones

**A regra em uma frase: petróleo é o que você ganha ou gasta, ardósia é onde o dinheiro está ou por onde ele passa, e âmbar nunca é ícone de categoria, só aviso.**

O selo tem **fundo claro e desenho colorido**, nunca fundo cheio. Fundo cheio fica só para o botão principal.

| O que o selo mostra | Cor | Claro (fundo / desenho) | Escuro (fundo / desenho) |
|---|---|---|---|
| Categoria de saída ou de entrada, principal ou subcategoria; meta; viagem | petróleo | `#e1eff2` / `#0b7a8f` | `#17303a` / `#4cc3d9` |
| Categoria de transferência (inclui pagamento de fatura e pró-labore) | ardósia | `#e9edf0` / `#3d5a6c` | `#272d32` / `#a9bcc8` |
| Conta, cartão, poupança ou caixinha sem logo | ardósia | igual | igual |
| Marca (Nubank, Inter, iFood, Netflix) ou imagem enviada pela pessoa | a arte da marca | fundo `#f3f7f8` | fundo `#202024` |

- **Logo de marca não ocupa o selo inteiro.** Fica no centro: 24 px no selo de 36, 22 px no de 32, 18 px no de 28, com raio 7. Assim a cor forte do banco identifica a conta sem pesar mais que o resto da lista.
- **Desenho sempre preenchido**, da mesma família (Material Design Icons), nunca de contorno. No menu lateral, contorno é o item normal e preenchido é o item ativo.
- Contraste do desenho com o fundo: de 4,3:1 a 7,1:1 (o mínimo para ícone é 3:1).
- A cor vem do **tipo**, nunca do id, do valor, do nome ou da posição na lista. Subcategoria tem o mesmo tipo da categoria, então tem a mesma cor.
- Quem diferencia uma categoria da outra é o **desenho** do ícone e o nome. Com 15 categorias e 3 cores, a cor nunca conseguiria.
- A cor guardada em cada categoria ou conta deixa de aparecer na tela. O dado continua no banco. O campo "Cor" sai dos formulários de categoria e de conta no computador, porque escolher uma cor que não aparece confunde.
- Cinza `#8e8e93` só para item oculto ou desativado.
- Tamanhos do selo: 36 px (listas e blocos), 32 px (tabelas), 28 px (menus e seletores). O ícone ocupa 20, 18 e 16 px.

Para programar (`src/lib/tone.ts`): trocar `getCategoryTone(id)` por duas funções, `getCategoryTone(type: CategoryType)`, que devolve `slate` para `Transfer` e `primary` para o resto, e `getAccountTone()`, que devolve sempre `slate`. Movimentação sem categoria usa o tipo da movimentação. `accent` deixa de ser um tom de selo e a classe `ebk-tone--accent` sai de `tone-badge.scss`.

## 2. Cores de gráficos, barras, cartões e avisos

**Cada cor tem um trabalho só:**

| Cor | Claro | Escuro | Significa | Onde aparece |
|---|---|---|---|---|
| Petróleo | `#0b7a8f` | `#4cc3d9` | principal | botão, link, item ativo, barra normal, série única de gráfico |
| Ardósia | `#3d5a6c` | `#4a6578` | apoio | barra de apoio; o selo de conta e de transferência usa os tons da seção 1 |
| Âmbar | `#f2b134` | `#f2b134` | atenção: está perto, falta fazer algo | barra entre 80% e 100%, conta que vence em até 3 dias, aviso |
| Vermelho | `#c62a2f` | `#ff6369` | dinheiro que saiu, dívida, limite estourado, conta atrasada | número, e a barra do limite estourado |
| Verde | `#047857` | `#2fc18f` | dinheiro que entrou | só número |

**Números não mudam:** valor de saída é sempre vermelho e valor de entrada é sempre verde, em toda lista, tabela, bloco e rótulo de gráfico. Transferência usa a cor normal do texto. Petróleo e ardósia valem para selos, barras e gráficos.

Âmbar como texto ou ícone solto não tem contraste no claro: usar `#8a5a00` no claro e `#f2b134` no escuro. Aviso sempre leva ícone e texto; a cor nunca informa sozinha.

**A única exceção ao "vermelho só em número"** é a barra do limite estourado e o texto da conta atrasada. Verde não tem exceção: barra de limite saudável é petróleo, não verde.

### Gráficos

| Gráfico | Cor |
|---|---|
| Entra e sai (painel e Relatórios > Mês a mês) | entrou `#0b7a8f` / escuro `#4cc3d9`; saiu `#8aa5b5` / escuro `#6b8798`. No mês em que saiu mais do que entrou, a barra de saiu fica âmbar. |
| Uma série só (comparar dias, gasto por dia, patrimônio) | petróleo. Nunca vermelho em bloco. |
| Mapa de calor | rampa do fundo do cartão até petróleo, como já é |
| Divisão por categoria | barras horizontais, todas em petróleo, da maior para a menor. É o padrão no lugar da pizza. |
| Pizza ou rosca, se a pessoa escolher | 4 maiores e "Outros". Claro: `#085d6e` `#0b7a8f` `#3f9aab` `#7fbcc8`, Outros `#c3ced5`. Escuro: `#4cc3d9` `#37a3b8` `#2a8497` `#1f5f6e`, Outros `#4a6578`. Vão de 2 px entre fatias, nome e % ao lado. |
| Fluxo (Sankey) | entradas petróleo, saídas ardósia clara (a cor de "saiu"), "Sobrou" `#085d6e` / escuro `#9fe0ec`; faixas com 25% de opacidade da cor de origem |

Entra e sai não usa verde e vermelho por dois motivos: em bloco cheio eles dominam a tela, e quem não distingue verde de vermelho perde o gráfico. Os números ao lado continuam verdes e vermelhos. O par escolhido foi conferido em simulação de daltonismo (diferença mínima de 15 no claro e no escuro; o mínimo aceito é 8). A cor de "saiu" tem contraste baixo no claro (2,6:1), por isso **os valores ficam sempre escritos** nas barras ou numa tabela junto.

Regras comuns a todo gráfico:
- Entra e sai em **barras lado a lado, saindo da mesma linha de base**, entrou à esquerda. Não uma para cima e outra para baixo.
- Barra de 8 a 44 px conforme o espaço, canto de 4 px só na ponta de cima, 2 px entre o par e no mínimo 16 px entre um mês e outro. Se não couber, mostrar menos meses, os mais recentes.
- Um valor muito maior que os outros é cortado no teto e leva o valor escrito em cima. Teto: o segundo maior, quando o maior passa de 2,5 vezes ele.
- Começa no primeiro mês com lançamento. Com menos de 3 meses, mostrar só os que existem, alinhados à esquerda. Mês sem dado no começo não ocupa espaço.
- Fonte do app (`var(--ebk-font-family)`) em eixo, legenda e dica: 12 px, cor de texto secundário. O ECharts não herda a fonte: passar em `textStyle.fontFamily`.
- Linhas de grade horizontais, 1 px, `#e4ecef` no claro e `#2a2a2f` no escuro. Sem grade vertical e sem borda.

### Barras de progresso

6 px de altura, pontas redondas, trilho `#e1eef1` no claro e `#26343a` no escuro.

| Situação | Cor da barra | Texto à direita |
|---|---|---|
| Limite até 80% | petróleo | "sobra R$ 133,20", cor de texto secundário |
| Limite de 80% a 100% | âmbar | "sobra R$ 40,00", com o ícone de atenção |
| Limite estourado | vermelho, cheia | "passou R$ 1.650,00", vermelho |
| Meta e caixinha | petróleo sempre; ao completar, petróleo com ícone de concluído | "faltam R$ 500,00" |

O selo "Estourou" sai: a barra vermelha e "passou R$" já dizem. Hoje o mesmo item avisa quatro vezes.

### Cartões e superfícies

| Superfície | Claro | Escuro |
|---|---|---|
| Fundo da página | `#f3f7f8` | `#0b0b0d` |
| Cartão | `#ffffff`, sombra `0 1px 2px rgba(22,34,42,.06)` | `#161618`, sem sombra |
| Cartão dentro de cartão | `#f3f7f8` | `#202024` |
| Item selecionado, botão secundário | `#e1eff2` com texto `#0b7a8f` | `#17303a` com texto `#4cc3d9` |
| Linha divisória | `#e4ecef` | `#2a2a2f` |

- Sai o cinza neutro (`#ececec`, `#f5f5f5`) dos cartões de Limites, Contas e faturas e Relatórios.
- Saem os degradês e manchas de luz dentro dos cartões. Cartão tem cor lisa.

### Avisos

- Um só modelo: superfície do cartão, ícone à esquerda na cor do estado (petróleo para informação, `#8a5a00` ou âmbar para atenção, vermelho para erro), texto na cor normal, ação à direita. Sai o amarelo cheio.
- Humor no painel: Preocupado em vermelho, Atenção em `#8a5a00` ou âmbar, Bem e Ótimo em petróleo.
- "Novo acesso" fica no topo do conteúdo, empurrando a página, nunca flutuando por cima.
- Limite estourado não gera aviso flutuante ao abrir o painel. O aviso aparece uma vez, na hora em que a pessoa lança o gasto que estourou.

## 3. Grade do painel

**Cada fileira tem 3 vagas. Bloco Normal ocupa 1, bloco Largo ocupa 2. O que faltar numa fileira é dividido entre os blocos dela, então nunca sobra buraco.**

A pessoa escolhe só a ordem e, em alguns blocos, Normal ou Largo. O app calcula a largura, em 12 colunas:

| Blocos na fileira | Larguras |
|---|---|
| Normal, Normal, Normal | 4, 4, 4 |
| Normal, Largo (ou o inverso) | 4, 8 (ou 8, 4) |
| Normal, Normal | 6, 6 |
| Um bloco só, Normal ou Largo | 12 |

Montagem, na ordem da lista:
1. Colocar cada bloco na fileira atual enquanto couber em 3 vagas. Se não couber, abrir outra fileira.
2. Se a última fileira tiver um só Normal e a anterior tiver três Normais, passar o último da anterior para ela. Ficam 6, 6 e 6, 6.
3. Aplicar as larguras da tabela.

Isso substitui posição livre (`x`, `y`, `w`, `h`): o painel salvo passa a ser uma lista de `{ type, size, settings }`. Todo bloco precisa ficar bom em 4, 6 e 12 colunas; os que aceitam Largo, também em 8.

**Altura:** todas as fileiras são iguais. Altura = (altura da janela − 64 da barra − 32 de margens − 40 da faixa − 16 × 2 de vãos) ÷ 2, com mínimo de 288 px e máximo de 420 px. Duas fileiras cabem sem rolar em 1366x768 (300 px), 1440x900 (366 px) e 1920x1080. Com três ou mais fileiras a página rola, e isso não precisa de aviso. Abaixo de 1280 px de largura, cada fileira tem 2 vagas; abaixo de 960 px, 1.

**Nada é cortado:** a lista mostra só os itens que cabem inteiros, no máximo 5 na altura mínima e 7 na máxima, e "Ver todas" leva ao resto. Item de lista tem no mínimo 46 px; item de Limites, 52 px. Com 12 colunas, a lista usa duas colunas quando houver mais itens do que cabem em uma.

### Blocos

| Bloco | Padrão, na ordem | Tamanhos | O que mostra |
|---|---|---|---|
| Quanto sobra no mês | 1 | Normal | valor de 30 px, valor por dia, barra dividida (sobra petróleo, cartão ardósia clara, contas ardósia) e 3 linhas |
| Contas a vencer | 2 | Normal, Largo | nome, quando vence, valor; atrasadas primeiro |
| Limites | 3 | Normal, Largo | estourados primeiro, com barra |
| Meu mês | 4 | Normal, Largo | o que saiu, barrinhas por dia e 3 linhas |
| Saldo das contas | 5 | Normal | logo, nome, grupo (Para gastar, Guardado, Empresa, Cartão), valor |
| Últimas movimentações | 6 | Normal, Largo | nome, dia e conta, valor |
| Calendário de gastos | não, primeiro da lista para adicionar | Normal, Largo (inicial) | gasto de cada dia, sem centavos |
| Entra e sai | não | Normal, Largo | 3 meses no Normal, 6 no Largo |
| Onde você mais gasta | não | Normal | categorias com barra petróleo |
| Patrimônio | não | Normal, Largo | linha com área a 15%; absorve Resumo de Ativos |
| Movimentações não conferidas | só aparece para quem usa conferência | Normal | contagem por conta |

- **Sobra negativa:** o número vira "Faltam R$ 1.370,39", em vermelho, com "para cobrir o que já está comprometido" e a barra toda vermelha. O valor por dia some.
- **Barrinhas de Meu mês:** uma por dia, petróleo a 55%, hoje a 100%; dia sem gasto é um traço de 2 px. Clicar no dia abre a lista daquele dia.
- **Limites sem nenhum limite cadastrado:** mostra Onde você mais gasta com o atalho "Definir limite".
- **Bloco sem dados:** uma frase e um link, no centro. Sem ilustração dentro de bloco.

### Faixa do dia, no lugar do bloco Dica do dia

Uma linha de 40 px acima da grade, sem cartão: rosto de 28 px, humor com o motivo em peso 600 ("Preocupado: 4 limites estourados"), divisória, **uma** frase, a ação dela ("Já lancei") e, à direita, Personalizar e Adicionar gasto. Se faltar largura, a frase corta com reticências e aparece inteira ao passar o mouse. Sem frase no dia, fica só o humor. A faixa é fixa: não é bloco e não sai no Personalizar.

**Botões flutuantes saem do painel.** Adicionar gasto continua sendo o maior botão da tela, agora na faixa, sem cobrir nada. Como ele já está ali, o "+" da barra de cima some no Início; nas outras telas ele aparece com o texto "Adicionar".

### Onde contestei o analista

- "Últimas movimentações encolhe primeiro": não. Um bloco menor que os outros quebra a grade. Se faltar vaga, ele sai inteiro.
- Calendário ocupa dois blocos: não precisa. No Normal ele mostra dia e valor sem centavos, e continua legível.
- "Resumo de Ativos" e "Evolução do patrimônio": viram um bloco, Patrimônio.
- As barrinhas de gasto por dia ficaram legíveis em 346 px de largura, então o calendário segue opcional.

## 4. Personalizar

A tela mostra um mapa do painel, não os blocos de verdade. Cada cartão tem alça, ícone, nome, uma frase, Normal ou Largo (se o bloco aceitar) e o X. À direita, 300 px com "Blocos para adicionar".

- **Adicionar:** clicar no "+" põe o bloco no fim. Ele some da lista da direita, então não existe bloco repetido. "Duplicar" sai do menu.
- **Mover:** arrastar pela alça ou pelo cartão. A grade se recalcula durante o arraste e mostra o lugar com contorno petróleo de 2 px. No teclado: foco na alça, setas movem uma posição.
- **Remover:** o X devolve o bloco à lista da direita. Sem confirmação, porque basta adicionar de novo.
- **Salvar, Cancelar e Restaurar padrão** ficam na linha do título, com texto. Saem os ícones da barra de cima. Sair com mudança não salva pergunta antes.
- Importar, exportar e as opções de cada bloco (contas, título) ficam em um menu de três pontos.
- Sai o aviso "esta home vai rolar".

**Quem já salvou um painel:** ordenar os blocos por `y`, depois `x`; largura 8 ou mais vira Largo, se o bloco aceitar; trocar os que saíram (Hoje e Mapa de calor viram Calendário; Dezembro, Este mês e Gastos do mês viram Meu mês; Resumo de Ativos e Evolução viram Patrimônio); manter só o primeiro de cada tipo; Dica do dia sai da lista, porque virou faixa. O formato antigo continua sendo lido.

**Teste que decide se a grade fica:** para todas as listas de 1 a 5 blocos entre Normal e Largo, e para sequências de adicionar, mover e remover, a soma das larguras de cada fileira é 12 e nenhum bloco tem conteúdo maior que a própria altura em 1366x768.

## 5. Submenu

**Um padrão: abas de texto no topo do conteúdo. A segunda coluna some das telas que têm abas.** Uma tela é uma aba; tudo o que só muda o que se vê na mesma tela é filtro.

Ordem fixa, de cima para baixo:
1. **Linha de abas**, 48 px: abas à esquerda, ação da tela à direita ("Novo limite", "Importar"). A aba ativa é o título da tela; o título repetido dentro do cartão sai.
2. **Linha de filtros**, 36 px, só quando houver: mês com setas, tipo, Filtros, e busca à direita.
3. **Conteúdo.**

| Tela | Hoje na segunda coluna | Vai para |
|---|---|---|
| Movimentações | Lista, Calendário, Galeria | abas |
| | Tipo de movimentação | filtro na linha 2 |
| | Meses | mês com setas; clicar no nome abre a lista de meses, "Todos" e data personalizada |
| | Movimentações por página | rodapé da tabela, ao lado das páginas |
| Bancos e cartões | Patrimônio, o que deve, o que tem | três cartões de resumo no topo |
| | Tipos de conta | uma lista só, com um grupo por tipo e o total no cabeçalho do grupo. Arrastar para ordenar continua, dentro do grupo |
| Gráficos | Análise por categoria, tendência, ativos | seletor de três partes na linha 2 |
| | Tipo de gráfico, ordem, o que mostrar | três seletores na linha 2 |

**Configurações** mantém a coluna lateral: tem muitas páginas, não tem abas e por isso não há menu duplo. O Explorador, que está fora do menu, fica como está.

Estados da aba: normal em cor secundária, peso 500; ao passar o mouse, cor de texto; ativa, cor de texto, peso 700 e linha de 3 px em petróleo; foco com contorno de 2 px em petróleo. São links, com `aria-current="page"`. Os botões em pílula saem.

## 6. Nomes e agrupamento

**"Contas" servia para duas coisas. Agora nenhuma palavra do menu se repete:** Bancos e cartões é onde o dinheiro está; Contas a pagar é o que vence.

| Menu hoje | Menu novo | Abas |
|---|---|---|
| Início | Início | sem abas |
| Movimentações | Movimentações | Lista, Calendário, Comprovantes, Revisar |
| Contas | **Bancos e cartões** | Saldos, Patrimônio |
| Contas e faturas | **Contas a pagar** | Do mês, Parcelas, Assinaturas, Me devem |
| Limites | Limites | Do mês, Viagens |
| Metas e caixinhas | Metas e caixinhas | Metas, Caixinhas |
| Relatórios | Relatórios | Resumo, Projeção, Gráficos, Compra × pagamento |

- **Metas e caixinhas:** um item no menu, duas abas. Não empilhei as duas na mesma tela porque são tarefas diferentes: meta é um valor a alcançar, caixinha é dinheiro que já existe e precisa ser conferido com o banco. Empilhadas, a de baixo ficaria escondida.
- **Viagens fica em Limites:** as duas respondem "quanto posso gastar". Meta responde "quanto quero guardar".
- **"Me devem"** no lugar de "A receber", que dentro de Contas a pagar se contradizia. São compras suas que outra pessoa vai devolver.
- "Conta" continua no formulário de lançamento, com o sentido de conta do banco.
- Os endereços das telas não mudam. Lista, Calendário e Comprovantes usam o `pageType` 0, 1 e 2 que já existe. O menu lateral mantém ícones, grupos e ordem.
- O celular lê os mesmos nomes de `src/lib/menu_sections.ts`: a troca aparece lá também. Conferir se cabem em 360 px.

### O que tem em cada menu e submenu

| Menu | Aba | O que a pessoa faz ali |
|---|---|---|
| Início | sem abas | vê o resumo e adiciona gasto |
| Movimentações | Lista | vê, busca e edita tudo o que entrou e saiu |
| | Calendário | vê o gasto de cada dia |
| | Comprovantes | vê as fotos anexadas |
| | Revisar | confere os lançamentos recentes |
| Bancos e cartões | Saldos | vê e cadastra contas, poupança e cartões |
| | Patrimônio | vê o que tem menos o que deve, ao longo do tempo |
| Contas a pagar | Do mês | vê e paga faturas e contas fixas |
| | Parcelas | vê o que ainda falta pagar de cada compra |
| | Assinaturas | vê o que se repete e o que subiu de preço |
| | Me devem | vê o que outras pessoas vão devolver |
| Limites | Do mês | define e acompanha quanto gastar por categoria |
| | Viagens | define o orçamento de uma viagem |
| Metas e caixinhas | Metas | define quanto juntar e até quando |
| | Caixinhas | confere o dinheiro guardado e o rendimento |
| Relatórios | Resumo | compara meses, dias e categorias |
| | Projeção | vê os próximos meses |
| | Gráficos | monta gráficos por categoria, conta e período |
| | Compra × pagamento | compara quando comprou com quando pagou |
| Configurações | coluna lateral | perfil, segurança, categorias, tags, modelos, dados e preferências |

## 7. Medidas

| Item | Valor |
|---|---|
| Barra de cima / menu lateral | 64 px de altura / 248 px de largura |
| Margem do conteúdo | 16 px em cima e embaixo, 24 px nos lados |
| Vão entre cartões e entre linhas da página | 16 px |
| Espaço interno do cartão | 16 px |
| Título do cartão até o conteúdo | 12 px |
| Raio | cartão 16; selo de 36 px 11, de 32 px 10, de 28 px 8; campo e filtro 10; botão em pílula |
| Botão | 40 px; em linha de abas 36; em linha de lista 32 |
| Linha de tabela / cabeçalho do dia | 44 a 48 px / 32 a 36 px |

| Texto | Tamanho / linha | Peso |
|---|---|---|
| Número principal do bloco | 30 / 36 | 700, espaço entre letras −0,02em |
| Número de resumo no topo da tela | 22 / 28 | 700 |
| Aba | 16 / 20 | 500, ativa 700 |
| Título do cartão | 15 / 20 | 600 |
| Texto e nome de item | 14 / 20 | 500, valor 600 |
| Texto de apoio, link do cartão, filtro de linha | 13 / 18 | 500, link 600 |
| Legenda, data, segunda linha do item | 12 / 16 | 500 |

Mínimo de 12 px; a única exceção é 11 px nos dias das barrinhas e no calendário Normal. Valores sempre com algarismos tabulares e alinhados à direita. Texto secundário: `#5a6b75` no claro, `#a3adb3` no escuro.

| Estado | Como fica |
|---|---|
| Passar o mouse em linha clicável | fundo "cartão dentro de cartão" |
| Pressionado | a mesma cor, sem mudar de tamanho |
| Foco pelo teclado | contorno de 2 px em petróleo, afastado 2 px |
| Desativado | 40% de opacidade |
| Carregando | esqueleto com a forma do conteúdo, na cor do trilho |
| Valores ocultos (olho) | "R$ •••" na mesma cor e no mesmo lugar; barras e gráficos ficam |

## Referências

Copilot Money (um número principal e o que precisa de ação logo abaixo), Simplifi (quanto sobra acima do detalhe), Mobills no computador (cartões em linha), Organizze (contas com logo do banco), YNAB (pendência antes de análise) e Monarch (abas nos relatórios). Capturas de divulgação, reunidas em 19/12/2026.
