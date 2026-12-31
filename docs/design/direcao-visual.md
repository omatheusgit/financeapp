# Direção visual

> **Atualizado:** 2026-12-27 · **Decisões em vigor:** ADR-0002 · **Base:** `paleta.md`, `ux-vida.md` e o protótipo (artboards `Assistentes*`; o escuro escolhido é o `EscuroC`)
> **Resumo:** azul, lima e creme (50/30/20), uma turma de seis assistentes, telas que se montam no celular e abrem na hora no computador, e comemoração curta. A seção 0 é o visual com vida e vale sobre o resto. As seções 1 a 7 são do computador; a 8 diz o que muda no celular. Onde este arquivo e `paleta.md` divergirem, vale este.

Os valores das telas propostas são fictícios. Nas seções 1 a 8, "petróleo" é o azul `#2f4cc0` e "ardósia" é o azul-marinho `#27306b`.

## 0. Visual com vida

`ux-vida.md` diz **quando** algo se mexe e **onde** o assistente aparece. `assistente-regras.md` diz o que ele fala e quando comemora. Aqui está **como** ele é e se move. Uma tela não inventa cor, duração, curva nem personagem.

### Cores e fonte

O claro está aprovado. O escuro tem **paleta própria**, não é o claro escurecido; o padrão é a C, cinza neutro (escolha do dono, com o Gemini e três avaliadores que não sabiam a preferência dele): sem cor cheia e sem branco puro, cor só onde informa. **Os valores das cores ficam só nesta tabela**: para trocar de paleta, muda-se aqui e nas variáveis do tema, em nenhum outro lugar.

| Papel | Claro | Escuro (C) |
|---|---|---|
| Fundo / cartão (50) | `#f6f4ee` / `#ffffff` | `#0f141a` / `#161c24`, borda de 1 px `#2a333f`, sem sombra |
| Texto / apoio | `#1b1a2e` / `#62607a` | `#d3dae3` / `#8b96a5` |
| Marca: links / barras (30) | `#2f4cc0` | `#7aa7d9` / `#5f8cc0` |
| Barra em destaque no gráfico | `#d6f34c` | `#c2dcf8` |
| Cartão principal (saldo) | `#2f4cc0` | `#1b2838`, borda `#34486a` |
| Ação principal (20), fundo / texto | `#d6f34c` / `#1b1a2e` | `#3f6fa8` / `#f0f4f8` |
| Valor que sobra | selo `#d6f34c` | sem selo, `#e3e9f0` |
| Fundo suave / trilho da barra | `#e6eafa` / `#ebe8df` | `#212a35` / `#242d38` |
| Saída / entrada, só em números | `#c62a2f` / `#047857` | `#e0847f` / `#6dbb8d` |
| Âmbar, só atenção | `#f2b134` | `#cf9f52` |
| Linha de conta atrasada | sem fundo | `#e0847f` a 11% |
| Comemoração: fundo / confete | `#2f4cc0` | `#14263d` / `#5aa2f0`, `#f0f4f8`, `#f48fb1`, `#f5c451` |

No escuro, a comemoração e o confete são o único momento de cor viva. Contraste conferido: texto 12,2:1, apoio 5,7:1, botão 4,7:1, atrasada 5,4:1.

Fredoka 700 em título e número grande; Plus Jakarta Sans no texto. Cartões com cantos de 24 px; botões em pílula. Ícones de banco ficam nas cores da marca.

### A turma

Seis assistentes planos: cinco desenhados pelo Gemini e escolhidos pelo dono, cada um com um acessório de trabalho, e o Broto, um vaso com um broto, a partir do protótipo aprovado (ADR-0041). Substituem o consultor (`FinanceMascot.vue`, `public/img/mascot/`). As cores deles nunca viram cor de ícone, barra ou número. SVG inline, `viewBox="0 0 120 120"`, grupos `.eyes`, `.mouth`, `.acc` e `.zz`.

| Assistente | Acessório | Área |
|---|---|---|
| Moeda | óculos | Início, Movimentações |
| Porquinho | gravata | Metas e caixinhas |
| Cartão | crachá | Bancos e cartões, Menu, Configurações |
| Caixinha | prancheta | Contas a pagar, Limites |
| Nota | caneta | Relatórios |
| Broto | folhas novas | Investimentos |

