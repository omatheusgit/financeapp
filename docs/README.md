# Documentação

> **Atualizado:** 2026-12-17 · **Decisões em vigor:** ADR-0001, ADR-0002

Mapa da documentação e de como as decisões ficam registradas, para pessoas e agentes.

## Onde está cada coisa

| Pasta | O que tem |
|---|---|
| `docs/adr/` | Decisões de arquitetura (ADR), numeradas e com data e hora em ISO 8601 com fuso (ex.: `2026-12-17T16:58-03:00`). Nunca são apagadas nem reescritas: uma decisão nova substitui a antiga. |
| `docs/domain/` | Regras de negócio e estudos da base (saldos, cartões, parcelas). |
| `docs/runbooks/` | Passo a passo de operação (rodar no WSL, backup e restauração, configurar o GitHub, sincronizar com o upstream, privacidade e LGPD em `runbooks/privacy-lgpd.md`). |
| `docs/metrics/` | Registro de PRs entregues, recusados e retrabalho. |
| `docs/upstream/` | README original do ezBookkeeping. |

## Como o contexto funciona

1. **`AGENTS.md` em camadas.** O da raiz tem as regras gerais. Cada área importante (`pkg/finance/`, `src/`, `deploy/`) tem o seu. As primeiras linhas de cada um dizem a data da última atualização, as ADRs em vigor e um resumo de duas linhas, para o agente não precisar ler tudo.
2. **ADRs com data e hora.** Toda decisão que muda o rumo vira uma ADR. Ela diz quem decidiu, quando, o que substitui e quais pastas afeta.
3. **A `main` vence.** Um agente numa branch antiga lê primeiro a documentação da própria branch. Se estiver em dúvida, compara com a `main` mais recente. Se a `main` tiver uma ADR ou um `AGENTS.md` mais novo, vale a `main`, e a branch é atualizada antes de seguir.
4. **Mudou a decisão, muda a documentação no mesmo PR.** Nova ADR e cabeçalhos dos `AGENTS.md` afetados atualizados juntos.

## Decisões

| ADR | Data | Status | Resumo |
|---|---|---|---|
| [0001](adr/0001-comecar-pelo-ezbookkeeping.md) | 2026-12-17T00:28-03:00 | aceita | Começar pelo ezBookkeeping e testar antes de decidir |
| [0002](adr/0002-caminho-apos-teste.md) | 2026-12-17T16:58-03:00 | aceita | Caminho B: manter o core, trocar nome, textos e visual em etapas |
| [0003](adr/0003-esquema-e-migracoes-do-mvp.md) | 2026-12-17T18:05-03:00 | proposta | Esquema do MVP e migrações numeradas com goose, só adições |
| [0009](adr/0009-conferencia-de-fatura-pdf.md) | 2026-12-21T12:00-03:00 | aceita | Conferência de fatura em PDF por leitura determinística de texto, sem API externa |
