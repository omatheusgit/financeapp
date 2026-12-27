# ADR-0015: Movimento e ordem dos blocos

- **Status:** aceita (tempos do computador e "voltar ao Início" substituídos pela ADR-0020)
- **Data:** 2026-12-27T01:22-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `src/`

## Contexto

O dono quer o app vivo, com a tela se montando, sem fazer esperar; e apontou uma tela em que o calendário e as caixinhas estavam na ordem errada de importância.

## Decisão

Animações rápidas, só de posição, escala e opacidade: a tela fica pronta em até 400 ms e é tocável desde o primeiro quadro; "reduzir movimento" desliga tudo. Em cada tela **o mais importante vem primeiro** (em Metas e caixinhas, as caixinhas no topo). Trabalho visual passa por PO, UX e UI antes do código, um PR por tela e por plataforma.

Durações e roteiro por tela: `docs/design/ux-vida.md`.

## Proibido sem uma nova decisão do dono

- Animação que atrase dado, foco, teclado ou toque.
- Mudar a ordem dos blocos principais de uma tela.
- Tirar o assistente ou o movimento de uma tela ao fazer outra mudança.
