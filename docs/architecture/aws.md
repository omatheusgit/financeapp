# Ir para a AWS

> Preparação para uma possível mudança do app para a AWS: o desenho proposto e o que já está pronto.
> Nada disto está no ar. A mudança pede decisão do dono (ADR nova no lugar da 0017).
> Atualizado 2027-01-01 · ADR-0017, ADR-0040

## Desenho proposto

Uma máquina pequena com o mesmo `deploy/compose.yaml` do repositório. É o desenho já previsto para a OCI, então serve para as duas.

```
celular e computador ──Tailscale (HTTPS)──> máquina (Lightsail): app + PostgreSQL ──> backup cifrado (S3)
```

| Opção | Quando faz sentido | Custo e cuidado |
|---|---|---|
| **Lightsail + Compose** (proposta) | Uma pessoa ou poucas próximas | US$ 12 por mês com 2 GB; US$ 7 com 1 GB, sem teste nesse tamanho |
| A mesma, com banco RDS | Quando não quiser cuidar do banco | Cobrado à parte; não orçado |
| ECS ou Fargate + RDS | Muitos usuários | Mais peças e mais custo, sem ganho hoje |
| Amplify | Só teste, com dados fictícios (ADR-0040) | Grátis; ver `../runbooks/amplify.md` |

Preços da [tabela do Lightsail](https://aws.amazon.com/lightsail/pricing), vistos em 2027-01-01. Confira antes de contratar.

## Regras que o desenho tem de respeitar

- **Uma só cópia do app.** As tarefas agendadas rodam dentro do servidor, e a proteção contra envio repetido fica na memória. Duas cópias rodariam as tarefas em dobro.
- **Nada aberto para a internet.** Acesso pelo Tailscale. Abrir o app ao público é outra decisão, com revisão de segurança antes.
- **A mesma `EBK_SECURITY_SECRET_KEY`** do notebook. Com outra, sessões e verificação em duas etapas param de funcionar.
- **Alerta de gasto** criado na conta AWS antes de criar a máquina.

## O que já está pronto

- Testes de servidor e de navegador passam com PostgreSQL (conferido em 2027-01-01; o CI ainda usa SQLite).
- Levar o banco do notebook para o PostgreSQL: `../runbooks/sqlite-to-postgres.md`.
- Fotos podem ir para o S3 sem chave fixa no servidor: com `s3_access_key_id` vazio, vale a permissão da própria máquina (onde a AWS oferece isso, como no EC2 e no ECS; no Lightsail, use chave). Na máquina única, a pasta local com backup já basta.

## O que falta, depois da decisão

1. Conta AWS, alerta de gasto e a máquina.
2. Backup com destino no S3 (hoje vai para o Drive).
3. Ensaio completo: copiar o banco, comparar os números e só então trocar o endereço no celular.
4. Imagem `arm64`, só se a máquina for Graviton (EC2) ou OCI Ampere.
5. Pipeline de publicação na máquina: `pipeline.md`.
