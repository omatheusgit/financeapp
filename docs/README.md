# Documentação

> **Atualizado:** 2026-12-27 · **Decisões em vigor:** ADR-0001, ADR-0002

Mapa da documentação e de como as decisões ficam registradas, para pessoas e agentes.

## Onde está cada coisa

| Pasta | O que tem |
|---|---|
| `docs/adr/` | Decisões de arquitetura (ADR), numeradas e com data e hora em ISO 8601 com fuso (ex.: `2026-12-17T16:58-03:00`). Nunca são apagadas nem reescritas: uma decisão nova substitui a antiga. |
| `docs/architecture/` | Como o sistema roda e se conecta hoje, o que não mudar e o histórico. |
| `docs/design/` | Direção visual (cores, grade do painel, submenus, nomes, medidas), paleta e experiência do visual com vida (`ux-vida.md`: movimento, assistentes e comemoração por tela). |
| `docs/domain/` | Regras de negócio e estudos da base (saldos, cartões, parcelas). |
| `docs/runbooks/` | Passo a passo de operação (rodar no WSL, backup e restauração, configurar o GitHub, sincronizar com o upstream, privacidade e LGPD em `runbooks/privacy-lgpd.md`). |
| `docs/metrics/` | Registro de PRs entregues, recusados e retrabalho. |
| `changelog.d/` | Uma entrada de changelog por mudança, para PRs paralelos não darem conflito. |
| `docs/upstream/` | README original do ezBookkeeping. |

## Como o contexto funciona

1. **`AGENTS.md` em camadas.** Raiz com regras gerais e um curto em cada pasta com código próprio (`pkg/`, `pkg/finance/`, `src/` e subpastas, `e2e/`, `scripts/`, `deploy/`, `docs/`, `.github/`). As primeiras linhas dizem o que é a pasta, para o agente seguir ou sair. Só regras: o detalhe por funcionalidade fica em `docs/domain/`.
2. **ADRs com data e hora.** Nunca apagadas nem reescritas; uma nova substitui a antiga e a antiga ganha "substituída por ADR-NNNN". Leia só a do assunto.
3. **A `main` vence** sobre branches antigas. Mudou a decisão, muda a documentação no mesmo PR.
4. **Como escrever .md novo:** ver "Writing .md files" no `AGENTS.md` da raiz.

## Decisões (índice)