No escuro, o desenho e o rosto são os mesmos e as cores são as mesmas do claro, um pouco mais suaves (escolha do dono), por variável no SVG:

| Variável | Claro | Escuro |
|---|---|---|
| `--p-moeda` | `#e5a92c` | `#d4b059` |
| `--p-porco` | `#df7890` | `#cc7d92` |
| `--p-cartao` | `#2d93a8` | `#6390a8` |
| `--p-caixa` | `#c67c4e` | `#b8815c` |
| `--p-nota` | `#3c946b` | `#62a08a` |
| `--p-luz` | `#f6f4ee` | `#d8dee6` |
| `--p-azul` | `#2f4cc0` | `#6a84cc` |
| `--p-lima` | `#d6f34c` | `#b5c27a` |
| `--p-alerta` | `#f2b134` | `#c99a55` |
| `--p-traco` | `#1b1a2e` | igual; o "zz" usa `--p-luz` |

Humores: normal, atenção (selo âmbar com "!"), comemorando e vazio (dormindo). O movimento de cada um (parado, toque, carregando, comemorando, vazio) está em `movimento.css`, junto dos SVGs; só `transform` e `opacity`. Atenção balança 3° a cada 2,4 s.

### Assistente solto

Um por vez, **sem cartão nem quadrado em volta**. O cartão principal fica só com números.

| Item | Celular | Computador |
|---|---|---|
| Tamanho | 48 px (toque de 44 no mínimo) | 56 px |
| Canto padrão | inferior esquerdo, 8 px da borda, acima da barra | inferior direito, 24 px |
| Passo | 40 px a cada 20 a 30 s | 120 px |
| Corredor | não há: fica solto | não há: fica solto |

- **Solto (ADR-0024 e 0032):** arrasta para qualquer lugar (no celular, acima da barra), fica onde for solto e o app lembra. No fim da rolagem há um espaço do tamanho dele.
- Some ao rolar (160 ms) e volta 600 ms depois; some com formulário, folha ou campo em foco.
- Balão ao toque, ou sozinho em atenção (uma vez por dia por assunto). Fecha em 6 s ou no "×". Cartão com borda, canto de 16 px, 12,5 px em peso 700, até 310 px, texto e ações na mesma linha; "Guardar" em texto.
- Guardado: aba de 14 px na borda, com toque de 44 px.
- Comemoração curta é o próprio assistente com o balão. A turma inteira só aparece na abertura, no login, no carregamento e, se a tela pedir, na comemoração cheia.

### Movimento

Só posição, escala e opacidade. Curva de entrada `cubic-bezier(.2,.8,.3,1.2)`; de deslize e barras `cubic-bezier(.2,.8,.2,1)`.

| Peça | Duração | De onde |
|---|---|---|
| Bloco chegando (celular) | 240 ms, atraso de 30 ms por passo, até 5 passos | 14 px abaixo, escala 0,98 |
| Troca de aba ou tela (celular) | 220 ms | 26 px ao lado |
| Folha de lançar | 300 ms | de baixo |
| Barra crescendo (celular) | 500 ms (deitada), 450 ms (em pé) | zero |
| Número principal | 500 ms, só quando mudou | valor anterior |
| Pressionar | 120 ms | escala 0,94 |
| Tema | 200 ms | cores |
| Abertura | até 800 ms, um toque pula | turma caindo |
| Comemoração cheia | entra em 300 ms, fecha em 1,8 s | 36 confetes por 1,7 s |
| Comemoração curta | 2,5 s (4 s com "Lançar outro") | 8 confetes sobre o assistente |

Com `prefers-reduced-motion`, nada se mexe, o confete some e a comemoração vira o balão.

## 1. Cor dos ícones

**A regra em uma frase: petróleo é o que você ganha ou gasta, ardósia é onde o dinheiro está ou por onde ele passa, e âmbar nunca é ícone de categoria, só aviso.**

