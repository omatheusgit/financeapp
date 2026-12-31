# Experiência do visual com vida

> **Atualizado:** 2026-12-27 · **Decisões em vigor:** ADR-0002 · **Base:** `direcao-visual.md` e o protótipo aprovado (artboards `ProtoCelular`, `ProtoWeb`)
> **Resumo:** o que cada tela mostra primeiro, o que se mexe, quando o assistente aparece e como se comemora. Menu e função não mudam. Turma, cores, curvas e desenho são do UI. Onde este arquivo e `direcao-visual.md` divergirem sobre movimento e personagem, vale este.

## 1. Regras para todas as telas

### Movimento

| Momento | Regra |
|---|---|
| Chegada na tela | só no celular, blocos sobem em sequência: 240 ms cada, 30 ms entre eles, no máximo 5 passos, tudo parado em até 400 ms. No computador a tela abre na hora (ADR-0021). Do sexto bloco em diante, todos entram no quinto passo |
| Troca de aba ou de item da barra | no celular o conteúdo desliza no sentido da aba, até 240 ms; menu, abas e barra ficam parados |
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

### Assistente solto (a turma)

É um companheiro pequeno que fica **por cima da tela**, como um pet, sem cartão nem quadrado em volta. Um de cada vez; a turma inteira só aparece na abertura, no login, no carregamento e na comemoração cheia. Cada área tem o seu (tabela em `direcao-visual.md`, seção 0). Humores: normal, atenção, comemorando e vazio.

**Onde fica**
- Celular: canto inferior esquerdo (os valores ficam à direita e não podem ser cobertos), acima da barra, a 8 px da borda, com 48 px. Computador: canto inferior direito do conteúdo, a 24 px, com 56 px. Área de toque de 44 px no mínimo.
- O canto acima é só o ponto de partida (ADR-0024 e 0032). Arrasta para qualquer lugar (no celular, entre o topo e a barra), fica onde for solto e o app lembra. Sem faixa atrás dele.
- Toda tela ganha, no fim da rolagem, um espaço do tamanho dele mais 8 px: o último item, valor ou botão nunca fica embaixo.
- No celular ele nunca cobre a barra nem o "+". No resto, a pessoa o arrasta para onde não atrapalhe. Aviso ou faixa no rodapé empurra ele para cima.

**Como um pet**
- Parado, respira e pisca. De vez em quando (a cada 20 a 30 s) dá uns passos pela borda de baixo, no máximo 40 px no celular e 120 px no computador, e volta ao canto.
- Sozinho, nunca anda para cima de outro lugar, segue o dedo ou o mouse, ou se mexe enquanto a pessoa rola. Só segue o dedo ou o mouse enquanto é arrastado.
- Trocar de área: um sai pela borda e o outro entra, em até 300 ms, depois que a tela já montou.

**Quando sai do caminho**

| Situação | O que acontece |
|---|---|
| Rolando a tela | abaixa para fora em 160 ms e volta 600 ms depois de parar |
| Campo em foco, teclado aberto ou digitando valor, senha ou busca | some; volta quando o foco sai |
| Formulário, folha, diálogo, menu de ações, linha arrastada, ordenar, Personalizar | some |
| Login, cadastro, desbloqueio, segurança, dados, exclusão, erro técnico | não existe |
| Tela com menos de 500 px de altura, texto do app em "extra grande" ou maior, impressão | começa guardado |

**Falar**
- Toque: ele reage e abre um balão com a situação da área. Sem nada a dizer, só reage.
- Celular: a reação ao toque é sorteada sem repetir a anterior; segurar faz carinho, soltar e arremessar também reagem, 5 toques seguidos irritam. Iguais para todos (`src/lib/companion_reactions.ts`). Com problema na tela, sem dança, cambalhota, moedas ou cochilo; com "reduzir movimento", nada se mexe.
- Sozinho, abre o balão só com algo que pede atenção, no máximo uma vez por dia por assunto, depois que a tela montou. Fecha em 6 s, ao rolar, ao tocar fora ou com Esc. O tempo para enquanto o mouse ou o foco está nele.
- Uma frase de até 60 caracteres, com dado que o app já tem. O balão fica dentro da tela e é o único lugar onde ele cobre conteúdo, por pouco tempo.
- Fechado o balão, o humor de atenção e o selo continuam. O balão nunca é o único lugar de uma informação ou ação: a tela já mostra tudo.
- As regras de humor e de texto são do analista financeiro. Nunca repreende.

