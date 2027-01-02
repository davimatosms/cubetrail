# História e decisões do CubeTrail

O que foi feito, com quais tecnologias e por quê. Para quem está vendo o projeto de fora e para quem vai continuar.

- Como o sistema funciona hoje: [ARCHITECTURE.md](../ARCHITECTURE.md).
- Como o trabalho é organizado: [REGRAS.md](../REGRAS.md).
- Como atualizar este documento: [seção 7](#7-como-manter-este-documento).

## 1. O projeto em números

Contagem de 01/01/2027, no commit `130a3bb`.

| Medida | Valor |
|---|---|
| Período | 22/12/2026 a 01/01/2027 |
| Commits | 272 |
| Código Go, sem testes | 26.330 linhas |
| Testes em Go | 14.219 linhas, 397 funções de teste |
| Interface em TypeScript, sem testes | 14.485 linhas |
| Testes da interface | 241 |
| Versão publicada | 0.1.16 |

O código foi escrito com agentes de IA. O dono do projeto definiu o produto, aprovou os planos e o design e autorizou cada publicação.

Linhas e commits mostram tamanho, não qualidade. O que sustenta a qualidade são os testes, a revisão antes de Done e as medições citadas nas decisões.

## 2. Linha do tempo

| Data | Fase | O que foi entregue |
|---|---|---|
| 22 e 23/12 | Servidor (OS-01 a OS-40) | Agentes, conversas, ferramentas, aprovação humana, provedores de IA, apps por MCP, tarefas agendadas e binário único |
| 23/12 | Interface e site (US) | Conversa, aprovações, configurações, agentes, plugins, atividade e a primeira landing page |
| 23 a 25/12 | V2 | Isolamento de comandos, regras de permissão, subtarefas, skills, memória, navegador, hooks e registro de ações. O plano saiu da [análise do Grok](ANALISE-GROK.md) |
| 25/12 | Aplicativo e instalador | Instalador `.dmg` com visual próprio e site na Vercel |
| 26/12 | V3 | Pinguim com estados, acampamento em 3D, telas vazias, ilha em volta da câmera e escala visual única. Plano em [PLANO-DESIGN.md](PLANO-DESIGN.md) |
| 26 e 27/12 | V4 | Economia de tokens, permissão total, retomada entre agentes e seletor de modelo |
| 27/12 em diante | V5 | Preparação do lançamento, documentação, economia de tokens e atualização pelo app. Versões 0.1.11 e 0.1.12 em 28/12, a última com exportar o contexto pelo app. Versão 0.1.13 em 30/12, com teclado no app do Mac, leitura de páginas e comandos em segundo plano. Versão 0.1.14 em 30/12, com os agentes em 3D e o ditado por voz. Versão 0.1.15 em 30/12, com a conversa só de mensagens Versão 0.1.16 em 01/01/2027, com vários projetos, novo começo, desfazer, atalho global, três agentes novos e a comunidade |

Dois itens da V2 continuam abertos: aplicativo assinado (V2-31) e Windows e Linux (V2-36). O detalhe de cada item está no [quadro](https://github.com/users/davimatosms/projects/3).

## 3. Tecnologias

| Tecnologia | Onde | Por que |
|---|---|---|
| Go | Servidor | Gera um único executável, usa pouca memória e cancela bem tarefas simultâneas. Cada agente roda na própria goroutine |
| SQLite (`modernc.org/sqlite`) | Banco | É um arquivo no computador da pessoa, sem serviço para instalar. Esta versão não usa CGO, o que facilita compilar para outros sistemas |
| WebSocket (`coder/websocket`) | Conversa ao vivo | O servidor envia texto, ações e pedidos de aprovação assim que acontecem |
| MCP (`modelcontextprotocol/go-sdk`) | Apps conectados | É um protocolo aberto: um conector serve para muitos apps |
| Cofre do sistema (`go-keyring`) | Credenciais | Chaves e tokens ficam fora do banco e dos logs |
| React, TypeScript e Vite | Interface | A tela vira arquivos estáticos, que vão dentro do executável |
| TanStack Query | Dados na interface | Guarda e atualiza o que vem do servidor sem um estado global próprio |
| Tailwind CSS | Estilo | Cores, cantos e textos saem de uma escala única |
| three.js | Pinguim em 3D | Só é carregado quando uma tela com 3D abre |
| Swift | Aplicativo do Mac | Dá acesso à janela nativa e à área da câmera, sem levar um navegador junto |
| Vite sem framework | Landing page | A página é estática e quase não precisa de JavaScript |

## 4. Decisões

Cada decisão diz o contexto, a escolha, o motivo e o custo. O número não muda. Uma decisão trocada continua aqui, com a indicação de qual a substituiu.

### D-01 · Tudo roda no computador da pessoa

- **Contexto:** agentes leem código, arquivos e contas. Isso é sensível.
- **Escolha:** servidor local, sem conta no CubeTrail e sem servidor nosso no meio.
- **Motivo:** o projeto fica com a pessoa, e o produto pode ser gratuito.
- **Custo:** as tarefas agendadas só rodam com o computador ligado e o app aberto. O que o agente lê ainda vai para o provedor de IA escolhido, exceto com modelo local.

### D-02 · SQLite, e não banco vetorial

- **Contexto:** era preciso guardar conversas, memória, permissões e buscas.
- **Escolha:** um banco SQLite. A memória dos agentes fica em arquivos Markdown.
- **Motivo:** os dados são relacionais e pequenos, a busca por texto resolve, e a pessoa consegue ler e corrigir a memória.
- **Custo:** não há busca por significado.

### D-03 · Conversa em primeiro lugar

- **Contexto:** a maioria dos ambientes de desenvolvimento começa pelo editor.
- **Escolha:** o app abre nos agentes, sem tela inicial. O trabalho aparece ao lado da conversa.
- **Motivo:** a pessoa pede e decide. Os arquivos entram quando há algo a conferir.
- **Custo:** não há editor de código completo dentro do app.

### D-04 · Usar o plano de IA que a pessoa já tem

- **Contexto:** exigir chave de API significa mais uma conta para pagar.
- **Escolha:** Claude e ChatGPT pelo plano da pessoa vêm primeiro. Ollama é secundário e chave de API é opcional.
- **Motivo:** começar não custa nada além do plano que já existe.
- **Custo:** dependemos do programa oficial do Claude Code e do login do ChatGPT, que podem mudar.

### D-05 · O Claude Code só responde; quem age é o CubeTrail

- **Contexto:** o Claude Code tem ferramentas e permissões próprias.
- **Escolha:** desligamos as ferramentas dele e oferecemos as nossas por um servidor MCP local.
- **Motivo:** aprovações, limites e histórico ficam iguais em qualquer provedor.
- **Custo:** recursos novos do Claude Code não chegam sozinhos.

### D-06 · Toda ação passa por uma única porta

- **Contexto:** arquivos, comandos, apps, subtarefas e rotinas podem causar estrago.
- **Escolha:** todas passam por `Runner.executeTool`, na mesma ordem de regras. Negar sempre vence.
- **Motivo:** uma proteção em um só lugar não é esquecida em uma ferramenta nova.
- **Custo:** toda ferramenta precisa declarar o próprio risco.

### D-07 · A segurança não depende do modelo

- **Contexto:** um texto malicioso em uma página ou arquivo pode enganar qualquer modelo.
- **Escolha:** no Mac, os comandos rodam isolados pelo sistema, e o que é arriscado pede aprovação. Os testes usam um modelo que obedece a todo ataque.
- **Motivo:** a proteção precisa valer mesmo quando o modelo erra.
- **Custo:** mais perguntas à pessoa. A Apple marca o `sandbox-exec` como obsoleto, então ele pode precisar de troca. A permissão total (D-13) abre mão desta proteção.

### D-08 · Formatos abertos

- **Contexto:** a pessoa pode já ter instruções escritas para outras ferramentas.
- **Escolha:** ler `AGENTS.md`, `CLAUDE.md` e `SKILL.md`.
- **Motivo:** ela aproveita o que tem e não fica presa ao CubeTrail.
- **Custo:** seguimos formatos que não controlamos.

### D-09 · Foco no Mac

- **Contexto:** manter três sistemas divide o esforço.
- **Escolha:** Mac primeiro. Windows e Linux ficaram parados em 25/12/2026.
- **Motivo:** terminar bem um aplicativo antes de abrir outros.
- **Custo:** quem usa outros sistemas precisa compilar e não tem isolamento de comandos.

### D-10 · Lançar sem a assinatura da Apple

- **Contexto:** a assinatura exige uma inscrição paga no programa de desenvolvedores.
- **Escolha:** distribuir sem ela e ensinar, no site, a liberar o app.
- **Motivo:** o projeto é gratuito e não tem receita.
- **Custo:** o Mac mostra um aviso na primeira abertura de cada versão, e parte das pessoas pode desistir ali.

### D-11 · Acesso pelo celular desligado

- **Contexto:** o pareamento por QR code chegou a ser construído, com um servidor de passagem e criptografia de ponta a ponta.
- **Escolha:** desligar em 25/12/2026. O código continua no repositório.
- **Motivo:** quem controlasse o servidor poderia trocar a página entregue ao celular. O risco não valia para um produto local.
- **Custo:** os agentes só são usados no computador. O que falta para religar está em [`infra/relay/README.md`](../infra/relay/README.md).

### D-12 · Gastar menos tokens com medição, não com palpite

- **Contexto:** cada mensagem reenviava a conversa inteira fora do cache.
- **Escolha:** separar a conversa em blocos que o cache reaproveita, carregar ferramentas sob demanda e usar um modelo leve em perguntas simples.
- **Motivo:** medimos com o Claude Haiku. Na segunda mensagem de uma conversa longa, os tokens fora do cache caíram de 5.260 para 439. Com 40 ferramentas conectadas, a entrada de três respostas caiu de 42.673 para 21.093.
- **Custo:** com poucas ferramentas, carregar sob demanda gastava mais. Por isso só liga acima de 20.000 caracteres de descrições. São poucas medições, em um só modelo.

### D-13 · Permissão total sem exceções

- **Contexto:** a primeira versão (V4-06) ainda perguntava em ações de risco, e o agente parava no meio do trabalho.
- **Escolha:** em 27/12/2026, a permissão total passou a liberar tudo, inclusive os limites de passos e de tokens (V4-09). Substitui a lista de exceções da V4-06.
- **Motivo:** quem liga a chave quer autonomia de verdade.
- **Custo:** um texto malicioso pode levar o agente a apagar arquivos ou enviar senhas. Por isso ela vem desligada, é ligada agente por agente e mostra o risco antes. O botão Stop, as regras de proibição, os hooks e o modo plano continuam valendo.

### D-14 · Um pinguim com estados

- **Contexto:** era difícil saber se um agente trabalhava, esperava ou tinha parado.
- **Escolha:** cada agente é o mesmo pinguim, com cor e acessório próprios, e a animação segue o estado real.
- **Motivo:** o estado é visto de relance, e o produto ganha identidade.
- **Custo:** 3D gasta processamento. Ele roda a até 30 quadros por segundo, para fora da tela e pode ser desligado.

### D-15 · O aviso de versão nova vem do site

- **Contexto:** o app procurava a versão nova nas releases do GitHub, mas nenhuma foi criada. O aviso nunca aparecia.
- **Escolha:** o app lê um `version.json` publicado no site junto com o instalador.
- **Motivo:** o instalador já sai pelo site. Um passo a mais, em outro lugar, seria esquecido de novo.
- **Custo:** quem tem a 0.1.10 ou uma anterior continua sem aviso e precisa atualizar à mão uma vez.

### D-16 · Resumo curto, sem reler arquivos

- **Contexto:** no uso real, os resumos automáticos eram 10% das chamadas, 41% dos tokens fora do cache e 46% dos tokens escritos.
- **Escolha:** em 27/12/2026, o resumo passou a ler só o começo e o fim dos resultados de ferramentas e a ter no máximo 400 palavras (V5-09).
- **Motivo:** com o Claude Haiku, a entrada de dois resumos caiu 81% e a saída, 37%, na medição refeita em 28/12/2026, sem o agente lembrar menos. Aumentar o histórico parecia melhor, mas a simulação mostrou que gastaria mais.
- **Custo:** um detalhe que só estava no meio de um resultado longo sai do resumo, e o agente precisa ler de novo. As respostas de colegas, da pessoa e de subtarefas não podem ser relidas, então deixaram de ser cortadas em 28/12/2026 (#134). O [estudo](ESTUDO-TOKENS.md) traz os números e os limites.

### D-17 · Atualizar pelo app, com assinatura própria

- **Contexto:** a cada versão, a pessoa precisava baixar e instalar de novo. O Arara, do mesmo autor, já se atualiza sozinho.
- **Escolha:** em 28/12/2026, o app do Mac passou a baixar, conferir e trocar a si mesmo depois de um clique (V5-13). Cada versão é assinada com Ed25519.
- **Motivo:** só o SHA-256 não protege, porque quem invadir o site troca o arquivo e o código juntos. A assinatura não depende do site nem da Apple. Escrevemos a troca em vez de usar o Sparkle para não somar uma dependência ao app.
- **Custo:** a chave precisa de backup. Se ela se perder, todos instalam à mão uma vez. Quem tem a 0.1.10 ou uma anterior ainda faz isso uma última vez.

### D-18 · Exportar o contexto com revisão da pessoa

- **Contexto:** o [formato do HANDOFF.md](CONTEXTO-ENTRE-ADES.md) já existia, mas a pessoa precisava pedir o arquivo a um agente com um texto pronto.
- **Escolha:** em 28/12/2026, o menu da conversa ganhou "Export context" (V5-11). O modelo escreve o texto em uma chamada, sem ferramentas. O app monta o formato, esconde as chaves que reconhece e mostra tudo para a pessoa editar. Só então ela baixa ou salva na raiz do projeto. Fechar sem salvar nem baixar pede confirmação. O resumo automático da conversa não entra, porque também conta o que as ferramentas leram.
- **Motivo:** o arquivo vai para outro app e pode ir para o Git. Nenhum filtro reconhece toda chave, então a última leitura é da pessoa.
- **Custo:** cada exportação gasta uma chamada de IA. O começo de uma conversa muito longa pode ficar de fora, e o modelo recebe o pedido de avisar isso no texto. Trazer o contexto de outro app continua manual.

### D-19 · O comando em segundo plano chama o agente

- **Contexto:** o agente deixava um teste longo rodando e precisava consultar várias vezes para saber se tinha acabado.
- **Escolha:** em 29/12/2026, o fim do comando passou a chamar o agente de novo, com o resultado (V5-19). Ele entra como resultado de ferramenta, depois da resposta em andamento.
- **Motivo:** a conversa fica livre enquanto o comando roda, e o agente não gasta uma chamada por minuto de espera. Em comandos de cerca de 1 minuto, o custo empata ([medição](ESTUDO-TOKENS.md)). Como resultado de ferramenta, a saída do comando não se passa por um pedido da pessoa.
- **Custo:** cada fim de comando gera ao menos uma chamada, mesmo quando a pessoa não está olhando. Por isso valem o limite de tokens do pedido, o máximo de 10 retornos do mesmo comando e a pausa depois de um Stop.

### D-20 · O que a pessoa digita em uma página

- **Contexto:** o agente já recebia só "preenchido" ou "vazio" nos campos e editores comuns. Áreas de texto feitas de outro jeito ainda passavam como texto da página.
- **Escolha:** em 29/12/2026, a proteção passou a valer também para elas (V5-22). O título da página continua sendo lido.
- **Motivo:** o título diz ao agente em que página ele está, e a maioria não repete o que foi digitado.
- **Custo:** uma página pode copiar o texto para o título ou para outra parte dela, e isso o app não reconhece. O `CHANGELOG.md` avisa.

### D-21 · O avatar do app em 3D

- **Contexto:** o site mostrava os pinguins em 3D, de perto e em círculo. No app, o avatar era um desenho plano em um quadrado, e os dois não pareciam o mesmo produto.
- **Escolha:** em 30/12/2026, todo avatar do app passou a ser o pinguim 3D em close, em círculo (V5-25). As telas do FigCraft foram refeitas a partir do app.
- **Motivo:** as imagens do site são paradas e só existem para personagens fixos. Com o 3D, o rosto mostra o estado, os olhos se mexem e qualquer cor ou acessório funciona.
- **Custo:** o 3D agora é baixado do próprio app sempre que ele abre, e não só em algumas telas. Medido em um Mac, com desenho dobrado para tela Retina, cinco avatares em listas gastam em média 1,4 ms por quadro, a 15 quadros por segundo. Em 22 px, o rosto fica bem pequeno.

### D-22 · Ditado por voz com um programa à parte

- **Contexto:** falar é mais rápido que digitar um pedido longo. Uma prova no Mac mostrou que, com o microfone liberado para o CubeTrail, um comando de agente também conseguia ouvir.
- **Escolha:** em 30/12/2026, o microfone ficou com um ajudante separado, o "CubeTrail Dictation" (V5-21). O texto entra no campo da mensagem, e só a pessoa envia.
- **Motivo:** com o ajudante ouvindo, o comando do agente recebeu só silêncio. O reconhecimento é o do próprio Mac: sem custo, sem tokens e sem o áudio sair do computador.
- **Custo:** só funciona a partir do macOS 26. O reconhecimento antigo, que existe desde antes, perdeu partes das frases gravadas para o teste, e o novo não. Nos Macs mais antigos, o microfone não aparece.

### D-23 · A conversa mostra só as mensagens

- **Problema:** cada comando do agente virava uma linha, e em um trabalho longo elas escondiam o que ele disse.
- **Escolha:** em 30/12/2026, os comandos saíram da conversa (V5-26). Enquanto o agente trabalha, o topo diz o que ele faz. No fim da resposta, uma linha conta os passos, avisa se algum falhou e abre a lista completa.
- **Por quê:** apagar tudo tiraria da pessoa a única forma de conferir, na conversa, o que um agente com permissão total fez no computador dela.
- **Limite:** durante o trabalho, os passos já feitos só aparecem quando a resposta termina ou quando o agente pede uma aprovação.

### D-24 · O vídeo fica em um cartão, e o Mestre abre o vídeo

- **Problema:** a primeira ideia era o pinguim Mestre abaixar um telão conforme a pessoa rolava a página. Eram 132 imagens em 3D, com 6 MB, e elas ficaram granuladas.
- **Escolha:** em 30/12/2026, a seção virou um cartão com um botão de tocar (V5-27). A cena do telão virou a abertura do próprio vídeo, que passou a ter 56 segundos.
- **Por quê:** o cartão é simples de entender, e o vídeo, com 9,6 MB, só é baixado depois do clique. O clique também permite tocar com som, o que os navegadores proíbem em vídeo que começa sozinho.
- **Limite:** o vídeo foi ao ar um pouco antes da versão 0.1.15, a primeira com a conversa que ele mostra.

### D-25 · Cada conversa pertence a um projeto

- **Problema:** o app tinha uma pasta só. Trocar de pasta fazia as conversas antigas trabalharem na nova, com as mesmas permissões e a mesma memória.
- **Escolha:** em 31/12/2026, o app passou a ter vários projetos (V5-29). Os agentes são os mesmos em todos. Conversas, agendamentos, memória compartilhada e "Always allow" são de cada projeto. A conversa fica no projeto em que começou, mesmo que a pessoa esteja vendo outro.
- **Por quê:** uma permissão dada em um projeto de teste não deve valer no projeto do trabalho. Já o que a pessoa proibiu continua proibido em todos, para a mudança não enfraquecer nenhuma proteção que já existia.
- **Dados antigos:** tudo vai para o projeto que estava em uso. A conversa com cópia isolada de outra pasta vai para o projeto dessa pasta. Um teste parte do banco da versão 0.1.15.
- **Limite:** Activity, Library, Scheduled e a busca mostram todos os projetos juntos. Se a pasta mudar de lugar, a pessoa precisa confiar de novo nos hooks do projeto.

### D-26 · O primeiro uso monta a equipe inteira

- **Problema:** o primeiro uso criava um agente só, escolhido e configurado em uma tela longa. Quem chegava não via a ideia principal do app, que é uma equipe.
- **Escolha:** em 31/12/2026, o primeiro uso passou a ter três passos (V5-28): pasta, IA e equipe. Architect, Coder, Reviewer e DevOps já vêm marcados. O servidor cria todos de uma vez, e repetir o pedido não cria ninguém em dobro.
- **Por quê:** a pessoa chega à primeira conversa sem preencher formulário, e tudo pode ser mudado depois. Os três pedidos sugeridos pedem só leitura, para o primeiro contato não mexer no projeto.
- **Visual:** uma cena 3D única ocupa a tela, e a câmera anda entre os passos. O primeiro mockup foi recusado por não parecer premium, e o aprovado foi um protótipo clicável. O azul do acampamento em tela cheia fica só no primeiro uso e na primeira conversa. O resto do app continua preto.
- **Limite:** pedir só leitura é uma instrução ao agente. A proteção de verdade continua sendo a aprovação antes de mudar arquivos ou rodar comandos.

### D-27 · Desfazer uma resposta, sem depender do Git

- **Problema:** voltar a conversa a uma mensagem não devolvia os arquivos.
- **Escolha:** em 31/12/2026, cada mudança feita pelas ferramentas de edição passou a guardar como o arquivo era (V5-30). Um botão no fim da resposta devolve os arquivos, depois de mostrar o que acontece com cada um.
- **Por quê:** o projeto pode não ter Git, e mexer no histórico ou no stash da pessoa seria um risco. A cópia fica no banco do app e sai de lá ao desfazer ou ao apagar a conversa.
- **Proteção:** o app compara o arquivo com o que a resposta deixou. Se algo mudou depois, ou no meio da resposta, ele fica como está. Arquivos que podem ter segredos, ou com mais de 1 MB, não são copiados e também ficam como estão.
- **O agente fica sabendo:** a conversa registra o que foi desfeito, e os agentes leem isso. Sem esse aviso, ele continuaria o trabalho como se a mudança existisse.
- **Limite:** o que um comando mudou não volta. Se um formatador rodou depois da edição, o arquivo conta como mudado e também fica. Não há refazer. O trabalho de um agente chamado por outro é desfeito na conversa dele.

### D-28 · Atalho global em uma janela própria

- **Problema:** para pedir algo a um agente era preciso trocar de janela.
- **Escolha:** em 31/12/2026, `⌥ ⇧ Espaço` passou a abrir um campo por cima de qualquer app no Mac (V5-31). O pedido vai para uma conversa nova no projeto selecionado.
- **Por quê:** a janela recebe o teclado sem trazer o CubeTrail para a frente, então fechar devolve a pessoa ao que ela fazia. O registro da combinação é do próprio macOS e não pede acesso ao teclado.
- **Dois modificadores no mínimo:** com um só, seria possível tomar `⌘C` de todos os apps.
- **Limite:** só funciona com o CubeTrail aberto e não envia arquivos.

### D-29 · Receber contexto como um anexo que a pessoa leu

- **Problema:** o app exportava o `HANDOFF.md`, mas quem vinha de outro app precisava saber o que pedir ao agente.
- **Escolha:** em 31/12/2026, uma conversa nova ganhou "Import context" (V5-32). A pessoa lê e edita o texto, e ele segue como anexo de um pedido pronto.
- **Por quê:** o arquivo pode ter sido escrito por outra pessoa. Como anexo, ele chega ao modelo marcado como arquivo, e o pedido diz que é informação e não ordem. Quem decide enviar é a pessoa, depois de ler.
- **Limite de 40.000 caracteres:** é o que um agente lê de um anexo. Cortar em silêncio faria a pessoa achar que tudo foi lido.
- **Custo:** o pedido não impede um modelo de obedecer ao arquivo. Quem impede são as permissões, então a janela avisa quando o agente tem permissão total.

### D-30 · Três agentes fora do desenvolvimento, e não cinco

- **Problema:** quatro dos cinco modelos eram de desenvolvimento. Quem queria pesquisar, divulgar ou ler dados começava do zero.
- **Escolha:** em 01/01/2027 entraram Researcher, Marketing e Data analyst (V5-34). Product manager e Writer ficaram de fora.
- **Por quê:** o Architect já planeja e divide o trabalho. Textos de divulgação são do Marketing, e os do dia a dia, do Personal agent. Dois agentes com a mesma função deixam a pessoa sem saber qual chamar.
- **O que veio de fora:** os modelos do [OpenBot](https://open.bot/templates) inspiraram o grau de confiança do Researcher e o número principal com a origem no Data analyst. O texto é nosso.
- **Prova com o Claude Sonnet, uma rodada de cada:** o Researcher citou as páginas e disse o que faltava no artigo. O Marketing só usou o que estava no projeto de exemplo. O Data analyst acertou os totais e achou a linha repetida e a quantidade vazia que foram postas no arquivo.
- **Custo:** o Data analyst lê CSV e texto, mas não abre arquivo do Excel. Ele usa o mesmo azul do Coder, porque as sete cores acabaram.

### D-31 · Comunidade de agentes pelo GitHub, sem servidor

- **Problema:** um agente só passava para outra pessoa por arquivo.
- **Escolha:** em 01/01/2027 a lista da comunidade virou um arquivo do repositório, `community/agents.json` (V5-36). O app lê a lista. Quem publica abre uma issue já preenchida, e o dono aprova com `go run ./cmd/publish-agent <issue>`.
- **Por quê:** não há servidor, conta nova nem custo mensal. O autor vem da conta do GitHub que abriu a issue, e não do texto, para ninguém se passar por outra pessoa.
- **Trava:** um agente com as instruções de um modelo do CubeTrail não é publicado, mesmo com outro nome ou pinguim. A comparação ignora espaços e maiúsculas. Uma mudança pequena passa por ela, e quem barra é a revisão.
- **Segurança:** quem adiciona lê as instruções e as skills antes, e o agente começa pedindo permissão. Nenhum agente publicado pode movimentar dinheiro sozinho. Essa regra está em `community/README.md` e depende da revisão.
- **Responsabilidade:** o dono decidiu que usar um agente da comunidade é escolha e responsabilidade de quem adiciona. O aviso aparece antes de adicionar e em `community/README.md`.
- **Custo:** publicar exige conta no GitHub e o tempo do dono. Não há notas, perfis nem contagem de downloads.

### D-32 · Contar downloads pelo GitHub, sem medir o uso do app

- **Problema:** em 01/01/2027 o site foi compartilhado em um grupo, e não havia como saber se alguém baixou.
- **Escolha:** os botões do site e os READMEs passam a baixar da última versão no GitHub, que conta os downloads (V5-37). O app continua se atualizando pelo site, para as atualizações não entrarem na conta.
- **Por quê:** não custa nada, não muda o app, e contar downloads não coleta nada no site.
- **Visitas:** o dono autorizou ligar o Web Analytics da Vercel junto com a 0.1.16. O plano gratuito pausa a coleta acima de 50 mil eventos por mês, sem cobrança.
- **O que ficou de fora:** o app não avisa que foi instalado nem aberto. O README promete que não há servidor nosso.
- **Custo:** cada versão precisa ser criada também no GitHub, antes do site. A contagem começa do zero.

### D-33 · Conectar o GitHub com um código, sem criar token

- **Problema:** conectar GitHub, Google ou Slack pedia um token ou um registro técnico. O dono apontou que quem é leigo não consegue.
- **Escolha:** o CubeTrail é registrado uma vez no GitHub, como GitHub App. O app mostra um código, a pessoa o cola no site e autoriza (V5-38). A tela de apps mostra primeiro os que conectam com um clique.
- **Por quê:** o login direto pelo navegador exige a senha secreta do registro, que não dá para esconder em um programa instalado e de código aberto. O código dispensa essa senha.
- **GitHub App, e não OAuth App:** a pessoa escolhe os repositórios. O preço é um passo a mais, depois de conectar.
- **Google:** continua pedindo um acesso próprio, mas agora pela configuração pessoal do Google Cloud, em dois passos. Um registro único do CubeTrail exigiria verificação do Google e, sem ela, para em 100 pessoas.
- **Slack:** só aceita apps da loja dele ou criados dentro da empresa.

### D-34 · O pinguim veste uma peça em cada parte do corpo

- **Problema:** cada agente tinha um acessório só, entre 8. Chapéu com óculos não dava, e a cor do cachecol vinha presa à cor do corpo. O dono pediu pinguins mais personalizáveis.
- **Escolha:** cinco partes que se combinam (cabeça, rosto, pescoço, roupa e mão), cor por peça, 12 looks prontos e 5 cores novas de corpo (V5-39).
- **Compatibilidade:** as peças ficam em um campo novo e opcional, `look`. Quem não mexe continua com o acessório. Na conferência, 126 avatares antigos foram desenhados nas duas versões, e a maior diferença foi de 1 em 255.
- **Custo:** uma roupa tem mais detalhe. O primeiro desenho de um avatar foi de 33 ms para 49 ms, em média, e até 109 ms no look mais pesado, em um Mac. Depois disso a imagem fica guardada. Um arquivo de agente com `look` não abre na 0.1.16 ou antes.
- **Fora:** peças feitas pela própria pessoa e animações novas.

## 5. O que deu errado e o que mudou

| Problema | O que aprendemos |
|---|---|
| O modo automático insistia no Ollama, mesmo sem modelo instalado (corrigido na 0.1.2) | Testar também com a máquina de quem está começando, não só com a nossa |
| O menu não mostrava os modelos do Claude (corrigido na 0.1.3) | Abrir o app instalado antes de publicar. Teste passando não substitui isso |
| Os mockups ficaram diferentes do app | As telas do design passaram a ser geradas a partir do app real |
| A permissão total ainda parava o agente | Confirmar o que a pessoa espera de um nome antes de definir as exceções |
| Nove páginas do FigCraft ficaram diferentes do app | As telas do app são desenhadas por um programa que abre a interface real, inclusive o seletor de modelo e a permissão total |
| O aviso de versão nova entrou no app sem mockup | Desenhado e aprovado depois (V5-12). Toda mudança visual passa primeiro pelo FigCraft |
| O design ficou dividido em dois arquivos do FigCraft | Um só arquivo de trabalho. A cópia pública é gerada por um programa, nunca editada |
| A análise de código parecia economizar 39% com perguntas de busca, mas só 1% a 11% quando entraram tarefas de mudança e correção | Medir com tarefas parecidas com o uso real, não só com as que favorecem a ideia ([plano](PLANO-ANALISE-DE-CODIGO.md), V5-20) |
| As duas próximas ideias para gastar menos tokens pareciam boas no papel, mas renderiam de 0% a 2% na simulação | Simular com os tamanhos do uso real antes de escrever código ([estudo](ESTUDO-TOKENS.md), V5-14 e V5-15) |
| Os testes do aviso de comando passavam, mas o Claude Haiku real ignorava a regra e continuava esperando | Um teste com modelo falso não mostra se o modelo real usa a novidade. Medir com ele antes de fechar (V5-19) |
| No app do Mac, o Tab pulava botões e links, e o primeiro uso não passava da primeira tela só com o teclado. No Chrome tudo funcionava | Conferir o teclado no WebKit, que é o motor do app, e não só no navegador (V5-17). Um botão que espera usa `aria-disabled`: `disabled` tira o foco do teclado |
| Com o Git 2.56, um agente com pasta própria não conseguia usar o Git no modo protegido. Aqui, com o Git 2.50 da Apple, tudo passava | As verificações agora rodam também no GitHub, em um Mac com outras versões (V5-16) |
| O filtro do "Export context" saiu na 0.1.12 sem reconhecer senha em frase ou tabela | Testar com o jeito que as pessoas escrevem, e não só com `nome: valor`. Corrigido depois (V5-11) |
| O aviso de versão nova nunca apareceu | Conferir o caminho inteiro, até o serviço de fora, e não só o teste com um servidor falso |
| Um único link dentro de uma imagem SVG impedia o agente de ler a página inteira (V5-23) | O mesmo nome de propriedade pode guardar tipos diferentes em HTML e em SVG. Testar os dois |
| O agente não lia partes de páginas longas que o navegador só desenha ao rolar. Apareceu ao sondar outro defeito, o do editor "vazio" fora da tela (V5-24) | Sondar o que o navegador devolve em cada caso antes de corrigir. A causa pode ser maior que o sintoma |
| O cartão de uma tarefa passada a outro agente ficava em "Sent" quando o colega respondia citando quem pediu. Os testes só cobriam a resposta comum | Repetir a conversa com dois agentes reais, e não só com mensagens montadas (V5-26) |
| Um agente com permissão total desistia ao fazer uma pergunta | Para um modelo, uma recusa em forma de erro parece o fim. Uma instrução clara o faz seguir |
| A ilha não mostrava um agente criado com o app aberto: ela é uma página separada e só lia a lista de agentes ao abrir | Toda mudança que outra janela precisa ver tem de sair do servidor como evento. Atualizar só a tela que fez a mudança não basta |

## 6. Limites conhecidos

- O aplicativo não é assinado pela Apple.
- Só o Mac tem instalador e isolamento de comandos.
- Com permissão total, 2 de 18 rodadas de teste deixaram uma etapa sem fazer. Na V5-01, uma tarefa de 9 etapas saiu completa nas 10 repetições, então a causa não foi encontrada.
- Com permissão total, navegador, `git push` e agendamento foram provados no programa real, com o Claude Haiku. O push foi para um remoto local, e o agendamento rodou pelo botão. Faltam o push para o GitHub, o disparo pelo relógio e outros modelos.
- No navegador dos agentes, o app não reconhece o que a página copia de um campo para o título ou para outra parte dela.
- O VoiceOver foi conferido só pelo dono, em um Mac, na 0.1.16: conversa, aprovação, configurações, primeiro uso e cartão de atualizar. Ele não relatou problema. Na aprovação, no primeiro uso e no cartão, o teste foi em uma cópia com dados vazios, no Safari, com a atualização simulada.

## 7. Como manter este documento

Antes de mover um item para Done:

1. A entrega muda o que a pessoa vê ou como o sistema funciona? Atualize a linha do tempo.
2. Houve uma escolha entre caminhos? Crie a próxima decisão `D-NN`, com contexto, escolha, motivo e custo.
3. A escolha substitui outra? Mantenha a antiga e diga qual a substituiu.
4. Entrou ou saiu uma tecnologia? Atualize a seção 3.
5. Atualize os números só ao publicar uma versão, com a data e o commit.

Escreva só o que tem origem no código, em uma issue ou em uma medição. Nunca coloque dado pessoal, chave ou caminho do computador.
