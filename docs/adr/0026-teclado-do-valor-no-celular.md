# ADR-0026: Teclado do valor no celular

- **Status:** aceita
- **Data:** 2026-12-28T02:05-03:00
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `src/components/mobile`, `src/views/mobile`

## Contexto

O teclado do app abre sozinho, faz contas e deixa o Salvar à vista. Matheus testou o teclado do aparelho (iPhone) e gostou da familiaridade. O app também será usado em Android.

## Decisão

O teclado do app continua sendo o padrão. Uma opção em Preferências, guardada em cada aparelho, troca para o teclado do celular, com OK e 00 ao lado do valor, centavos conforme a moeda e Salvar acima do teclado.

## Alternativas consideradas

| Alternativa | Por que não |
|---|---|
| Só o teclado do app | Matheus quer poder usar o do aparelho |
| Só o do aparelho | Não faz contas e no iPhone só abre depois de um toque |

## Consequências

Duas formas de digitar para manter e testar. A aparência do teclado do aparelho não é controlada pelo app.
