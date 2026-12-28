# ADR-0028: Enter salva e Tab segue os campos no computador

- **Status:** aceita
- **Data:** 2026-12-28T02:45-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Afeta:** `src/lib/ui/enter_submit.ts`, formulários de `src/views/desktop/`

## Contexto

No computador, Enter não enviava os formulários, e o Tab parava no botão da calculadora antes de chegar ao próximo campo.

## Decisão

Nos formulários do computador, Enter num campo de uma linha aciona o botão principal, respeitando o estado desabilitado dele. Em lista de escolha, Enter abre ou escolhe. Em texto de várias linhas, Enter quebra a linha e Ctrl+Enter salva. O Tab passa de campo em campo, na ordem da tela. Excluir e apagar continuam só pelo clique.

O botão da calculadora (modo de fórmula) saiu da ordem do Tab e fica só no clique.