**Guardar e trazer**
- O balão tem "Guardar". Arrastar o assistente para fora da borda lateral também guarda.
- Guardado, sobra uma aba de 14 px na borda, com área de toque de 44 px; tocar traz de volta. Ele não fala nem se mexe.
- "Mostrar assistente", em Preferências, desliga também a aba. A escolha vale para o aparelho e é lembrada.

**Acessibilidade**
- É um botão, depois do conteúdo na ordem de foco, com nome e situação: "Assistente Caixinha: 1 conta atrasada". Abrir a tela nunca leva o foco para ele.
- Balão automático é anunciado uma vez, sem interromper. Passos, respiração e piscar não são anunciados.
- Com **reduzir movimento**: aparece parado no canto, sem passos, respiração, entrada ou saída animada (troca direta). Balão, humor, selo e guardar continuam.
- Com os valores ocultos (olho), o balão e o nome lido não têm número.

### Comemoração

| Tipo | Quando | Como |
|---|---|---|
| **Cheia** (como no protótipo) | primeiro gasto anotado do dia; primeira conta paga do dia; acabaram as contas atrasadas; meta completada; fila de revisão zerada | cobre a tela, assistente grande, confete, título e uma frase. **Fecha sozinha em 1,8 s**; um toque ou Esc fecha na hora |
| **Curta** | os outros gastos e contas pagas do dia; guardar numa meta ou caixinha | o próprio assistente solto comemora, com um balão e um pouco de confete, sem bloquear. Some sozinho em 2,5 s; com ação ("Lançar outro"), em 4 s. Guardado ou desligado, vira o aviso simples |

- Só aparece **depois** que o app confirmou o salvamento. Erro mostra o erro, sem festa.
- **Sem festa com problema.** Se depois da ação a sobra ficar negativa, houver conta atrasada ou limite estourado, não há comemoração cheia, confete nem pulo, só o balão curto. Vale para todos os casos da tabela.
- Comemora o hábito ou a dívida quitada, nunca o gasto: o texto não sugere que gastar melhorou o saldo.
- Resgate de caixinha ou poupança não comemora.
- Gasto que estoura um limite não tem confete: balão curto, assistente em atenção e "Passou R$ X do limite de Lazer". Esse aviso aparece só nessa hora.
- Editar, apagar, duplicar, importar e desfazer não comemoram.
- Entrada e transferência usam sempre a curta.
- Sem internet: curta, "Anotado. Envio quando a internet voltar".
- Ela substitui o aviso "Gasto salvo" (não há dois avisos) e mantém a ação "Lançar outro"; depois da cheia, a ação aparece no balão curto.
- Com reduzir movimento, toda comemoração é o balão curto, parado.

### Abertura

Só quando o app abre do zero: fundo azul, turma e nome, **no máximo 800 ms**. O app carrega por baixo, um toque pula, e voltar do segundo plano não mostra de novo. Se houver bloqueio por senha, o teclado já fica pronto quando ela termina.

### Ícone "i" (explicação)

- Ao lado do título do bloco, área de toque de 44 px. Abre por clique, toque e teclado, nunca só ao passar o mouse; fecha com Esc ou tocando fora.
- Texto curto, sem jargão, conferido com a regra no código. Nome acessível "Como funciona: <assunto>".
- Toda tela de menu e todo bloco do Início têm o seu (ADR-0019), sem cobrir valor nem botão. No computador o da tela fica na barra do topo. O assistente sai da frente enquanto está aberto.
- Componente único: `ExplainTip` (`src/components/desktop` e `src/components/mobile`), textos em `explain.*` nos locales.

### Tutorial guiado (#421, #422, #475)

