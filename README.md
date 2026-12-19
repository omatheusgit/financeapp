# financeapp

Eu tinha uma planilha financeira onde controlava tudo. Funcionava, mas era chata e nada automatizada. Então resolvi pegar um sistema open source como base e jogar a planilha em cima dele, com todas as funcionalidades que eu usava (e algumas que eu sempre quis).

Só que, no mundo agêntico de hoje, com desenvolvimento por IA e uma pitadinha de SRE e DevOps, eu não quis só programar. Resolvi fazer um desenvolvimento autônomo, com orquestração de agentes de IA e as stacks novas que vão aparecendo nesse meio maluco que não para de mudar.

A ideia é entender, aprender e melhorar como um FDE (Forward Deployed Engineer) monta uma fábrica de software automatizada com agentes de IA e entrega um produto completo, estável e performático. Vejo o mercado pedindo cada vez mais conhecimento de negócio, de PO, de PMO e afins. E, com a IA, caiu a barreira para ter software pequeno, personalizado e do seu gosto.

Ainda tem pouca coisa por aqui, é um projeto em construção. Pra saber mais sobre arquitetura e funcionalidades, roda o seu Claudinho aí kkkkk. Ou um dia eu explico no LinkedIn, se eu terminar o projeto e não gastar os tokens com outras coisas certamente irrelevantes do meu dia a dia.

---

## O que o app faz (ou vai fazer)

Um sistema financeiro pessoal para substituir a planilha:

- lançamentos de entradas e saídas, com categorias e ícones;
- contas e cartões, com o logo do banco;
- compras parceladas e contas que se repetem;
- limites por categoria e metas de economia;
- relatórios e comparações entre períodos.

Situação: em construção, rumo ao MVP. As decisões ficam registradas em [docs/adr](docs/adr).

## Stack

- Backend em Go, herdado do ezBookkeeping.
- Frontend em Vue 3 + TypeScript + Vite (Vuetify no computador, Framework7 no celular).
- PostgreSQL, tudo rodando em Docker.
- GitHub Actions para CI e CodeQL para análise de segurança.

## Rodar localmente

Precisa só de Docker. O passo a passo completo está em [docs/runbooks/local-wsl.md](docs/runbooks/local-wsl.md). Resumo:

```sh
cp deploy/.env.example deploy/.env   # troque todos os valores (openssl rand -hex 32)
docker compose -f deploy/compose.yaml --env-file deploy/.env up -d
```

Depois abra http://localhost:8080.

## Como os agentes trabalham

- O Claude (Claude Code) pega issues marcadas como `ready`, abre uma branch e um PR por issue.
- Um agente Gemini revisa cada PR como revisor adversarial. Se aprovar, o CI pesado roda; achados que não bloqueiam viram issues.
- Mudanças sensíveis (workflows, autenticação, casos de referência financeiros) só entram com a aprovação do dono.
- As regras dos agentes ficam em [AGENTS.md](AGENTS.md), e cada decisão importante vira um ADR numerado e datado em [docs/adr](docs/adr).

## Regras do repositório

- Nenhum dado financeiro real, planilha, fatura ou segredo entra no Git. Os dados de teste são fictícios.
- Código, commits, issues e PRs em inglês; telas, README e ADRs em português.
- Como contribuir: [CONTRIBUTING.md](CONTRIBUTING.md). Como reportar uma falha de segurança: [SECURITY.md](SECURITY.md).

## Créditos e licença

Este projeto é construído sobre o [ezBookkeeping](https://github.com/mayswind/ezbookkeeping), de MaysWind, sob a licença MIT. O README original do projeto base está em [docs/upstream/README.md](docs/upstream/README.md).

Licença MIT. Veja [LICENSE](LICENSE) e [NOTICE](NOTICE).
