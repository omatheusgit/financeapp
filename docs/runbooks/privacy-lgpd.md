# Runbook: privacidade e LGPD (checklist mínimo)

> **Atualizado:** 2026-12-20 · **Decisões em vigor:** ADR-0001, ADR-0002

Uso pessoal fica fora da LGPD (Lei 13.709/2018, art. 4º, I). Como o repositório é público e outra pessoa pode instalar o app, este texto diz com exatidão o que o app guarda, registra e apaga, e o que ele **não** faz. Foi escrito a partir do código; onde o código não faz algo, está escrito que não faz.

## 1. O que o app guarda e onde

| Dado | Onde | Observação |
|---|---|---|
| Usuário, e-mail, apelido, hash da senha, configurações | Banco (PostgreSQL no `deploy/`; SQLite no binário em `data/ezbookkeeping.db`) | A senha vai com hash, nunca em texto. |
| Contas, categorias, tags, transações (valor, descrição, local), modelos, agendamentos | Banco | Valores e descrições ficam em texto no banco. |
| Tabelas dos módulos `pkg/finance` (cartões, parcelas, contas a pagar, metas, limites, chaves de idempotência) | Banco | Mesmo banco, mesmas regras. |
| Trilha de auditoria (`finance_audit_event`) | Banco | Guarda IP, ID da requisição e o antes/depois de cada alteração. Só é escrita, nunca alterada ou apagada pelo app. |
| Histórico de logins (`finance_login_event`) | Banco | Guarda IP, navegador/sistema (`User-Agent`) e horário. |
| Sessões (tokens) | Banco | Tokens de login do usuário. |
| Fotos de transações, ícones e avatar | Pasta `storage` (volume `app-storage` no Docker) | Arquivos comuns, sem criptografia. |
| Logs | Volume `app-log` (`log/ezbookkeeping.log`) e console | Veja a seção 3. Rotação desligada por padrão (`log_file_rotate = false`): os logs ficam guardados sem limite até você ligar `log_file_rotate = true` (ou `EBK_LOG_LOG_FILE_ROTATE=true`), que ativa 100 MB por arquivo e 7 dias. |
| Backups | `~/financeapp-backups` e cópia no Google Drive | `.tar.gz.age`, criptografado com age (seção 5). Contêm banco, `storage` e `deploy/.env`. |

O app não envia dados financeiros a terceiros por conta própria. Integrações opcionais (cotações, mapas, login OAuth, LLM) só rodam se forem configuradas.

## 2. Exportar e apagar

### Exportar tudo

Não existe um comando de exportação completa no upstream. O que existe:

- **Transações:** tela Configurações > Dados > exportar, ou `GET /api/v1/data/export.csv` e `/api/v1/data/export.tsv` (usuário logado). Pela linha de comando: `ezbookkeeping userdata transaction-export --username X --file f.csv`.
- **Todo o resto** (fotos, modelos, módulos de finanças, auditoria, histórico de logins, perfil): só pelo backup completo, `scripts/backup/backup.sh` (veja `docs/runbooks/backup.md`). Para entregar os dados a uma pessoa titular, restaure o backup numa cópia separada (exercício de restauração) e extraia o que for dela.

### Apagar

| Ação | Como | O que realmente acontece |
|---|---|---|
| Apagar os dados do usuário | Configurações > Dados > limpar tudo (`POST /api/v1/data/clear/all.json`, pede a senha) | Marca como apagados (`deleted=1`) modelos, transações, contas, categorias, tags, grupos de tags, fotos (só o registro), ícones, predefinições de importação, cotações próprias e explorações. |
| Apagar só transações | `POST /api/v1/data/clear/transactions.json` ou `.../by_account.json` | Idem, só para transações. |
| Apagar o usuário | `ezbookkeeping userdata user-delete --username X` (não há tela nem endpoint web) | Marca o usuário como apagado e revoga todas as sessões. Os dados dele continuam no banco. |

O que o código **não** faz hoje, por isso exige ação manual para o apagamento ser de verdade:

1. A exclusão é lógica (`deleted=1`). As linhas continuam no banco e entram nos backups.
2. Os arquivos de fotos e ícones em `storage` não são removidos: não há chamada à função de apagar arquivo em nenhum fluxo do app.
3. "Limpar tudo" não revoga sessões nem apaga o perfil (usuário, e-mail). Não cobre as tabelas de `pkg/finance`, a trilha de auditoria nem o histórico de logins.
4. Os backups antigos (local e Drive) continuam com os dados até saírem da rotação (14 locais, 30 no Drive).

Para um apagamento definitivo: rode o comando de apagar usuário, remova os arquivos do volume `app-storage`, apague as linhas do usuário (`uid`) no banco com SQL conferido numa cópia antes, e apague os backups que contêm os dados (local e Drive). Não há script para isso; é uma lacuna conhecida.

## 3. O que o app registra em log

Verificado em `pkg/log`, `pkg/middlewares/request_log.go` e nos `log.*f` de `pkg/api`.

