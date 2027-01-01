# ADR-0017: Infraestrutura: notebook agora, OCI depois

- **Status:** aceita (exceção de teste: ver [ADR-0040](0040-amplify-so-para-teste.md))
- **Data:** 2026-12-27T00:44-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `deploy/`

## Contexto

Foram comparados Vercel com Supabase, OCI Always Free e o notebook.

## Decisão

O app continua no notebook (Docker Compose e Tailscale). Depois vai para a OCI, com o mesmo Compose. Sem Vercel, Supabase, Kubernetes ou RPA.

## Proibido sem uma nova decisão do dono

- Publicar o app na internet ou em outro provedor.
- Trocar o banco por um serviço gerenciado.