- Usuário novo, ao fechar os três passos iniciais: oferta com "Ver tudo agora" (percorre as telas na ordem do menu), "Aos poucos" (cada tela se explica na primeira visita) e "Agora não". A resposta fica no servidor.
- Quem já usava o app não recebe cartões sozinhos.
- Rever: menu do avatar, "Ver o tour completo" e "Explicar esta tela"; "Explicar esta tela" no fim de todo "i"; no celular, "Ver o tour completo" no Menu e o "i".
- Cada passo destaca um elemento, com a Moeda, a tela e o contador, Voltar e Próximo. "Sair do tour" (ou Esc) para; nos cartões de primeira visita, "Não mostrar mais" desliga. Não grava dados nem pede ação.
- Nenhum cartão abre por cima de um diálogo, menu ou folha.
- O cartão não cobre o destaque; tela baixa ou sem espaço vira folha em cima ou embaixo. Assistente guardado: cartão sem o personagem. Reduzir movimento: sem transição.
- Passos e como acrescentar um: `docs/domain/screen-help.md`.

## 2. Tela por tela

Cada item vale para celular e computador, salvo indicação.

### 1. Início
- **Objetivo:** saber em 3 segundos quanto sobra e o que precisa de ação.
- **Primeiro:** cartão azul com "Quanto sobra no mês", o número, a turma e o balão. Depois, contas a vencer.
- **Assistente:** Moeda, solta. O cartão azul fica só com o número. A faixa do dia continua, com suas ações, sem o rosto; o balão diz só o humor e o motivo.
- **Ajuda:** entrada em sequência, contagem, barras, assistente entrando depois de tudo montado.
- **Atrapalha:** repetir contagem e entrada a cada volta (é a tela mais aberta). Personalizar não tem animação de entrada nem assistente; arrastar blocos segue como hoje.

### 2. Anotar gasto
- **Objetivo:** salvar em poucos toques, várias vezes ao dia.
- **Primeiro:** valor e teclado, prontos para digitar no primeiro instante.
- **Assistente:** some ao abrir o lançamento. Volta para comemorar depois de salvar.
- **Ajuda:** folha subindo, tecla e categoria respondendo ao toque, comemoração ao salvar.
- **Atrapalha:** animar o valor digitado, atrasar o teclado, mover categorias. Falta de categoria destaca as opções, sem tremer a tela.
- **Depois de salvar:** volta para onde estava.

### 3. Contas a pagar
- **Objetivo:** ver o que está atrasado ou vencendo e marcar como pago.
- **Primeiro:** "Falta pagar" e as atrasadas.
- **Assistente:** Caixinha; atenção com atraso ("1 atrasada há 13 dias"), normal sem atraso.
- **Ajuda:** depois de pagar, a linha desce para Pagas, o total se ajusta e vem a comemoração. O humor muda junto.
- **Atrapalha:** animar cada linha da lista, ou mudar a linha de lugar antes da confirmação. O calendário não tem assistente.

### 4. Movimentações
- **Objetivo:** achar e conferir o que entrou e saiu.
- **Primeiro:** Entrou, Saiu e Sobrou do mês, e a lista por dia.
- **Assistente:** Moeda, calada na lista; no mês vazio, convida a lançar.
- **Ajuda:** o lançamento recém-salvo pisca uma vez (até 1,4 s) quando a lista aparece.
- **Atrapalha:** lista longa. Só o cabeçalho e o primeiro cartão entram em sequência; rolar, buscar, carregar mais e filtrar não animam linha.

### 5. Menu (só celular)
- **Objetivo:** chegar a qualquer tela e ver o que está atrasado ou estourado.
- **Primeiro:** os grupos, com o aviso em vermelho na linha.
- **Assistente:** Cartão.
- **Ajuda:** grupos entrando em sequência; ao voltar, nada se repete.
- **Atrapalha:** um personagem em cada linha.

### 6. Limites
- **Objetivo:** ver onde ainda cabe gasto.
- **Primeiro:** estourados, depois os perto do limite.
- **Assistente:** Caixinha; atenção se algo estourou ou passou de 80%.
- **Ajuda:** barras crescendo na chegada; a barra anda do valor antigo ao novo depois de editar um limite.
- **Atrapalha:** barra pulsando ou vermelho piscando; animar enquanto se digita o limite.

