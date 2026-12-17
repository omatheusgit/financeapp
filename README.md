# financeapp

Sistema financeiro pessoal para substituir a planilha: lançamentos manuais, cartões, parcelas, contas que se repetem, limites por categoria e metas.

É construído sobre o [ezBookkeeping](https://github.com/mayswind/ezbookkeeping) (licença MIT). O README original do projeto base está em [docs/upstream/README.md](docs/upstream/README.md).

## Situação

Em construção. O MVP tem prazo em 31/12/2026 e cobre o mínimo equivalente à planilha. As decisões ficam em [docs/adr](docs/adr).

## Rodar localmente

O passo a passo para o WSL fica em `docs/runbooks/local-wsl.md` (em preparação). Por enquanto, a base sem alterações roda com:

```sh
docker run -p 127.0.0.1:8080:8080 mayswind/ezbookkeeping
```

## Regras do repositório

- Nenhum dado financeiro real, planilha, fatura ou segredo entra no Git.
- Código, commits, issues e PRs em inglês; telas, README e ADRs em português.
- Regras para agentes: [AGENTS.md](AGENTS.md). Como contribuir: [CONTRIBUTING.md](CONTRIBUTING.md). Segurança: [SECURITY.md](SECURITY.md).

## Licença

MIT. Veja [LICENSE](LICENSE) e [NOTICE](NOTICE).
