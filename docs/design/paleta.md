# Paleta do app

> **Atualizado:** 2026-12-23 (cor dos ícones pelo tipo; petróleo, ardósia e âmbar, verde/vermelho só nos números, ícones sólidos preenchidos e novo logo) · **Decisões em vigor:** ADR-0002 · **Issues:** #84, #164, #185

> **Computador e celular:** `docs/design/direcao-visual.md` define o significado de cada cor e prevalece sobre este arquivo onde houver diferença.

Visual limpo e harmônico com 3 cores estruturais, cada uma com um trabalho, e cores semânticas reservadas exclusivamente aos valores monetários.

## Visual vivo (2026-12-26)

Aprovado pelo dono a partir de um protótipo clicável. Onde divergir do texto abaixo, vale esta seção.

- Proporção 50/30/20: creme e branco, azul `#2f4cc0`, lima `#d6f34c`. Os nomes "petróleo" e "ardósia" abaixo correspondem hoje ao azul e ao azul-marinho.
- Lima: a ação principal (adicionar gasto) e o destaque do valor que sobra. Texto sobre lima: `#1b1a2e`.
- "Quanto sobra" é o bloco principal: fundo azul nos dois temas. Sobre ele, saídas usam um vermelho claro (`#ffd1d8`) pelo contraste.
- Títulos em Fredoka; texto em Plus Jakarta Sans. Cartões do computador e do celular com cantos de 24 px.
- Turma de assistentes (`public/img/mascot/`): moeda, porquinho, cartão, caixinha e nota, com cara de escritório (óculos e gravata). A turma fica no bloco principal; uma por tela de dinheiro. O cartão fica preocupado quando a Dica do dia é de atenção.

| Papel | Claro | Escuro | Uso |
|---|---|---|---|
| Primária (azul-petróleo) | `#2f4cc0` | `#9db0ff` | botões, links, item ativo, barra normal, selo de categoria, meta e viagem |
| Secundária (ardósia) | `#27306b` | `#414a8c` | apoios, selo de transferência, conta, cartão, poupança e caixinha |
| Destaque (âmbar dourado) | `#f2b134` | `#f2b134` | só aviso e atenção, nunca ícone de categoria (texto sobre ele: `#2c1f00`) |
| Fundo | `#f6f4ee` | `#111111` | fundo das páginas (sem roxo) |
| Superfície | `#ffffff` | `#1b1b1b` (elevada: `#242424`) | cartões |
| Texto | `#1b1a2e` | `#f2f2f3` | texto principal |
| Saída (gasto / passivo) | `#c62a2f` | `#ff6369` | somente nos números de gasto e dívida; nunca preto/cinza |
| Entrada (receita / ativo) | `#047857` | `#2fc18f` | somente nos números de entrada e saldo positivo |

Regras:

- Verde e vermelho ficam reservados exclusivamente para números financeiros (entradas e saídas). Todo o restante da interface usa apenas as 3 cores harmônicas e neutros frios. Nada de roxo.
- Contraste mínimo AA (4,5:1) para texto e ícones: branco sobre `#2f4cc0` (5,2:1), branco sobre `#27306b` (7,2:1), `#2c1f00` sobre `#f2b134` (10,1:1), `#101536` sobre `#9db0ff` (7,9:1), `#c62a2f` sobre branco (5,5:1) e `#047857` sobre branco (5,4:1).
- Ícones de categorias e contas são preenchidos/sólidos (SVG vetorial em `src/consts/solid_icon.ts`) dentro de selos arredondados de 2 tons (`src/styles/tone-badge.scss`), exceto ícones de marcas (Nubank, Itaú, iFood, Netflix etc.), que mantêm sua arte própria no mesmo tamanho de selo.
- Regra dos selos: petróleo é o que você ganha ou gasta, ardósia é onde o dinheiro está ou por onde ele passa, e âmbar nunca é ícone de categoria, só aviso. A cor vem do tipo (`src/lib/tone.ts`), nunca do id, do valor, do nome ou da posição; subcategoria segue a categoria.
- Cartões com cantos de 16 px; demais componentes 8 px.
- Superfícies se separam por tom, não por borda: no escuro, fundo neutro `#111111` (sem roxo; inspirado em YNAB, Copilot e Simplifi), cartão `#1b1b1b`, elevado `#242424`; no claro, cartão branco com sombra bem leve.
- Fonte: Plus Jakarta Sans (licença OFL, servida pelo próprio app). Valores com números tabulares.
- Movimento: transições curtas (150-250 ms) com leve efeito de mola; tudo desligado quando o sistema pede menos movimento.
- Gráficos (computador): paleta e fonte em `src/lib/ui/chart.ts`; pizza mostra as 4 maiores e "Outros", e o padrão da divisão por categoria é a barra.
- Gráficos e rankings são interativos: tocar numa categoria abre o detalhamento (maiores lançamentos, total e % do período) e, no celular, deslizar na horizontal troca o mês; no desktop valem as setas do mês e as teclas esquerda/direita.
- Telas vazias usam o componente `EmptyState` com ilustração própria em SVG.

Referências usadas na escolha: [Progress, cores em fintech](https://www.progress.com/blogs/how-choose-right-colors-fintech), [Wix, roxo Gen Z](https://www.wix.com/wixel/resources/gen-z-purple), [Digidop, tendências 2026 para sites de finanças](https://www.digidop.com/blog/2026-design-trends-for-finance-websites).