### 7. Metas e caixinhas
- **Objetivo:** ver o quanto já juntou e o quanto falta.
- **Primeiro:** total guardado e o progresso de cada uma.
- **Assistente:** Porquinho; no vazio, convida a criar a primeira.
- **Ajuda:** progresso enchendo; guardar anima a barra e mostra a comemoração curta; completar a meta mostra a cheia, uma vez, no momento do aporte.
- **Atrapalha:** comemorar toda vez que a meta completa é aberta; animar o gráfico e a conferência de rendimento da caixinha.

### 8. Bancos e cartões
- **Objetivo:** ver onde o dinheiro está.
- **Primeiro:** patrimônio e os saldos por tipo.
- **Assistente:** Cartão. Logos dos bancos não se mexem.
- **Ajuda:** cartões de resumo e de grupo entrando; linha do patrimônio desenhada uma vez.
- **Atrapalha:** contagem em saldo (a pessoa compara com o banco); animação enquanto se arrasta para ordenar; assistente na conciliação.

### 9. Relatórios
- **Objetivo:** comparar meses e categorias.
- **Primeiro:** o resumo do mês e o primeiro gráfico.
- **Assistente:** Nota; balão só ao toque, com uma comparação que a tela já calcula.
- **Ajuda:** barras crescendo uma vez ao abrir a aba. O balão só compara meses fechados, nunca o mês aberto com o anterior inteiro.
- **Atrapalha:** contagem em número comparado; refazer o gráfico do zero ao trocar mês (as barras passam do valor antigo ao novo); tabelas animadas.

### 10. Abertura, login, cadastro e desbloqueio
- **Objetivo:** entrar rápido.
- **Primeiro:** o campo de usuário, senha ou código, já com foco como hoje.
- **Assistente:** não há pet solto. A turma aparece na abertura e, parada, na ilustração do login; nada reage à digitação de senha.
- **Ajuda:** o cartão do formulário entra uma vez.
- **Atrapalha:** qualquer coisa que atrase o foco; festa ao entrar. Erro de senha mostra a mensagem, sem tremer.

### 11. Demais telas

| Tela | Primeiro | Assistente | Ajuda | Atrapalha |
|---|---|---|---|---|
| Parcelas | quanto falta pagar | Cartão | barra de parcelas pagas | animar a lista de compras |
| Assinaturas | total por mês e o que subiu | Caixinha; atenção se algo subiu | cartões entrando | piscar o que subiu |
| Investimentos | patrimônio investido | Broto; ao toque, diz o que está na tela (quantos há, o disponível, a data do último valor). Nunca indica nem compara produto | cartões entrando | festa por aplicar; personagem no formulário |
| Fiado | falta receber | Porquinho no cartão | aviso "Recebido." ao receber | festa cheia |
| Viagens | quanto resta do orçamento | Porquinho | barra enchendo | animar gastos da viagem |
| Projeção | saldo dos próximos meses | Nota; atenção se ficar negativo | linha desenhada uma vez | contagem nos meses |
| Revisar | o próximo cartão | Nota | cartão sai para o lado; cheia ao zerar | festa a cada cartão |
| Estatísticas | o gráfico escolhido | Nota, calada | transição do gráfico | redesenho em sequência a cada filtro |
| Configurações (e Menu) | a lista | Cartão, só no Menu ou na página inicial | entrada da lista | personagem em segurança, dados ou exclusão |

## 3. Aceite de cada PR de tela

1. No celular, tudo no lugar em até 400 ms; no computador, na hora. Tocável desde o primeiro quadro.
2. Voltar de um detalhe não repete a entrada.
3. O assistente some nas situações da tabela e, com a tela rolada até o fim, não cobre nada, em 360 px e em 1366x768, claro e escuro.
4. Com reduzir movimento, nada se mexe e nada some.
5. Nenhuma função, item de menu ou ação deixa de existir, e os testes de navegador passam sem esperas novas.