| ADR | Status | Assunto |
|---|---|---|
| [0001](adr/0001-comecar-pelo-ezbookkeeping.md) | aceita | Começar pelo ezBookkeeping |
| [0002](adr/0002-caminho-apos-teste.md) | aceita | Caminho B: manter o core, trocar nome e visual |
| [0003](adr/0003-esquema-e-migracoes-do-mvp.md) | proposta | Esquema do MVP e migrações goose, só adições |
| [0004](adr/0004-custo-do-ci.md) | substituída por 0010 | Gate do Gemini antes do CI |
| [0005](adr/0005-imagem-e-atualizacao-automatica.md) | proposta | Imagem no GHCR e atualização com rollback |
| [0006](adr/0006-caixinhas.md) | proposta | Caixinhas: conferência, aportes, CDI e impostos |
| [0007](adr/0007-aportes-de-metas-por-conta.md) | proposta | Aportes de metas por conta e parcelas ligadas |
| [0008](adr/0008-ia-via-mcp.md) | aceita (escrita: ver 0011) | IA pelo servidor MCP, só leitura |
| [0009](adr/0009-conferencia-de-fatura-pdf.md) | aceita | Conferência de fatura em PDF |
| [0010](adr/0010-ci-sempre-roda.md) | aceita | CI sempre roda, Gemini consultivo, tags (era 0009, renumerada) |
| [0011](adr/0011-escrita-via-mcp-em-dois-passos.md) | aceita | Escrita via MCP em dois passos |
| [0012](adr/0012-tema-claro-e-fontes.md) | aceita | Tema claro e fontes |
| [0013](adr/0013-tema-escuro-neutro.md) | aceita | Tema escuro neutro |
| [0014](adr/0014-assistentes.md) | aceita (turma: ver 0045) | Assistentes |
| [0015](adr/0015-movimento-e-ordem-das-telas.md) | aceita (revista em parte pela 0025) | Movimento e ordem das telas |
| [0016](adr/0016-cores-do-dinheiro-logos-e-menus.md) | aceita (menus do celular: ver 0022) (revista em parte pela 0025) | Cores do dinheiro, logos e menus |
| [0017](adr/0017-notebook-agora-oci-depois.md) | aceita (exceção de teste: ver 0040) | Notebook agora, OCI depois |
| [0018](adr/0018-conquistas.md) | aceita | Conquistas só por quitar, guardar e cumprir |
| [0019](adr/0019-i-em-toda-tela.md) | aceita | "i" em toda tela e em todo bloco do Início |
| [0020](adr/0020-movimento-do-prototipo.md) | substituída por 0021 | Movimento do computador nos tempos do protótipo |
| [0021](adr/0021-computador-sem-montagem.md) | aceita | No computador as telas abrem na hora |
| [0022](adr/0022-menu-do-celular.md) | aceita (Menu: ver 0043) | Menu do celular e direção do "Guardar" |
| [0023](adr/0023-meta-diz-onde-esta-o-dinheiro.md) | aceita (revisa a 0007) | Meta diz onde está o dinheiro |
| [0024](adr/0024-assistente-arrastavel-no-celular.md) | aceita (revisa a 0014) | Assistente livre e arrastável no celular |
| [0025](adr/0025-relatorios-monte-o-seu.md) | aceita (revisa em parte a 0015 e a 0016) | Ordem do Resumo de Relatórios e "Monte o seu" |
| [0026](adr/0026-conta-da-empresa-fora-dos-relatorios.md) | aceita | Conta da empresa fora dos números pessoais em Relatórios |
| [0027](adr/0027-teclado-do-valor-no-celular.md) | aceita | Teclado do valor no celular |
| [0028](adr/0028-enter-salva-no-computador.md) | aceita | Enter salva e Tab segue os campos no computador |
| [0029](adr/0029-caixinha-com-conta-propria.md) | aceita | Caixinha tem conta própria, ligada à conta de origem |
| [0030](adr/0030-so-guardar-exige-saldo.md) | aceita | Só guardar exige saldo |
| [0031](adr/0031-poupanca-rende-pela-lei.md) | aceita | Poupança rende pela regra da lei, sem perguntas |
| [0032](adr/0032-assistente-arrastavel-no-computador.md) | aceita (revisa a 0024) | Assistente livre e arrastável no computador |
| [0033](adr/0033-categorias-basicas-em-toda-conta.md) | aceita | Toda conta nasce com as categorias básicas |
| [0034](adr/0034-pessoal-empresa-ou-tudo-junto.md) | aceita (muda em parte a 0026) | Relatórios: Pessoal, Empresa ou Tudo junto |
| [0035](adr/0035-lancamento-so-pede-o-dia.md) | aceita | Lançamento pede só o dia |
| [0036](adr/0036-vale-refeicao-alimentacao.md) | aceita | Vale-refeição/alimentação é um tipo de conta à parte |
| [0037](adr/0037-fiado-dinheiro-a-receber.md) | aceita | Fiado: o dinheiro que devem ao usuário |
| [0038](adr/0038-fiado-no-lugar-de-me-devem.md) | aceita | "Me devem" vira "Fiado", com a cara do "Guardar" |
| [0039](adr/0039-marcar-fiado-no-lancamento.md) | aceita | "É fiado" no lançamento: só a chave e o nome |
| [0040](adr/0040-amplify-so-para-teste.md) | aceita | AWS Amplify como ambiente de teste |
| [0041](adr/0041-investimentos-e-reserva-de-emergencia.md) | aceita | Módulo de investimentos e um só cálculo da reserva |
| [0042](adr/0042-investimentos-no-menu-do-computador.md) | aceita | Investimentos no menu do computador |
| [0043](adr/0043-investimentos-no-menu-do-celular.md) | aceita | Investimentos no menu do celular |
| [0044](adr/0044-aba-mercado-em-investimentos.md) | aceita | Aba "Mercado" em Investimentos |
| [0045](adr/0045-broto-na-turma.md) | aceita (completa a 0014) | O Broto entra na turma |
| [0046](adr/0046-custo-medio-em-fii-e-etf.md) | aceita (completa a 0041) | Cotas e preço médio em FII e ETF |
| [0047](adr/0047-evolucao-contra-cdi-e-ipca.md) | aceita (completa a 0041) | Evolução de 12 meses contra CDI e IPCA |
| [0048](adr/0048-provento-em-dinheiro-e-receita.md) | aceita (completa a 0041 e a 0047) | Provento em dinheiro é receita |
| [0049](adr/0049-aba-proventos-em-investimentos.md) | aceita (completa a 0042) | Aba "Proventos" em Investimentos |
| [0050](adr/0050-portoes-de-seguranca.md) | aceita (completa a 0010) | Portões de segurança no PR |
