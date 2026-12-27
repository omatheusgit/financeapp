# Experiência do visual com vida

> **Atualizado:** 2026-12-27 · **Decisões em vigor:** ADR-0002 · **Base:** `direcao-visual.md` e o protótipo aprovado (artboards `ProtoCelular`, `ProtoWeb`)
> **Resumo:** o que cada tela mostra primeiro, o que se mexe, quando o assistente aparece e como se comemora. Menu e função não mudam. Turma, cores, curvas e desenho são do UI. Onde este arquivo e `direcao-visual.md` divergirem sobre movimento e personagem, vale este.

## 1. Regras para todas as telas

### Movimento

| Momento | Regra |
|---|---|
| Chegada na tela | blocos sobem em sequência: 240 ms cada, 30 ms entre eles, no máximo 5 passos, tudo parado em até 400 ms. Do sexto bloco em diante, todos entram no quinto passo |
| Troca de aba ou de item da barra | o conteúdo desliza no sentido da aba, até 240 ms; menu, abas e barra ficam parados |
| Abrir formulário ou folha | sobe de baixo (celular) ou aparece no centro (computador), até 240 ms |
| Voltar de um detalhe ou fechar um formulário | a tela já está montada, na mesma posição de rolagem; não entra de novo |
| Trocar mês ou filtro | só o conteúdo que mudou faz uma passagem suave de 160 ms, sem sequência |
| Toque em botão ou cartão | encolhe um pouco enquanto pressionado |
| Trocar o tema | cores mudam suavemente, 200 ms |

- A animação mexe só em posição, escala e opacidade. Ela **nunca** atrasa dado, foco, teclado ou toque.
- Dado que demora mostra um esqueleto com a forma do bloco. Quando chega, ocupa o lugar sem repetir a entrada.
- Valor conta até o número novo só quando mudou desde a última vez que a pessoa o viu, e só no número principal do Início. Durante a contagem, o leitor de tela recebe o valor final.
- Barra cresce uma vez, na chegada; depois, só do valor antigo ao novo.
- Uma coisa chama atenção por vez: primeiro a tela monta, depois o assistente fala.
- **Reduzir movimento** desliga tudo, inclusive confete, contagem, piscar e flutuar. O assistente e o texto continuam.

### Assistente (a turma)

- **Um assistente por tela**, sempre no mesmo lugar: no cartão de resumo do topo ou no estado vazio. A exceção é o Início, onde a turma inteira aparece junta.
- Cada área tem o seu, e ele não troca. Sugestão para o UI: moeda no dinheiro do dia a dia (Início, lançar), porquinho em guardar (metas, caixinhas), cartão em bancos, cartões e faturas, caixinha em planejar e limites, nota em relatórios.
- **Três humores:** normal, atenção (algo atrasado ou estourado) e comemorando (só logo depois de uma ação que deu certo).
- **Balão** só quando há algo verdadeiro e útil a dizer, com dado que o app já tem: uma frase de até 60 caracteres. Sem frase, o assistente fica quieto. Nunca há dois balões na tela.
- Não cobre número, nome, botão nem campo; não fica dentro de linha de lista nem de tabela; não aparece em diálogo de confirmação, erro técnico ou segurança.
- Nunca repreende. Estouro e atraso dizem o fato e o próximo passo.
- **Parado:** pisca de vez em quando. Só no Início ele também flutua. Fora da tela ou com o app em segundo plano, para.
- **Toque:** reage em até 600 ms e não faz mais nada. Ele não é atalho para função nenhuma.
- É enfeite para o leitor de tela; o texto do balão é lido normalmente.
- Com os valores ocultos (olho), balão e comemoração não mostram número.

### Comemoração

| Tipo | Quando | Como |
|---|---|---|
| **Cheia** (como no protótipo) | primeiro gasto anotado do dia; primeira conta paga do dia; acabaram as contas atrasadas; meta completada; fila de revisão zerada | cobre a tela, assistente grande, confete, título e uma frase. **Fecha sozinha em 1,8 s**; um toque ou Esc fecha na hora |
| **Curta** | os outros gastos e contas pagas do dia; guardar numa meta ou caixinha | cartão com o assistente e um pouco de confete, sem bloquear a tela. Some sozinho em 2,5 s; com ação ("Lançar outro"), em 4 s |