| O que o selo mostra | Cor | Selo claro (fundo / ícone) | Selo escuro (fundo / ícone) |
|---|---|---|---|
| Categoria de saída ou de entrada, principal ou subcategoria | petróleo | `#2f4cc0` / `#ffffff` | `#9db0ff` / `#101536` |
| Categoria de transferência (inclui pagamento de fatura e pró-labore) | ardósia | `#27306b` / `#ffffff` | `#414a8c` / `#ffffff` |
| Conta, cartão, poupança ou caixinha sem logo | ardósia | igual | igual |
| Meta e viagem | petróleo | igual | igual |
| Marca (Nubank, Inter, iFood, Netflix) | a arte da marca | sem fundo próprio | sem fundo próprio |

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
| Petróleo | `#2f4cc0` | `#9db0ff` | principal | botão, link, item ativo, barra normal, série única de gráfico |
| Ardósia | `#27306b` | `#414a8c` | apoio | selo de conta e de transferência |
| Âmbar | `#f2b134` | `#f2b134` | atenção: está perto, falta fazer algo | barra entre 80% e 100%, conta que vence em até 3 dias, aviso |
| Vermelho | `#c62a2f` | `#ff6369` | dinheiro que saiu, dívida, limite estourado, conta atrasada | número, e a barra do limite estourado |
| Verde | `#047857` | `#2fc18f` | dinheiro que entrou | só número |

**Números não mudam:** valor de saída é sempre vermelho e valor de entrada é sempre verde, em toda lista, tabela, bloco e rótulo de gráfico. Transferência usa a cor normal do texto. Petróleo e ardósia valem para selos, barras e gráficos.

Âmbar como texto ou ícone solto não tem contraste no claro: usar `#8a5a00` no claro e `#f2b134` no escuro. Aviso sempre leva ícone e texto; a cor nunca informa sozinha.

**A única exceção ao "vermelho só em número"** é a barra do limite estourado e o texto da conta atrasada. Verde não tem exceção: barra de limite saudável é petróleo, não verde.

### Gráficos

| Gráfico | Cor |
|---|---|
| Entra e sai (painel e Relatórios > Mês a mês) | entrou `#2f4cc0` / escuro `#9db0ff`; saiu `#a9b2d8` / escuro `#6d77a8`. No mês em que saiu mais do que entrou, a barra de saiu fica âmbar. |
| Uma série só (comparar dias, gasto por dia, patrimônio) | petróleo. Nunca vermelho em bloco. |
| Mapa de calor | rampa do fundo do cartão até petróleo, como já é |
| Divisão por categoria | barras horizontais, todas em petróleo, da maior para a menor. É o padrão no lugar da pizza. |
| Pizza ou rosca, se a pessoa escolher | 4 maiores e "Outros". Claro: `#22389a` `#2f4cc0` `#5a72d0` `#9fadde`, Outros `#cfd2e0`. Escuro: `#9db0ff` `#7f92e6` `#5c6fc0` `#434f8f`, Outros `#414a8c`. Vão de 2 px entre fatias, nome e % ao lado. |
| Fluxo (Sankey) | entradas petróleo, saídas ardósia clara (a cor de "saiu"), "Sobrou" `#22389a` / escuro `#c7d2ff`; faixas com 25% de opacidade da cor de origem |

Entra e sai não usa verde e vermelho por dois motivos: em bloco cheio eles dominam a tela, e quem não distingue verde de vermelho perde o gráfico. Os números ao lado continuam verdes e vermelhos. O par escolhido foi conferido em simulação de daltonismo (diferença mínima de 15 no claro e no escuro; o mínimo aceito é 8). A cor de "saiu" tem contraste baixo no claro (2,6:1), por isso **os valores ficam sempre escritos** nas barras ou numa tabela junto.

Regras comuns a todo gráfico:
- Entra e sai em **barras lado a lado, saindo da mesma linha de base**, entrou à esquerda. Não uma para cima e outra para baixo.
- Barra de 8 a 44 px conforme o espaço, canto de 4 px só na ponta de cima, 2 px entre o par e no mínimo 16 px entre um mês e outro. Se não couber, mostrar menos meses, os mais recentes.
- Um valor muito maior que os outros é cortado no teto e leva o valor escrito em cima. Teto: o segundo maior, quando o maior passa de 2,5 vezes ele.
- Começa no primeiro mês com lançamento. Com menos de 3 meses, mostrar só os que existem, alinhados à esquerda. Mês sem dado no começo não ocupa espaço.
- Fonte do app (`var(--ebk-font-family)`) em eixo, legenda e dica: 12 px, cor de texto secundário. O ECharts não herda a fonte: passar em `textStyle.fontFamily`.
- Linhas de grade horizontais, 1 px, `#e4e2ea` no claro e `#2a2a2f` no escuro. Sem grade vertical e sem borda.

