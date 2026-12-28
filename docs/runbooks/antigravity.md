# Runbook: continuar o projeto com o Antigravity

> **Atualizado:** 2026-12-28 · Para o dono abrir um agente novo, sem nenhum contexto anterior.
> Dados da máquina e do app em uso ficam fora do repositório, em `~/github/financeapp-handoff.md`.

## 1. Abrir a pasta

O código está no WSL, em `~/github/financeapp`. O Antigravity precisa rodar **dentro do WSL** ou conectado a ele: o aplicativo de desktop Antigravity 2.0 não abre projetos do WSL direto (resposta oficial no fórum da Google em 2026-09-17).

**Terminal (recomendado)**, no Ubuntu. O `agy` já está instalado no WSL (conferido em 2026-12-28); para reinstalar: `curl -fsSL https://antigravity.google/cli/install.sh | bash`.

```sh
cd ~/github/financeapp
git pull --ff-only   # o clone costuma ficar atrás do GitHub
agy                  # se pedir login, ele abre no navegador
```

**Com editor:** use o Antigravity IDE (app separado do 2.0), rode "Remote-WSL: Connect to WSL" e abra `~/github/financeapp` pelo caminho do Linux, não por `\\wsl.localhost`.

## 2. Primeira mensagem para o agente

```text
Este é o projeto financeapp. Antes de qualquer coisa:
1. Leia o AGENTS.md da raiz e docs/runbooks/antigravity.md. Leia ../financeapp-handoff.md se existir.
2. Antes de mexer numa pasta, leia os AGENTS.md da raiz até ela (eles não carregam sozinhos).
3. Rode git status e git log -5. Se não houver mudança minha sem salvar, git checkout main e git pull.
4. Liste os PRs e as issues abertas com gh ... -R omatheusgit/financeapp (sem o -R o gh consulta o
   projeto de origem) e me diga em português o que está pendente. Não mude nada ainda.
Regras: fale comigo em português; o repositório é público (nunca grave dados financeiros reais,
segredos ou detalhes da minha máquina); não altere o app que eu uso sem backup e sem me avisar.
```

## 3. Como trabalhar

As regras completas estão no `AGENTS.md` da raiz. Em resumo, cada mudança tem:

- uma issue com labels, criada antes do PR; uma branch por issue;
- entrada em `changelog.d/`, documentação atualizada e testes, no mesmo PR;
- "i" e passo do tour quando há tela ou função nova (`docs/domain/screen-help.md`);
- merge só com o check "CI result" verde.

Pedidos de como o dono gosta de trabalhar, que não estão no `AGENTS.md`:

- Tela ou visual novo: primeiro a ideia e um protótipo para ele escolher (produto, UX e UI), depois um PR por tela e por plataforma.
- "Pronto" só depois de testar na versão instalada, dizendo o que passou e o que falhou.
- Pedido sobre "o app" vale para computador e celular.
- Economizar tokens: no máximo duas rodadas de revisão por PR.

## 4. Rodar e testar

- Rodar o app: `docs/runbooks/local-wsl.md` (Docker). Go e Node só são necessários para compilar e testar fora do CI, e em 2026-12-28 não estavam no PATH do WSL: sem eles, deixe o CI do PR testar.
- Comandos de teste: seção "Code" do `AGENTS.md`; navegador: `docs/runbooks/e2e.md`.
- Como as partes se ligam: `docs/architecture/README.md`.
- O `localhost:8080` de `local-wsl.md` é a mesma porta do app em uso. Não suba os dois ao mesmo tempo.

## 5. Publicar uma versão no notebook

Cada merge na `main` publica a imagem `ghcr.io/omatheusgit/financeapp:main`. O app em uso fica em `~/teste-ezbk` (SQLite), fora do Git. Os passos, o backup e a volta à versão anterior estão no `financeapp-handoff.md`.
