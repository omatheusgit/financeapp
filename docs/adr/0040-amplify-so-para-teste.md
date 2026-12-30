# ADR-0040: AWS Amplify como ambiente de teste

- **Status:** aceita
- **Data:** 2026-12-30T20:30-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma (abre uma exceção na 0017)
- **Afeta:** `deploy/amplify/`

## Contexto

Matheus quer testar o app no plano grátis do novo AWS Amplify. Ele roda código de servidor só em Node.js, e o nosso servidor é em Go.

## Decisão

Uma cópia de teste no Amplify, com dados fictícios: um invólucro em Next.js inicia o servidor em Go dentro da função e usa o Postgres do Amplify. O app de verdade e os dados reais continuam no notebook, e o plano de ir depois para a OCI não muda.

## Proibido sem uma nova decisão do dono

- Colocar dados reais nesse ambiente.
- Passar para um plano pago.

## Consequências

O endereço é público. O ambiente pode pausar por cota ou por falta de uso, e arquivos enviados não persistem.