- Só aparece **depois** que o app confirmou o salvamento. Erro mostra o erro, sem festa.
- Gasto que estoura um limite não tem confete: cartão curto, assistente em atenção e "Passou R$ X do limite de Lazer". Esse aviso aparece só nessa hora.
- Editar, apagar, duplicar, importar e desfazer não comemoram.
- Entrada e transferência usam sempre a curta.
- Sem internet: curta, "Anotado. Envio quando a internet voltar".
- Ela substitui o aviso "Gasto salvo" (não há dois avisos) e mantém a ação "Lançar outro"; depois da cheia, a ação aparece no cartão curto.
- Com reduzir movimento, toda comemoração é o cartão curto, parado.

### Abertura

Só quando o app abre do zero: fundo azul, turma e nome, **no máximo 800 ms**. O app carrega por baixo, um toque pula, e voltar do segundo plano não mostra de novo. Se houver bloqueio por senha, o teclado já fica pronto quando ela termina.

## 2. Tela por tela

Cada item vale para celular e computador, salvo indicação.

### 1. Início
- **Objetivo:** saber em 3 segundos quanto sobra e o que precisa de ação.
- **Primeiro:** cartão azul com "Ainda dá pra gastar", o número, a turma e o balão. Depois, contas a vencer.
- **Turma:** as cinco no cartão azul; só quem tem o que dizer muda de humor e segura o balão. No computador estreito e no celular, elas não podem empurrar "Contas a vencer" para fora da primeira tela.
- **Balão:** é a situação do dia que a faixa do dia já mostra (humor, motivo e ação). A faixa vira o balão e não se repete em outro lugar.
- **Ajuda:** entrada em sequência, contagem, barras, turma flutuando e reagindo ao toque.
- **Atrapalha:** repetir contagem e entrada a cada volta (é a tela mais aberta). Personalizar não tem animação de entrada nem assistente; arrastar blocos segue como hoje.

### 2. Anotar gasto
- **Objetivo:** salvar em poucos toques, várias vezes ao dia.
- **Primeiro:** valor e teclado, prontos para digitar no primeiro instante.
- **Assistente:** nenhum enquanto digita; a altura é do teclado e das categorias. Aparece na comemoração.
- **Ajuda:** folha subindo, tecla e categoria respondendo ao toque, comemoração ao salvar.
- **Atrapalha:** animar o valor digitado, atrasar o teclado, mover categorias. Falta de categoria destaca as opções, sem tremer a tela.
- **Depois de salvar:** volta para onde estava.

### 3. Contas a pagar
- **Objetivo:** ver o que está atrasado ou vencendo e marcar como pago.
- **Primeiro:** "Falta pagar" e as atrasadas.
- **Assistente:** no resumo do topo; atenção com atraso ("1 atrasada há 13 dias"), normal sem atraso.
- **Ajuda:** depois de pagar, a linha desce para Pagas, o total se ajusta e vem a comemoração. O humor muda junto.
- **Atrapalha:** animar cada linha da lista, ou mudar a linha de lugar antes da confirmação. O calendário não tem assistente.

### 4. Movimentações
- **Objetivo:** achar e conferir o que entrou e saiu.
- **Primeiro:** Entrou, Saiu e Sobrou do mês, e a lista por dia.
- **Assistente:** pequeno no cartão do mês, rola junto com ele; grande no mês vazio.
- **Ajuda:** o lançamento recém-salvo pisca uma vez (até 1,4 s) quando a lista aparece.
- **Atrapalha:** lista longa. Só o cabeçalho e o primeiro cartão entram em sequência; rolar, buscar, carregar mais e filtrar não animam linha. Calendário e Comprovantes sem assistente, salvo vazios.

### 5. Planejar (só celular)
- **Objetivo:** ver a situação de contas, limites e metas e entrar na certa.
- **Primeiro:** os três cartões, com o que está em atraso ou estourado.
- **Assistente:** um, no alto, com o balão do assunto mais urgente dos três.
- **Ajuda:** cartões grandes subindo em sequência e encolhendo ao toque.
- **Atrapalha:** um personagem em cada cartão.

