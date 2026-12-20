# Paleta do app

> **Atualizado:** 2026-12-20 · **Decisões em vigor:** ADR-0002 · **Issues:** #84, #164, #185

Visual mais leve e pessoal, no lugar do marrom do ezBookkeeping.

| Papel | Claro | Escuro | Uso |
|---|---|---|---|
| Primária (violeta) | `#6d4aff` | `#9b85ff` | botões, links, ícones de destaque, gráficos de calor |
| Fundo | `#f6f5fb` | `#0b0b0d` (azul-marinho quase preto) | fundo das páginas |
| Superfície | `#ffffff` | `#161618` (elevada: `#202024`) | cartões |
| Texto | `#1f1b2e` | `#f2f2f3` | texto principal |
| Saída (despesa) | vermelho (`#e5484d` / `#ff6369`) | | nunca verde |
| Entrada / dentro do limite | verde (`#12a378` / `#2fc18f`) | | |
| Perto do limite | âmbar (`#f59e0b` / `#fbbf24`) | | texto escuro por cima |

Regras:

- Vermelho e verde ficam reservados para dinheiro saindo e entrando. A cor da marca é violeta para não brigar com eles.
- Contraste mínimo AA (4,5:1) para texto: branco sobre `#6d4aff` dá 5,2:1; `#9b85ff` sobre `#1c1926` dá 5,8:1.
- Texto de status sobre fundo claro usa tons mais escuros que a cor de preenchimento: verde `#047857`, âmbar `#a16207`, vermelho `#c62a2f` (todos acima de 4,5:1 no branco). Barras e fundos seguem com as cores da tabela.
- Cartões com cantos de 16 px; demais componentes 8 px.
- Superfícies se separam por tom, não por borda: no escuro, fundo neutro `#0b0b0d` (sem roxo; inspirado em YNAB, Copilot e Simplifi), cartão `#161618`, elevado `#202024`; no claro, cartão branco com sombra bem leve.
- Fonte: Plus Jakarta Sans (licença OFL, servida pelo próprio app). Valores com números tabulares.
- Movimento: transições curtas (150-250 ms) com leve efeito de mola; tudo desligado quando o sistema pede menos movimento.
- Gráficos e rankings são interativos: tocar numa categoria abre o detalhamento (maiores lançamentos, total e % do período) e, no celular, deslizar na horizontal troca o mês; no desktop valem as setas do mês e as teclas esquerda/direita.
- Telas vazias usam o componente `EmptyState` com ilustração própria em SVG.

Referências usadas na escolha: [Progress, cores em fintech](https://www.progress.com/blogs/how-choose-right-colors-fintech), [Wix, roxo Gen Z](https://www.wix.com/wixel/resources/gen-z-purple), [Digidop, tendências 2026 para sites de finanças](https://www.digidop.com/blog/2026-design-trends-for-finance-websites).
