# Paleta do app

> **Atualizado:** 2026-12-21 (paleta harmônica 50/30/20 petróleo/ardósia/âmbar, verde/vermelho só nos números, ícones sólidos preenchidos e novo logo) · **Decisões em vigor:** ADR-0002 · **Issues:** #84, #164, #185

> **Computador:** `docs/design/direcao-visual.md` define o significado de cada cor, a aparência dos selos de ícone, e prevalece sobre este arquivo onde houver diferença.

Visual limpo e harmônico com 3 cores estruturais na proporção 50/30/20 e cores semânticas reservadas exclusivamente aos valores monetários.

| Papel | Claro | Escuro | Proporção / Uso |
|---|---|---|---|
| Primária (azul-petróleo) | `#0b7a8f` | `#4cc3d9` | 50% — botões, links, destaques, metade dos selos |
| Secundária (ardósia) | `#3d5a6c` | `#4a6578` | 30% — apoios, barras secundárias, 30% dos selos |
| Destaque (âmbar dourado) | `#f2b134` | `#f2b134` | 20% — acento quente, 20% dos selos (texto/ícone `#2c1f00`) |
| Fundo | `#f3f7f8` | `#0b0b0d` | fundo das páginas (sem roxo) |
| Superfície | `#ffffff` | `#161618` (elevada: `#202024`) | cartões |
| Texto | `#16222a` | `#f2f2f3` | texto principal |
| Saída (gasto / passivo) | `#c62a2f` | `#ff6369` | somente nos números de gasto e dívida; nunca preto/cinza |
| Entrada (receita / ativo) | `#047857` | `#2fc18f` | somente nos números de entrada e saldo positivo |

Regras:

- Verde e vermelho ficam reservados exclusivamente para números financeiros (entradas e saídas). Todo o restante da interface usa apenas as 3 cores harmônicas (petróleo 50%, ardósia 30%, âmbar 20%) e neutros frios. Nada de roxo.
- Contraste mínimo AA (4,5:1) para texto e ícones: branco sobre `#0b7a8f` (5,2:1), branco sobre `#3d5a6c` (7,2:1), `#2c1f00` sobre `#f2b134` (10,1:1), `#06323b` sobre `#4cc3d9` (7,9:1), `#c62a2f` sobre branco (5,5:1) e `#047857` sobre branco (5,4:1).
- Ícones de categorias e contas são preenchidos/sólidos (SVG vetorial em `src/consts/solid_icon.ts`) dentro de selos arredondados de 3 tons (`src/styles/tone-badge.scss`), exceto ícones de marcas (Nubank, Itaú, iFood, Netflix etc.), que mantêm sua arte própria no mesmo tamanho de selo.
- Cartões com cantos de 16 px; demais componentes 8 px.
- Superfícies se separam por tom, não por borda: no escuro, fundo neutro `#0b0b0d` (sem roxo; inspirado em YNAB, Copilot e Simplifi), cartão `#161618`, elevado `#202024`; no claro, cartão branco com sombra bem leve.
- Fonte: Plus Jakarta Sans (licença OFL, servida pelo próprio app). Valores com números tabulares.
- Movimento: transições curtas (150-250 ms) com leve efeito de mola; tudo desligado quando o sistema pede menos movimento.
- Gráficos e rankings são interativos: tocar numa categoria abre o detalhamento (maiores lançamentos, total e % do período) e, no celular, deslizar na horizontal troca o mês; no desktop valem as setas do mês e as teclas esquerda/direita.
- Telas vazias usam o componente `EmptyState` com ilustração própria em SVG.

Referências usadas na escolha: [Progress, cores em fintech](https://www.progress.com/blogs/how-choose-right-colors-fintech), [Wix, roxo Gen Z](https://www.wix.com/wixel/resources/gen-z-purple), [Digidop, tendências 2026 para sites de finanças](https://www.digidop.com/blog/2026-design-trends-for-finance-websites).