### 6. Limites
- **Objetivo:** ver onde ainda cabe gasto.
- **Primeiro:** estourados, depois os perto do limite.
- **Assistente:** no topo; atenção se algo estourou ou passou de 80%.
- **Ajuda:** barras crescendo na chegada; a barra anda do valor antigo ao novo depois de editar um limite.
- **Atrapalha:** barra pulsando ou vermelho piscando; animar enquanto se digita o limite.

### 7. Metas e caixinhas
- **Objetivo:** ver o quanto já juntou e o quanto falta.
- **Primeiro:** total guardado e o progresso de cada uma.
- **Assistente:** porquinho no resumo do topo; no vazio, convida a criar a primeira.
- **Ajuda:** progresso enchendo; guardar anima a barra e mostra a comemoração curta; completar a meta mostra a cheia, uma vez, no momento do aporte.
- **Atrapalha:** comemorar toda vez que a meta completa é aberta; animar o gráfico e a conferência de rendimento da caixinha.

### 8. Bancos e cartões
- **Objetivo:** ver onde o dinheiro está.
- **Primeiro:** patrimônio e os saldos por tipo.
- **Assistente:** no cartão do patrimônio. Logos dos bancos não se mexem nem dividem espaço com ele.
- **Ajuda:** cartões de resumo e de grupo entrando; linha do patrimônio desenhada uma vez.
- **Atrapalha:** contagem em saldo (a pessoa compara com o banco); animação enquanto se arrasta para ordenar; assistente na conciliação.

### 9. Relatórios
- **Objetivo:** comparar meses e categorias.
- **Primeiro:** o resumo do mês e o primeiro gráfico.
- **Assistente:** pequeno, ao lado do título do resumo; balão só com uma comparação que a tela já calcula. Grande no vazio.
- **Ajuda:** barras crescendo uma vez ao abrir a aba.
- **Atrapalha:** contagem em número comparado; refazer o gráfico do zero ao trocar mês (as barras passam do valor antigo ao novo); tabelas animadas.

### 10. Abertura, login, cadastro e desbloqueio
- **Objetivo:** entrar rápido.
- **Primeiro:** o campo de usuário, senha ou código, já com foco como hoje.
- **Assistente:** turma na abertura e na ilustração do login; no desbloqueio, um só, acima do código. Ele não espia nem reage à digitação de senha.
- **Ajuda:** o cartão do formulário entra uma vez.
- **Atrapalha:** qualquer coisa que atrase o foco; festa ao entrar. Erro de senha mostra a mensagem, sem tremer.

### 11. Demais telas

| Tela | Primeiro | Assistente | Ajuda | Atrapalha |
|---|---|---|---|---|
| Parcelas | quanto falta pagar | no resumo | barra de parcelas pagas | animar a lista de compras |
| Assinaturas | total por mês e o que subiu | no resumo; atenção se algo subiu | cartões entrando | piscar o que subiu |
| Me devem | total a receber | no resumo | comemoração curta ao receber | festa cheia |
| Viagens | quanto resta do orçamento | no resumo | barra enchendo | animar gastos da viagem |
| Projeção | saldo dos próximos meses | no título; atenção se ficar negativo | linha desenhada uma vez | contagem nos meses |
| Revisar | o próximo cartão | no vazio e no fim | cartão sai para o lado; cheia ao zerar | festa a cada cartão |
| Estatísticas | o gráfico escolhido | só no vazio | transição do gráfico | redesenho em sequência a cada filtro |
| Configurações (e Mais) | a lista | um no topo de Mais ou da página inicial; nenhum nas subpáginas e formulários | entrada da lista | personagem em segurança, dados ou exclusão |

## 3. Aceite de cada PR de tela

1. Tudo no lugar em até 400 ms e tocável desde o primeiro quadro.
2. Voltar de um detalhe não repete a entrada.
3. O assistente aparece onde este arquivo diz, sem cobrir nada, em 360 px e em 1366x768, claro e escuro.
4. Com reduzir movimento, nada se mexe e nada some.
5. Nenhuma função, item de menu ou ação deixa de existir, e os testes de navegador passam sem esperas novas.
