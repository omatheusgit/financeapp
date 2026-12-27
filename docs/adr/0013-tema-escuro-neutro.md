# ADR-0013: Tema escuro neutro, na linha do GitHub

- **Status:** aceita
- **Data:** 2026-12-27T00:32-03:00 (ISO 8601, horário de Brasília)
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `src/`

## Contexto

Cores vivas e branco puro no escuro incomodavam. O dono comparou três opções e preferiu a linha do GitHub escuro, por ser mais bonita e descansar a vista; analistas e Gemini concordaram.

## Decisão

Escuro com paleta própria (não é o claro escurecido): cinza neutro, sem cor cheia nem branco puro, cor só onde informa. Valores em `src/consts/dark_palette.ts`: fundo `#0f141a`, cartão `#161c24`, borda `#2a333f`, texto `#d3dae3`, apoio `#8b96a5`, links `#7aa7d9`, barras `#5f8cc0`, ação `#3f6fa8`, saída `#e0847f`, entrada `#6dbb8d`, atenção `#cf9f52`. A comemoração é o único momento de cor viva.

## Proibido sem uma nova decisão do dono

- Cores vivas ou branco puro no escuro.
- Valor de cor do escuro fora de `dark_palette.ts`.
- Mudar valores da paleta.

Teste: `src/consts/__tests__/visual_decisions.test.ts`.
