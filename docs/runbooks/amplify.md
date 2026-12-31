# Ambiente de teste no AWS Amplify

> Cópia de teste, só com dados fictícios. O app de verdade continua no notebook (ADR-0040).
> Atualizado em 2026-12-31. **Ainda não publicado em uma conta AWS:** os passos vêm da documentação.

## Antes

- Conta AWS (pede cartão). O plano **Basic** do Amplify custa US$ 0. Logs no CloudWatch são cobrados à parte acima de 5 GB por mês.
- Região **us-east-1** (São Paulo não roda código de servidor no Amplify).
- No GitHub, criar a branch `amplify-test` a partir da `main`. Ligada à `main`, cada merge gastaria a cota de build.

## Publicar

1. No console do Amplify, criar um app a partir do GitHub: repositório `omatheusgit/financeapp`, branch `amplify-test`, **Root directory** `deploy/amplify`, nome `financeapp-test`. Recusar prévias de pull request, se a tela oferecer.
2. Criar o banco (um push do Git não cria): abrir o CloudShell no console e rodar
   `aws amplifygen3 app edit --app financeapp-test --backend add`.
3. Em **Environment variables**, adicionar `EBK_SECURITY_SECRET_KEY` marcada como **Secret**. Gerar o valor no CloudShell com `openssl rand -hex 32`.
4. **Redeploy**.
5. Abrir o endereço do app, criar a conta de teste.
6. Fechar o cadastro: variável `EBK_USER_ENABLE_REGISTER=false` e **Redeploy**. O endereço é público; até fechar, qualquer pessoa com o link cria conta.

## Atualizar

Levar a `main` para a `amplify-test` (no GitHub, um pull request de `main` para `amplify-test`).

## Limites

| O quê | Efeito |
|---|---|
| 5 vCPU-hora por mês, somando build e uso | Acabou, o app pausa até o mês seguinte, sem cobrança |
| Banco sem uso por 7 dias | Pausa; voltar com `aws amplifygen3 backend resume --app financeapp-test` |
| Primeiro acesso depois de um tempo parado | Demora alguns segundos |
| Envio acima de 6 MB (foto ou arquivo de importação) | Falha |
| Cada publicação | Gasta cerca de 6 a 12 minutos de vCPU: cabem umas 25 a 45 por mês (medido fora da AWS) |
| Fotos e ícones enviados | Somem quando o servidor reinicia (ficam em `/tmp`) |
| Tarefas agendadas do app | Só rodam enquanto o servidor está acordado |

## O que só a primeira publicação mostra

A documentação confirma: até 512 MB de pacote (o nosso tem 132 MB), 2 GB de memória, 60 s por pedido, `/tmp` gravável de 512 MB, processador arm64 no Lambda Web Functions, e conexão direta ao Postgres pelo código do servidor. Que o Amplify roda sobre o Lambda Web Functions é dedução (o pacote dele usa a mesma variável de ambiente), e o Lambda permite iniciar um programa próprio. Falta ver na prática:

- o build do Amplify baixar o Go e compilar dentro da pasta `deploy/amplify`;
- o Node iniciar o servidor em Go lá dentro;
- a conexão com o banco usando a senha temporária.

## Se falhar

- Página "não conseguiu iniciar o servidor": ver os logs do app no console. Causas prováveis: falta do segredo ou do banco.
- Erro no build: conferir a versão do Node (precisa 22 ou mais) e o download do Go em `build.sh`.
- Apagar tudo: apagar o app no console (leva o banco junto).
