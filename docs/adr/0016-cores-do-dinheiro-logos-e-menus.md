# ADR-0016: Cores do dinheiro, logos de banco e menus

- **Status:** aceita; a parte dos menus do celular foi substituída por ADR-0022, e o item "Metas e caixinhas" do computador virou "Guardar" (nota na 0022); o menu do computador ganhou "Investimentos" (ADR-0042)
- **Data:** 2026-12-26T19:02-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `src/`

## Contexto

Desde o teste de 17/12 o dono pede despesa nunca em verde e logos dos bancos. Ao aprovar o visual novo, pediu para manter os menus atuais.

## Decisão

Saída em vermelho (`#c62a2f` no claro), entrada em verde (`#047857`), só em números; âmbar `#f2b134` só para atenção. Ícones de banco e marca nas cores da marca. Os menus continuam como estão (`src/lib/menu_sections.ts`).

## Proibido sem uma nova decisão do dono

- Despesa em verde, ou verde, vermelho e âmbar como enfeite.
- Recolorir logos de bancos e marcas.
- Remover ou reorganizar itens de menu, ou tirar uma função de uma tela.