**Log de requisição** (`log_request = true` por padrão): uma linha por chamada à API com status, código de erro, **ID numérico do usuário**, **IP do cliente**, método, **caminho com a query string** e tempo. Não registra corpo nem cabeçalhos. A query string pode conter filtros de busca: palavra-chave, faixa de valor e datas de `transactions/list` e do export. As rotas de foto, ícone, avatar e proxy de mapa (token na query string) ficam fora desse log.

**Log de aplicação:**

- Usa o ID numérico (`uid:N`) para identificar o usuário na maior parte das linhas.
- **Nome de login:** falhas de login registram o texto digitado em `LoginName` (usuário ou e-mail). Quem digita a senha no campo errado grava a senha no log. Não corrigido neste PR; risco baixo para uso pessoal, relevante para terceiros.
- Valores e descrições de transações não aparecem nas mensagens de log, exceto nos modos abaixo.
- **Vazamento encontrado e corrigido neste PR:** o login por código de recuperação do 2FA gravava o código de recuperação no log (nível info). Agora a linha não traz o código. Teste: `TestLogCallsDoNotPrintCredentials` em `pkg/api`.

**Modos que só devem ligar para depurar e desligar depois:**

- `log_query = true` (`[database]`): registra cada SQL com seus argumentos, ou seja, valores, descrições e e-mails.
- `level = debug` (`[log]`): registra respostas de OAuth (perfil e e-mails do provedor), respostas de cotações e o corpo das chamadas a LLM.

Ambos estão desligados por padrão. Os logs ficam no volume `app-log`; quem tem acesso ao volume lê tudo isso.

## 4. Disco cifrado do notebook

O app **não criptografa** o banco nem os anexos em repouso. A proteção contra roubo ou perda do notebook é a criptografia do disco. No Windows (o WSL e os volumes do Docker ficam no disco do Windows):

1. PowerShell como administrador: `manage-bde -status C:`
2. Confira `Status da conversão: Totalmente criptografado` e `Método de criptografia` AES. Se estiver desligado, ative em Configurações > Privacidade e segurança > Criptografia de dispositivo, ou BitLocker no Painel de Controle.
3. Guarde a chave de recuperação na conta Microsoft ou no gerenciador de senhas, nunca no mesmo notebook.
4. Bloqueio de tela por senha e atualizações do Windows em dia.

Registre abaixo a data da última conferência. Sem BitLocker (edição Home sem suporte), use a criptografia de dispositivo ou outra ferramenta de disco inteiro.

## 5. Backup cifrado com age

O detalhamento está em `docs/runbooks/backup.md` (seção "Criptografia com age"); aqui só o essencial:

- `BACKUP_AGE_RECIPIENT` (chave **pública**, `age1...`) fica em `~/.config/financeapp/backup.env`, fora do repositório. O `daily.sh` exige criptografia, e o envio ao Drive recusa arquivo sem o cabeçalho do age.
- A chave **privada** é gerada com `age-keygen -o ~/.config/financeapp/backup-key.txt`; o conteúdo deve ser guardado no gerenciador de senhas. Sem ela os backups não abrem. Ela nunca vai junto com os backups.
- O backup leva `deploy/.env` (segredo das sessões e senha do banco), por isso um `.tar.gz` sem `.age` não deve sair do notebook.
- O token do rclone/Google Drive fica em `~/.config/rclone/rclone.conf`, no notebook.

## 6. Checklist mínimo

Baseado no *Guia Orientativo de Segurança da Informação para Agentes de Tratamento de Pequeno Porte* (ANPD, 2021). Resumo próprio, sem copiar o texto do guia; leia o guia para o detalhe.

| Item | Situação | Onde |
|---|---|---|
| Saber quais dados pessoais são tratados e onde ficam | Feito | Seção 1 |
| Acesso só por pessoas autorizadas, senha própria, 2FA disponível | Feito (senha com hash, 2FA, cadastro desligado por padrão) | `deploy/.env.example` |
| Trilha de quem fez o quê | Feito | Auditoria (#177), histórico de logins (#178) |
| Registro (log) sem dados desnecessários | Parcial: nome digitado no login e query string entram no log | Seção 3 |
| Cópia de segurança, cifrada, com restauração testada | Feito | `backup.md` |
| Criptografia do disco do equipamento | Manual: conferir BitLocker | Seção 4 |
| Atender pedido de acesso/cópia do titular | Parcial: export de transações; o resto só por backup | Seção 2 |
| Atender pedido de eliminação | Parcial: exclusão lógica, sem apagar arquivos nem backups | Seção 2 |
| Aviso de incidente (comunicar ANPD e titulares) | Manual: sem processo automático | Guia da ANPD |
| Sistemas e dependências atualizados | Feito | `docs/runbooks/update.md`, `upstream-sync.md` |

## Registro de conferências

| Data | BitLocker (`manage-bde -status`) | Observação |
|---|---|---|
