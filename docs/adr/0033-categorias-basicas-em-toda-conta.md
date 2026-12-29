# ADR-0033: Toda conta nasce com as categorias básicas

- **Status:** aceita
- **Data:** 2026-12-29T02:30-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus (o pedido); a lista é proposta de analista financeiro e P.O., ele ajusta quando quiser
- **Afeta:** `src/consts/finance_category.ts`, primeiro acesso, "Adicionar categorias padrão"

## Contexto

Só a conta criada pela tela de cadastro, em português, recebia a lista. As demais começavam vazias.

## Decisão

1. Conta sem nenhuma categoria recebe a lista inteira no primeiro acesso do navegador. Quem desliga a opção no cadastro continua sem (vale naquele navegador).
2. A lista cobre a vida pessoal e a empresa MEI ou ME do Simples Nacional, no mesmo login: grupos "Empresa" e "Impostos da empresa", para ignorar imposto ao olhar o custo de vida. Convênio médico fica em "Saúde e beleza": quem separa pessoal de empresa é a conta que pagou.
3. "Adicionar categorias padrão" cria só o que falta, por nome dentro do tipo. Nada existente muda; grupo oculto fica como está.

## Consequências

Quem apaga todas as categorias num navegador novo, antes de concluir o primeiro acesso, recebe a lista de novo.
