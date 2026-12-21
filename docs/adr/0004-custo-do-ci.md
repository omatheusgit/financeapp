# ADR-0004: CI só depois da revisão do Gemini

- **Status:** substituída por ADR-0009 (ci-sempre-roda)
- **Data:** 2026-12-17T18:45-03:00
- **Decidido por:** Matheus
- **Substitui:** nenhuma
- **Afeta:** `.github/workflows/`, `.github/rulesets/main.json`, revisor Gemini no notebook

## Contexto

Em 17/12/2026 o repositório ficou privado por algumas horas. No plano grátis isso conta minutos do Actions (2.000/mês), desliga o ruleset da `main` e faz o CodeQL falhar. Só naquele dia foram cerca de 600 minutos: CodeQL 306 e CI 288. Cada push num PR rodava CI e CodeQL (cerca de 14 min), até em PR só de documentação, e o merge na `main` rodava tudo de novo.

## Decisão

O repositório volta a ser público. O CI fica em três etapas: checagem rápida a cada push, depois a revisão do Gemini, e o build pesado só com aprovação.

1. Todo push em PR, inclusive rascunho, roda só o job "Changes and quick checks": procura segredos com o gitleaks nos commits do PR, classifica os arquivos e roda `gofmt` nos `.go` alterados. A rodada semanal procura segredos no histórico inteiro.
2. O Gemini revisa no notebook, sem gastar Actions. Depois de cada revisão ele aplica `gemini:ok` ou `gemini:contested`, e tira o label antigo quando chega commit novo.
3. Backend e frontend rodam quando `gemini:ok` é aplicado, com `ci:run` (forçar o CI sem o Gemini, por exemplo com o notebook desligado) ou em PR do Dependabot, e só na parte que mudou.
4. PR só de documentação não roda build.
5. "CI result" é o único check obrigatório do ruleset. Ele falha enquanto um PR de código espera o Gemini.
6. Não há CI no push da `main` (o PR já testou). Fica uma rodada semanal e o disparo manual. O CodeQL roda na `main`, toda semana e no disparo manual, não em cada PR.

## Consequências

- Um PR de código gasta cerca de 7 min uma vez, em vez de 14 min por push.
- Com o notebook desligado, PRs de código esperam até alguém aplicar `ci:run`.
- Um problema de segurança achado pelo CodeQL aparece depois do merge, na `main`.
