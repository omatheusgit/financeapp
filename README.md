# financeapp

Eu tinha uma planilha financeira onde controlava tudo. Funcionava, mas era chata e nada automatizada. Então resolvi pegar um sistema open source como base e jogar a planilha em cima dele, com todas as funcionalidades que eu usava (e algumas que eu sempre quis).

Só que, no mundo agêntico de hoje, com desenvolvimento por IA e uma pitadinha de SRE e DevOps, eu não quis só programar. Resolvi fazer um desenvolvimento autônomo, com orquestração de agentes de IA e as stacks novas que vão aparecendo nesse meio maluco que não para de mudar.

A ideia é entender, aprender e melhorar como um FDE (Forward Deployed Engineer) monta uma fábrica de software automatizada com agentes de IA e entrega um produto completo, estável e performático. Vejo o mercado pedindo cada vez mais conhecimento de negócio, de PO, de PMO e afins. E, com a IA, caiu a barreira para ter software pequeno, personalizado e do seu gosto.

Ainda tem pouca coisa por aqui, é um projeto em construção. Pra saber mais sobre arquitetura e funcionalidades, roda o seu Claudinho aí kkkkk. Ou um dia eu explico no LinkedIn, se eu terminar o projeto e não gastar os tokens com outras coisas certamente irrelevantes do meu dia a dia.

## O que já faz

- Entradas, saídas e transferências no computador e no celular, também sem internet.
- Cartões e faturas, parcelas, contas a pagar e assinaturas.
- Vale-refeição e alimentação à parte do dinheiro livre.
- Limites por categoria, metas, caixinhas com rendimento estimado e viagens.
- "Quanto sobra" no mês, projeção, patrimônio e relatórios.
- Visual com tema claro e escuro, animações e uma turma de assistentes.
- Consulta por IA (MCP), desligada por padrão.

O que mudou está no [CHANGELOG.md](CHANGELOG.md) e em `changelog.d/`; a documentação está em [docs/README.md](docs/README.md).

## Stack

- Backend em Go, herdado do ezBookkeeping.
- Frontend em Vue 3 + TypeScript + Vite (Vuetify no computador, Framework7 no celular).
- PostgreSQL, tudo rodando em Docker.
- GitHub Actions para CI e CodeQL para análise de segurança.

## Créditos e licença

Este projeto é construído sobre o [ezBookkeeping](https://github.com/mayswind/ezbookkeeping), de MaysWind, sob a licença MIT. O README original do projeto base está em [docs/upstream/README.md](docs/upstream/README.md).

Licença MIT. Veja [LICENSE](LICENSE) e [NOTICE](NOTICE).