### Barras de progresso

6 px de altura, pontas redondas, trilho `#ebe8df` no claro e `#2c2e35` no escuro.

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
| Fundo da página | `#f6f4ee` | `#111111` |
| Cartão | `#ffffff`, sombra `0 1px 2px rgba(22,34,42,.06)` | `#1b1b1b`, sem sombra |
| Cartão dentro de cartão | `#f6f4ee` | `#242424` |
| Item selecionado, botão secundário | `#e6eafa` com texto `#2f4cc0` | `#262a36` com texto `#9db0ff` |
| Linha divisória | `#e4e2ea` | `#2a2a2f` |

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

**Lembrete do Fiado (#613):** quando há parcela vencendo hoje ou atrasada, um cartão compacto fica entre a faixa e a grade, com no máximo 2 pessoas e "ver todos". As duas fileiras descontam a altura dele e podem ficar até 36 px abaixo do mínimo, para continuar sem rolar. Se a janela for baixa demais para isso, ou estreita (menos de 3 vagas), as fileiras mantêm a altura de sempre e a página rola.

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
- **Bloco sem dados:** uma frase e um link, no centro. O assistente só aparece no vazio de tela inteira (seção 0).

### Faixa do dia, no lugar do bloco Dica do dia

O humor e a frase agora são o balão do assistente (`ux-vida.md`); a faixa fica só com Personalizar e Adicionar gasto. O texto a seguir vale para o conteúdo do balão. Antes: uma linha de 40 px acima da grade, sem cartão, com rosto de 28 px, humor com o motivo em peso 600 ("Preocupado: 4 limites estourados"), divisória, **uma** frase, a ação dela ("Já lancei") e, à direita, Personalizar e Adicionar gasto. Se faltar largura, a frase corta com reticências e aparece inteira ao passar o mouse. Sem frase no dia, fica só o humor. A faixa é fixa: não é bloco e não sai no Personalizar.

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
| Contas e faturas | **Contas a pagar** | Do mês, Parcelas, Assinaturas, Fiado |
| Limites | Limites | Do mês, Viagens |
| Metas e caixinhas | Metas e caixinhas | Metas, Caixinhas |
| Relatórios | Relatórios | Resumo, Projeção, Gráficos |

- **Metas e caixinhas** (substituído: hoje é a tela única "Guardar", ADR-0022): um item no menu, duas abas. Não empilhei as duas na mesma tela porque são tarefas diferentes: meta é um valor a alcançar, caixinha é dinheiro que já existe e precisa ser conferido com o banco. Empilhadas, a de baixo ficaria escondida.
- **Viagens fica em Limites:** as duas respondem "quanto posso gastar". Meta responde "quanto quero guardar".
- **"Fiado"** (antes "Me devem", ADR-0038): quem deve ao usuário, quanto e quando. "A receber" se contradizia dentro de Contas a pagar.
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
| | Fiado | anota quem te deve e acompanha o que já voltou |
| Limites | Do mês | define e acompanha quanto gastar por categoria |
| | Viagens | define o orçamento de uma viagem |
| Metas e caixinhas | Metas | define quanto juntar e até quando |
| | Caixinhas | confere o dinheiro guardado e o rendimento |
| Relatórios | Resumo | compara meses, dias e categorias |
| | Projeção | vê os próximos meses |
| | Gráficos | monta gráficos por categoria, conta e período |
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

Mínimo de 12 px; a única exceção é 11 px nos dias das barrinhas e no calendário Normal. Valores sempre com algarismos tabulares e alinhados à direita. Texto secundário: `#62607a` no claro, `#a3adb3` no escuro.

| Estado | Como fica |
|---|---|
| Passar o mouse em linha clicável | fundo "cartão dentro de cartão" |
| Pressionado | a mesma cor, sem mudar de tamanho |
| Foco pelo teclado | contorno de 2 px em petróleo, afastado 2 px |
| Desativado | 40% de opacidade |
| Carregando | esqueleto com a forma do conteúdo, na cor do trilho |
| Valores ocultos (olho) | "R$ •••" na mesma cor e no mesmo lugar; barras e gráficos ficam |

## 8. Celular

**No celular, lançar um gasto é a tela mais importante, e a barra de baixo leva a tudo.** Cores (1 e 2), nomes (6), estados e textos (7) são os mesmos do computador. Aqui está só o que muda.

Referência: iPhone, com o app na tela de início. Desenhado em 360x780 e 430x932, claro e escuro; o lançamento também foi conferido em 375x667. Imagens em `revisao-visual/proposta-celular/`, nos arquivos do projeto.

### 8.1 Barra inferior e títulos

**A barra aparece em toda tela que tem abas ou é destino dela. Some só em formulário, detalhe e Personalizar.** Hoje ela existe só no Início, e por isso cada tela tem um botão de casinha no topo. A casinha sai de todas.

Barra e Menu seguem a ADR-0022 (2026-12-27).

| Item | Abre | Fica ativo também em |
|---|---|---|
| Início | painel | |
| Movimentações | Lista | Calendário, Comprovantes, Revisar |
| + | Nova movimentação, sempre em Saída | |
| Guardar | Metas e caixinhas | Caixinhas |
| Menu | todos os destinos e ajustes | tudo que se abre por ele |

- 58 px mais a área segura de baixo, cor de cartão, **opaca**, com linha divisória em cima. Hoje ela é translúcida e o texto da lista aparece por trás dos nomes.
- Ícones da família do menu do computador (`src/consts/menu_icon.ts`).
- Ícone de 24 px, nome de 11 px em peso 600. Ativo: ícone cheio, petróleo, peso 700. O "+" tem 54 px e sobe 20 px.
- Larguras em 360 px: o "+" tem 60 px e fica no centro; à esquerda, Início 43% e Movimentações 57% do espaço; à direita, Guardar e Menu com metade cada. Com quatro partes iguais, "Movimentações" não cabe.
- Trocar de item não empilha telas: a volta (gesto ou seta) sai de uma seção para o item da barra, nunca para o item anterior. Tocar no item já ativo volta ao topo dele.
- Segurar o "+" continua abrindo os modelos e a leitura de recibo, em qualquer tela.

**Títulos.** Os quatro destinos da barra têm título à esquerda, 22 px, peso 700, sem seta. As outras telas têm seta, título no centro com 17 px e no máximo **um** botão à direita. O título é o nome da seção ("Bancos e cartões", não "Lista de Contas"); a aba ativa diz o resto. Sem linha de título repetida no conteúdo.

### 8.2 Menu

Os grupos são os do menu do computador. Linhas com selo de 40 px, nome e uma linha de apoio; área de toque de pelo menos 44 px e nada cortado em 360 px.

| Grupo | Linhas |
|---|---|
| (sem título) | Bancos e cartões |
| Planejamento | Contas a pagar ("1 atrasada"), Limites de gastos ("1 estourado"), Guardar (Metas e caixinhas) |
| Análises | Relatórios |
| Configurações | Organizar (Categorias, Tags, Modelos, Agendadas), Aplicativo (tema, preferências e os outros ajustes), Você (Perfil, segurança, sessões, dados) |

No fim, "Fazer o tour" e "Sair". Os avisos em vermelho só aparecem quando há o que avisar. `/finance`, a antiga tela Planejar, abre o Menu.

### 8.3 Abas e filtros

- **Abas de texto, iguais às do computador**, no lugar das pílulas: linha de 44 px, texto de 15 px, 18 px entre abas, ativa em peso 700 com traço petróleo de 3 px. As quatro de Movimentações e as de Contas a pagar cabem em 360 px. As de Relatórios rolam para o lado, com a última cortada pela borda para mostrar que há mais; ao abrir, a aba ativa rola para dentro da tela.
- **Movimentações** ganha as abas Lista, Calendário, Comprovantes e Revisar. Saem o menu escondido no título e o ícone de Revisar.
- **Linha de filtros**, 40 px, logo abaixo: mês com setas à esquerda e um só botão "Filtros" à direita. O ano aparece só quando não é o atual. Tocar no nome do mês abre a lista de períodos de hoje.
- **A barra de Data, Categoria e Conta no rodapé sai**, porque o rodapé agora é da barra principal. Tudo vai para a folha **Filtros**: Tipo, Categoria, Conta, Valor, Tags e Período, com "Limpar" em cima e o botão "Ver 41 saídas" embaixo. Com filtro ligado, o botão fica com fundo selecionado e o número: "Filtros 2".
- Em Contas a pagar, Lista e Calendário viram um botão à direita do mês, que mostra o nome da outra vista. "Levar vencimentos ao calendário" vai para o fim da lista.

### 8.4 Painel

**Uma coluna, na mesma ordem do computador. Sem Normal e Largo: todo bloco ocupa a largura e tem a altura do próprio conteúdo.** Rolar é natural no celular; o que importa é a primeira tela, que mostra humor, quanto sobra e o que vence.

| Bloco | O que muda numa tela pequena |
|---|---|
| Faixa do dia | duas linhas: humor com o motivo e, embaixo, a frase com a ação. Fica logo abaixo da saudação e rola junto |
| Quanto sobra no mês | igual, com o título, que hoje falta |
| Contas a vencer | 3 itens e "Ver todas". Se houver mais de 3 atrasadas, mostra todas as atrasadas até 5 |
| Limites | 3 itens, estourados primeiro |
| Meu mês | barrinhas de 64 px de altura. Cada dia tem menos de 10 px, pequeno demais para o dedo, então tocar em qualquer ponto abre o Calendário |
| Saldo das contas | 3 contas, na ordem Para gastar, Guardado, Empresa, Cartão |
| Últimas movimentações | 3 itens. Transferência mostra só o destino: "Ontem, para Corrente" |
| Calendário de gastos (opcional) | dias de 46 px com o valor embaixo do número, sem centavos |
| Entra e sai (opcional) | 3 meses, valores sem a palavra "mil" e "em mil reais" no título |
| Onde você mais gasta e Patrimônio (opcionais) | iguais ao Normal do computador |

- O topo tem só a saudação e o olho. O ícone de gráficos sai: já está em Relatórios. O logo sai, porque a pessoa acabou de tocar nele para abrir o app.
- "Personalizar" fica depois do último bloco. É uso raro e não merece lugar no topo.
- Saem: Hoje e Esta semana, o cartão azul de Dezembro e os avisos de limite que aparecem no meio da tela ao abrir.
- "Novo acesso" usa o modelo de aviso da seção 2: uma frase, "Encerrar outras sessões" como link e o X no canto de cima.

### 8.5 Personalizar

Uma lista, não os blocos de verdade. Em cima, "No seu painel": alça, ícone, nome, uma frase e X. Embaixo, na mesma tela, "Blocos para adicionar", com "+". O bloco troca de lista ao ser tocado, então não há repetido.

- Topo com texto: Cancelar, Personalizar, Salvar. "Restaurar padrão" na linha do primeiro título.
- Arrastar pela alça, sem segurar antes. A alça tem 44 px de área de toque.
- Tocar na linha abre as opções do bloco, quando ele tiver. Importar e exportar ficam no fim da tela. "Duplicar" e "Limpar" saem.
- Celular e computador continuam com listas separadas, e a de quem já salvou é convertida pelas mesmas trocas da seção 4, sem tamanhos.

### 8.6 Lançar um gasto

**Meta: 3 toques além do valor. Tocar no "+", digitar, tocar na categoria, salvar, sem rolar.** Hoje a tela abre em um formulário com fuso horário e localização à vista, o teclado de valores só aparece depois de um toque, e a categoria já vem escolhida, o que faz salvar na categoria errada.

De cima para baixo, com o teclado já aberto:

1. **Topo:** X, "Nova movimentação" e os três pontos.
2. **Saída, Entrada, Transferência.**
3. **Valor**, 44 px, no centro. Vermelho em saída, verde em entrada, cor de texto em transferência.
4. **Linha de 36 px que muda de papel.** Com valor zero, os lançamentos frequentes, em uma linha que rola. Depois do primeiro número, o efeito no limite da categoria escolhida, contando este gasto:
   - passa: "Alimentação passa R$ 693,77 do limite", vermelho, com ícone;
   - de 80% a 100%: "Sobram R$ 40,00 em Alimentação", âmbar de texto;
   - abaixo: "Sobram R$ 133,20 em Lazer", secundário;
   - sem limite ou sem categoria: vazia, mantendo a altura.
5. **8 categorias**, em duas linhas de 4: 7 e "Todas", que abre a lista completa de hoje. Vêm primeiro as dos lançamentos frequentes, depois as da ordem da pessoa. A escolhida em "Todas" ocupa o primeiro lugar.
6. **Descrição**, opcional. Ela continua sugerindo a categoria.
7. **Conta, data e Detalhes**, em botões. A conta vem com a última usada. Detalhes abre, em uma folha, meta, tags, foto, hora, fuso e localização.
8. **Teclado** e **Salvar**, 50 px, na largura toda.

- **Nenhuma categoria vem marcada.** Tocar em Salvar sem ela destaca as 8 com contorno âmbar e "Escolha uma categoria" na linha 4. Salvar fica a 40% só enquanto o valor é zero.
- **Teclado:** 1-2-3 em cima, como o do iPhone, com apagar, ×, − e + à direita. "=" resolve a conta; Salvar também. Os números continuam entrando em reais, com vírgula para centavos, como hoje. Teclas de 44 px em telas estreitas e 54 px a partir de 400 px.
- **Descrição em foco:** o teclado do iPhone cobre o de valores. Ao fechar, o de valores volta.
- **Depois de salvar:** volta para onde a pessoa estava, com o aviso "Gasto salvo" e a ação "Lançar outro".
- **Entrada:** mesma tela, com categorias de entrada e sem limite na linha 4. **Transferência:** no lugar das categorias, "Sai de" e "Vai para", com o saldo de cada conta; a linha 4 some. Moedas diferentes mostram o segundo valor embaixo do primeiro.
- **Tela com menos de 720 px de altura:** uma linha de categorias, 3 e "Todas". Com texto grande, a parte acima do teclado rola; teclado e Salvar ficam fixos.
- **Editar** usa a mesma tela, com o teclado fechado até tocar no valor. **Modelos e agendadas** ficam com o formulário atual.
- Sem internet, Salvar guarda na fila, como hoje.

### 8.7 Listas

- **Linha de 56 px, duas linhas de texto:** selo de 36 px; nome e, embaixo, descrição e conta; valor à direita. Sem seta: a linha inteira é o toque. Descrição igual ao nome não se repete. A hora vai para o detalhe.
- **Movimentações por dia:** cabeçalho com "Hoje, 23 de dezembro" e o total que saiu no dia; cada dia é um cartão. Sai a coluna do dia à esquerda. No topo, um cartão com Entrou, Saiu e Sobrou do mês, que segue o filtro.
- **Bancos e cartões:** Patrimônio em cima e um cartão por tipo, com o total no cabeçalho. **Contas a pagar:** Falta pagar e Já pago lado a lado; depois Atrasadas, Próximas e Pagas, com "Pagar" embaixo do valor. As faturas entram nessa lista, sem cartão cinza próprio.
- **Valor nunca corta nem quebra.** Se faltar espaço, quem encurta com reticências é o texto de baixo, depois o nome.
- Arrastar a linha para o lado continua com Duplicar, Editar e apagar: petróleo, ardósia e vermelho. Apagar aqui é a única superfície vermelha que não é número.

### 8.8 Medidas do celular

| Item | Valor |
|---|---|
| Margem lateral / vão entre cartões | 16 px / 12 px |
| Espaço interno do cartão | 14 px em cima e embaixo, 16 px nos lados |
| Barra de título / linha de abas / linha de filtros | 48 / 44 / 40 px |
| Botão redondo do topo | 40 px, com área de toque de 44 px |
| Linha de lista / de Limites / de Contas a pagar / de menu | 56 / 62 / 64 / 48 px |
| Botão principal / botão de linha e filtro | 50 px / 36 px |
| Folha de baixo | raio 20 em cima, fundo da página |
| Número principal do bloco | 32 / 38, peso 700 |
| Número de resumo em dois cartões | 18 / 24, peso 700 |

Toda área de toque tem pelo menos 44 px, mesmo quando o desenho é menor. O tamanho mínimo de texto é 12 px, com 11 px só na barra, nas barrinhas e no calendário. O ajuste "Tamanho do texto" continua valendo para tudo, menos para a barra e o teclado.

### 8.9 Execução

Três PRs. O 1 e o 2 podem andar juntos; o 3 espera o 1 e os blocos novos do painel do computador.

| PR | Entrega | Arquivos |
|---|---|---|
| 1. Barra, Planejar, Mais, abas e listas | 8.1, 8.2, 8.3, 8.7 | novo `src/components/mobile/MainTabBar.vue` (sai de `HomePage.vue`, com o menu de segurar o "+"); `src/components/mobile/SectionTabs.vue`; `src/views/mobile/{HomePage,SettingsPage}.vue`, no Início só a barra; `src/views/mobile/finance/*Page.vue`; `src/views/mobile/accounts/ListPage.vue`; `src/views/mobile/transactions/ListPage.vue`; `src/views/mobile/statistics/TransactionPage.vue`; `src/lib/menu_sections.ts`; `src/router/mobile.ts` |
| 2. Lançar um gasto | 8.6 | `src/views/mobile/transactions/EditPage.vue`; novos `src/components/mobile/{AmountPad,CategoryQuickGrid,EntryDetailsSheet}.vue`; `src/components/mobile/NumberPadSheet.vue`, que passa a usar o `AmountPad`; novo `src/lib/finance_limit_effect.ts` com teste |
| 3. Painel e Personalizar | 8.4, 8.5 | `src/views/mobile/HomePage.vue`; `src/views/mobile/overview/**`; `src/{consts,lib,core}/overview_layout.ts`, só a parte do celular; `src/components/common/NewLoginBanner.vue` |

- Se o PR 1 passar de uns 25 arquivos, Movimentações sai dele e vira um PR próprio.
- (A barra, o Planejar e o Mais do PR 1 foram revistos pela ADR-0022.)
- Os três mexem em `src/locales/*.json` e em `e2e/mobile/app.ts`. No 1, `openPlanned` muda: Bancos e cartões e Relatórios passam a ser abertos por Mais. No 2, `addMovement` e `typeOnPad` mudam: o teclado já está aberto e a categoria precisa ser escolhida.
- `EditPage.vue` e `HomePage.vue` usam a mesma base do computador (`src/views/base/`): deixar de marcar a categoria vale só para o celular e não muda essa base.
- O PR 2 não precisa de nada novo no servidor: usa `suggest/frequent.json` e `limits/status.json`.

**Aceite, em 360 e 430 px, claro e escuro:**
- De qualquer tela com barra, lançar um gasto leva: "+", valor, categoria, Salvar. Um teste em `e2e/mobile/` faz isso sem rolar e confere o valor no painel.
- Nenhum texto cortado nas telas desenhadas e nada escondido atrás da barra, inclusive o último item de cada lista.
- A barra está em todas as abas de `menu_sections.ts`, com o item certo ativo, e a volta nunca passa por mais de uma tela dentro da mesma seção.
- Quem salvou um painel no celular mantém os blocos que ainda existem e recebe os substitutos dos outros.
- Conferir uma vez no iPhone de verdade, com o app na tela de início: área segura, gesto de voltar e o teclado do iPhone na descrição.

## Referências

Copilot Money (um número principal e o que precisa de ação logo abaixo), Simplifi (quanto sobra acima do detalhe), Mobills no computador (cartões em linha), Organizze (contas com logo do banco), YNAB (pendência antes de análise) e Monarch (abas nos relatórios). Capturas de divulgação, reunidas em 19/12/2026. No celular: Splitwise (teclado de valores já aberto), Goodbudget (quanto resta na categoria ao lançar) e Mobills (barra com "+" no centro).
