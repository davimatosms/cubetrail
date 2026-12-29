# Análise do Grok e plano de evolução do CubeTrail

Pesquisa feita em 23/12/2026. O resumo descreve o CubeTrail daquele dia. A situação atual está na tabela da [seção 6](#6-comparação-com-o-cubetrail). Este documento responde a três perguntas: o que o Grok faz, como ele é construído e o que o CubeTrail precisa para chegar perto. O backlog está na [seção 8](#8-backlog).

## 1. Resumo

- **"Grok" aqui são dois produtos.** O **Grok Bot** é o time de agentes em formato de chat, nossa referência de experiência. O **Grok Build** é o agente de programação, nossa referência de motor.
- **O CubeTrail tem uma boa base, mas ainda é simples.** Já temos chat com vários agentes, aprovação com diff, cópias isoladas do projeto, apps por MCP, agendamento e planos do próprio usuário. Faltam as camadas que fazem o agente parecer um colega: aprender procedimentos, trabalhar em paralelo, navegar na web, receber arquivos e agir quando algo acontece.
- **A maior diferença é de lugar, não de tela.** O Grok Bot roda, por padrão, em um computador na nuvem, que trabalha mesmo com o aparelho da pessoa desligado. O CubeTrail roda no computador da pessoa. Isso nos dá privacidade, custo zero de servidor e acesso direto ao projeto. Em troca, nada acontece com o computador desligado.
- **Recomendação:** não copiar o computador na nuvem. Copiar o motor (fila, isolamento, regras, subagentes, skills, gatilhos) e a experiência (iniciativa, cartões, resultados que ficam).

## 2. De onde vem cada informação

| Marca | Significado |
|---|---|
| **[D]** | Documentação oficial, `docs.grok.com` |
| **[C]** | Código oficial aberto, `github.com/xai-org/grok-build`, licença Apache-2.0, versão de 29/09/2026 |
| **[I]** | Conclusão nossa a partir de [D] e [C], sem confirmação oficial |

**Limites desta análise**
- O **Grok Bot tem código fechado**. A arquitetura dele vem do que a empresa publica. Não abrimos o aplicativo nem usamos uma conta.
- **Bots locais:** duas páginas citam bots que rodam "no seu próprio computador", sem explicar como funcionam. A documentação de segurança diz que o produto roda só na nuvem. Tratamos a nuvem como regra, mas um modo local pode estar chegando, e isso reduziria nossa diferença.
- O código aberto cobre o **Grok Build no terminal**. Ele é de setembro, e a documentação é mais nova, então detalhes podem ter mudado.
- O Grok Bot declara que usa o Grok Build para tarefas de código [D]. Não sabemos se os dois compartilham o mesmo motor por dentro.

**Uso do código:** serve para entender decisões. O CubeTrail é escrito em Go e terá implementação própria. Se algum trecho for adaptado, é preciso manter o aviso da licença Apache-2.0.

## 3. Grok Bot: o que ele faz

### 3.1 Agentes e conversa [D]

- **Bot:** um colega com nome, figura, conversa e memória próprios. O trabalho dele é definido conversando, sem formulário de instruções.
- **Bot principal:** é o ponto de contato. Procura trabalho para oferecer, avisa sobre problemas e coordena os outros.
- **Grupos:** de dois a seis bots em uma conversa, com `@menção` e resposta a uma mensagem específica.
- **Passagem de trabalho:** um bot manda mensagem para outro, que acorda, trabalha e responde. A troca aparece na conversa.
- **Mudança de rumo:** uma mensagem nova da pessoa tem prioridade e redireciona o trabalho em andamento.
- **Entrada:** texto, imagens, arquivos, links, ditado e conversa por voz. Até 20 anexos por mensagem.
- **Organização:** fixar, agrupar, ocultar, buscar em tudo com `Cmd+K`, estados "precisa de você" e "não lido".
- **Compartilhar:** publica um modelo do bot, sem a memória, as contas nem as conversas.

### 3.2 Memória [D]

- O bot decide sozinho o que guardar: preferências, regras, fatos e um registro com data do que foi feito.
- Cada bot tem a sua. Poucos fatos sobre a pessoa, como nome e fuso, valem para todos.
- Não existe tela de memória para bots pessoais: ver, corrigir e esquecer é por conversa.
- Reiniciar a conversa não apaga a memória. Apagar o bot, sim.

### 3.3 Skills e rotinas [D]

- **Skill:** o passo a passo de uma tarefa, salvo a partir de algo que deu certo. A biblioteca é comum a todos os bots.
- **Ensinar mostrando:** a pessoa faz a tarefa no navegador por até dez minutos, e o bot cria um rascunho de skill.
- **Rotina:** uma instrução com dono, disparada por horário **ou por evento**: Slack, GitHub, Teams, Linear, Sentry, PagerDuty, e-mail ou webhook.
- **Observar um app ou página:** quando não há evento pronto, o bot confere em intervalos. O padrão é 10 minutos.
- **Limites:** 50 rotinas por bot, 5 minutos entre execuções agendadas, 8 gatilhos por rotina e 20 registros guardados.
- **Testar agora:** roda de verdade, antes de confiar no horário.

### 3.4 Computador, apps e resultados [D]

- Um computador na nuvem por pessoa, com navegador, terminal e arquivos. Todos os bots o compartilham, e cada um tem sua tela, que dá para ver ao vivo.
- A pessoa **assume o controle** para login único, chave de acesso e verificações humanas.
- Aceita qualquer servidor MCP, remoto ou local, e mostra **cartões interativos** de apps na conversa.
- **Rascunhos editáveis** de e-mail e Slack, com Enviar e Descartar.
- **Páginas:** relatórios e painéis que o bot mantém atualizados no mesmo endereço, com botões que disparam rotinas.
- **Apps:** cria e hospeda sistemas web, usando os agentes do Grok Build.
- **Biblioteca:** tudo o que o bot produziu, por data.

### 3.5 Aprovação e segurança [D]

- **Revisão automática:** um segundo modelo confere cada ação arriscada e decide entre deixar passar, perguntar ou bloquear.
- **Regras em texto simples:** "perguntar antes" ou "permitir sempre". Em conflito, perguntar vence.
- **Na aprovação:** permitir uma vez, permitir sempre ou negar.
- **Instrução só vem da pessoa:** texto de páginas e arquivos não conta como pedido.
- **Senhas:** o cofre preenche logins sem o modelo ver a senha. Os acessos dos apps ficam no servidor, fora do computador do bot. Uma exceção: em conversas no app, o bot pode ver o número de um cartão salvo.
- A própria empresa avisa que bots separados **não são** uma barreira de segurança entre si.

## 4. Grok Bot: arquitetura

A empresa descreve quatro áreas de confiança [D]:

```
 Aparelho da pessoa          Servidores da empresa               Computador do bot
┌──────────────────┐      ┌──────────────────────────┐      ┌─────────────────────┐
│ App (Mac, Win,   │      │ Motor do agente          │      │ MicroVM Firecracker │
│ Linux, celular)  │◄────►│ Conversas, memória,      │◄────►│ Debian, 1 por pessoa│
│ Aprovações       │      │ rotinas, arquivos        │      │ Navegador, terminal │
│ Execução local   │      │ Acessos dos apps (MCP)   │      │ /workspace          │
│ opcional         │      │ Revisor automático       │      │ Hiberna sem uso     │
└──────────────────┘      └────────────┬─────────────┘      └─────────────────────┘
                                       │
                          ┌────────────▼─────────────┐
                          │ Serviços de fora: modelos│
                          │ de IA, apps e sites      │
                          └──────────────────────────┘
```

**Decisões que vale entender**

1. **O motor fica fora do computador onde o agente mexe.** Apagar tudo lá dentro não apaga conversas nem memória. O agente não alcança os acessos dos apps.
2. **Rotinas partem do servidor.** Por isso funcionam com o aparelho desligado.
3. **O computador dorme e acorda** na próxima ação, para reduzir custo [I].
4. **Os limites duros não dependem da IA.** Isolamento, rede e lista de apps valem mesmo que o modelo seja enganado. O revisor é uma camada extra.
5. **O modelo é escolhido pelo sistema**, tarefa a tarefa. A pessoa não escolhe nem vê qual foi.

## 5. Grok Build: o motor, visto no código

É um programa em Rust dividido em dezenas de módulos. Os que importam para nós:

| Parte | Como funciona | Fonte |
|---|---|---|
| **Sessão** | Uma pasta por conversa, com registro que só cresce, texto exato enviado ao modelo, lista de tarefas e pontos de retorno | [C] |
| **Estado da conversa** | Um único processo dono do histórico recebe comandos em fila, sem disputa entre tarefas | [C] |
| **Compactação** | Dispara a 85% da janela do modelo. Uma variante resume em duas passadas: o grosso primeiro, o final recente depois | [C] |
| **Mensagens durante o trabalho** | Entram em uma fila que dá para editar e reordenar, ou são injetadas no turno atual | [C] [D] |
| **Subagentes** | Contexto próprio, só devolvem um resumo. Um nível de profundidade, até 32 ao mesmo tempo por padrão | [C] |
| **Mensagens entre agentes** | Até 16 para o principal e 64 na sessão, até a pessoa falar de novo. Nunca valem como aprovação | [D] |
| **Comandos em segundo plano** | Servidores e testes longos seguem rodando. Um monitor avisa a cada linha relevante | [C] |
| **Permissão** | Ordem fixa: hooks, regras (negar vence), permissões lembradas, leitura liberada e, por fim, perguntar | [C] |
| **Comandos perigosos** | `rm` e `git push` voltam a perguntar mesmo com permissão lembrada | [D] |
| **Isolamento** | Do sistema operacional: Seatbelt no Mac e Landlock no Linux. Vem **desligado** por padrão no terminal | [C] [D] |
| **Cópias do projeto** | Git worktree com clonagem rápida do disco. Limpeza após 7 dias, só se nada se perder | [C] [D] |
| **Memória** | Markdown em dois níveis, geral e do projeto. Fatos novos entram como observações, e uma rotina os organiza por tema. Experimental e desligada por padrão | [C] |
| **Busca** | Índice SQLite FTS5 das conversas, que pode ser refeito a qualquer momento | [C] |
| **Skills** | Pasta com `SKILL.md`. Só nome e descrição ficam no contexto, e o resto é lido quando usado | [C] [D] |
| **Regras do projeto** | Lê `AGENTS.md` e `CLAUDE.md`, da raiz até a pasta atual | [D] |
| **Hooks** | Programas da pessoa em cada etapa, como antes de uma ferramenta. Exigem confiar na pasta | [C] [D] |
| **Plano** | O agente só edita Markdown até a pessoa aprovar o plano | [D] |
| **Workflows** | Um script inicia vários agentes e junta os resultados | [C] [D] |
| **Controle remoto** | O celular pareado por código conversa e aprova, mas não cria permissão permanente | [D] |

**Ferramentas do agente [C]:** ler, buscar, listar e editar arquivos, terminal, tarefas em segundo plano, monitor, agendador, pesquisa e leitura da web, lista de tarefas, subagentes, mensagens, pergunta à pessoa, plano, memória, skills, MCP, análise de código (LSP), imagem e vídeo.

## 6. Comparação com o CubeTrail

Situação atualizada em 28/12/2026, depois da V2. O lado do Grok é o da pesquisa de 23/12. ✅ temos, 🟡 parcial, ❌ não temos.

| Área | Recurso | Hoje | Situação no CubeTrail |
|---|---|---|---|
| Conversa | Vários agentes com nome, figura e conversa | ✅ | |
| | Chamar outro agente com `@` | ✅ | Até 6 passagens por mensagem |
| | Trabalho paralelo de agentes | ✅ | Conversas diferentes e até 4 subtarefas ao mesmo tempo. V2-11 |
| | Falar durante o trabalho | ✅ | Fila editável ou mudança de rumo. V2-01 |
| | Anexos e imagens | ✅ | V2-05 |
| | Busca e atalhos | ✅ | V2-06 |
| | Voltar a um ponto ou ramificar | ✅ | V2-13 |
| | Voz | ❌ | Ditado previsto na V5-21 |
| Memória | Memória por agente, editável na tela | ✅ | **Melhor que o Grok Bot**, que não tem essa tela |
| | Corrigir, esquecer e organizar pela conversa | ✅ | V2-17 |
| | Fatos comuns a todos os agentes | ✅ | V2-17 |
| | Regras do projeto (`AGENTS.md`) | ✅ | V2-04 |
| Trabalho | Arquivos, comandos e Git | ✅ | Com diff e aprovação |
| | Análise de código (LSP) | ❌ | Medida na V5-20, sem ganho que compense |
| | Comandos em segundo plano | ✅ | Rodam, podem ser acompanhados e chamam o agente quando terminam, V2-08 e V5-19 |
| | Lista de tarefas e plano | ✅ | V2-09 e V2-10 |
| | Subagentes | ✅ | V2-11 |
| | Cópia isolada do projeto | ✅ | Por conversa |
| Automação | Horário | ✅ | |
| | Criar pela conversa e testar agora | ✅ | V2-18 |
| | Eventos e observação | ✅ | Projeto e apps, por consulta em intervalos. Sem webhook. V2-19 |
| | Skills | ✅ | V2-15 e V2-16 |
| | Iniciativa | ✅ | V2-20 |
| Web e apps | Apps por MCP remoto | ✅ | 32 no catálogo, e outros por endereço |
| | Permissão de app por agente | ✅ | **Mais fino que o Grok Bot**, em que as conexões são da conta |
| | MCP local | ✅ | V2-22 |
| | Pesquisar e ler a web | ✅ | V2-21 |
| | Navegador | ✅ | V2-23 |
| Resultados | Cartão de aprovação | ✅ | |
| | Prévia de arquivos, biblioteca e páginas | ✅ | V2-24 e V2-25 |
| | Rascunhos editáveis | ✅ | V2-26 |
| Segurança | Aprovação humana | ✅ | Por tipo de ação |
| | Permitir sempre e regras | ✅ | V2-03 |
| | Isolamento de comandos | 🟡 | Só no Mac. V2-02 |
| | Revisor automático | ✅ | V2-27 |
| | Senhas no cofre do sistema | ✅ | |
| Motor | Escolha do modelo | ✅ | **Melhor que o Grok Bot**: plano próprio, local ou chave |
| | Compactação | ✅ | Pela janela de cada modelo. V2-07 |
| | Limites de passos, tokens e repetição | ✅ | |
| Alcance | Funciona sem internet | ✅ | Com Ollama. O Grok Bot depende dos servidores da empresa |
| | Janela fechada ou computador desligado | 🟡 | Funciona com a janela fechada, V2-32. Desligado, não |
| | Celular, Windows e Linux | ❌ | O celular está pronto, mas desligado por decisão do dono. Windows e Linux são a V2-36 |

## 7. Decisões de arquitetura propostas

1. **Continuar local, com um servidor Go e SQLite.** O próprio Grok Build guarda sessões no disco e usa SQLite para busca.
2. **Limites duros antes de autonomia.** Isolamento e regras entram antes de subagentes, eventos e navegador. Mais autonomia sem limite aumenta o estrago possível.
3. **Uma única porta para toda ação.** Ferramenta nova, app, subagente e rotina passam pela mesma ordem: regras, permissão lembrada, revisor e pessoa. Negar sempre vence.
4. **O isolamento usa o recurso do sistema.** No Mac, o Seatbelt. Testamos neste Mac: gravar fora da pasta, ler `~/.ssh` e usar a rede foram bloqueados, e gravar dentro da pasta funcionou. A Apple marca o comando `sandbox-exec` como obsoleto, então ele fica atrás de uma camada nossa, que dá para trocar.
5. **Formatos abertos.** `SKILL.md` e `AGENTS.md` já são lidos por outras ferramentas, então a pessoa aproveita o que tem.
6. **Cada modelo continua plugável.** O Claude Code recebe nossas ferramentas pela ponte que já existe. Todo recurso novo precisa funcionar com ele, com o ChatGPT, com chave e com o Ollama.
7. **Evento local primeiro.** Sem servidor público, consultamos os apps em intervalos. Webhook exigiria um endereço na internet e fica fora.

**O que não vamos copiar:** computador na nuvem, cartões e pagamentos, ligações telefônicas, hospedagem de apps, criação de vídeo e controles de empresa. Não combinam com um produto gratuito, local e voltado a desenvolvimento.

## 8. Backlog

São 36 itens em seis ondas. Cada item inclui servidor, tela, testes e documentação, e só termina quando funciona no programa. Tamanho: **P** pequeno, **M** médio, **G** grande.

Item com tela nova ou muito alterada passa antes por mockup no FigCraft: V2-03, 05, 06, 10, 14, 15, 21, 23, 24, 25 e 34.

### Onda 1: base confiável

| ID | Item | Pronto quando | Depende | Tam. |
|---|---|---|---|---|
| V2-01 | Fila e mudança de rumo | Dá para escrever com o agente trabalhando. A mensagem entra na fila ou redireciona o trabalho, e a fila pode ser editada | | M |
| V2-02 | Isolamento de comandos | No Mac, um comando não grava fora do projeto nem lê pastas de segredos. Sair do isolamento exige aprovação própria | | G |
| V2-03 | Regras de permissão | A aprovação oferece uma vez, sempre e negar. As regras aparecem em Configurações, negar vence, e `rm` e `git push` sempre perguntam | V2-02 | M |
| V2-04 | Regras do projeto | Os agentes seguem `AGENTS.md` e `CLAUDE.md`, e a tela mostra quais foram lidos | | P |
| V2-05 | Anexos e imagens | Arrastar, colar e escolher arquivos. A imagem chega aos modelos que aceitam, com aviso nos que não aceitam | | G |
| V2-06 | Busca e atalhos | `Cmd+K` encontra agentes, conversas e mensagens e abre no ponto certo | | M |
| V2-07 | Compactação por modelo | O resumo dispara perto do limite real de cada modelo, e a conversa mostra quando aconteceu | | P |

### Onda 2: agentes que trabalham mais

| ID | Item | Pronto quando | Depende | Tam. |
|---|---|---|---|---|
| V2-08 | Comandos em segundo plano | O agente deixa um servidor rodando, lê a saída e encerra. A pessoa vê e para tudo | V2-02 | M |
| V2-09 | Lista de tarefas | Trabalho longo mostra os passos e o andamento na conversa | | P |
| V2-10 | Modo plano | O agente só lê até a pessoa aprovar ou comentar o plano | V2-03 | M |
| V2-11 | Subagentes | Um agente divide a tarefa em paralelo, com limite de quantidade, um nível e orçamento comum. Quem escreve usa cópia isolada | V2-03 | G |
| V2-12 | Mensagens entre agentes | Um agente consulta outro sem encerrar o próprio trabalho. A troca aparece resumida e tem limite | V2-01 | M |
| V2-13 | Voltar e ramificar | Dá para voltar a uma mensagem ou criar outra conversa a partir dela. A tela avisa que os arquivos não voltam | | M |
| V2-14 | Perguntas com opções | O agente pergunta com botões em vez de adivinhar | | P |

### Onda 3: aprender e automatizar

| ID | Item | Pronto quando | Depende | Tam. |
|---|---|---|---|---|
| V2-15 | Skills | Lê `SKILL.md` do projeto e da pessoa, com tela para ver, criar e ligar por agente. Só o nome e a descrição ocupam o contexto | | M |
| V2-16 | Salvar como skill | "Salve isso como skill" gera um rascunho que a pessoa revisa | V2-15 | P |
| V2-17 | Memória completa | O agente corrige e esquece. Há fatos comuns a todos e organização por tema, sempre visíveis e editáveis | | M |
| V2-18 | Agendar pela conversa | "Faça isso toda manhã" cria a tarefa após confirmação, com botão Testar agora | | M |
| V2-19 | Gatilhos | Uma tarefa começa por mudança no projeto, evento do GitHub ou novidade em um app conectado, por consulta em intervalos e com limite por hora | V2-18 | G |
| V2-20 | Agente principal | Um agente escolhido sugere trabalho e avisa de problemas. Só sugere, vem desligado e tem limite de gasto | V2-17, V2-18 | M |

### Onda 4: web e resultados

| ID | Item | Pronto quando | Depende | Tam. |
|---|---|---|---|---|
| V2-21 | Pesquisar e ler a web | O agente lê páginas e cita as fontes. Endereços da rede interna são bloqueados | V2-03 | M |
| V2-22 | MCP local | Conecta servidores que rodam no computador, com aprovação do comando antes do primeiro uso | V2-03 | M |
| V2-23 | Navegador do agente | Abre, clica, preenche e fotografa em um perfil separado do navegador da pessoa. Ela vê ao vivo e assume o controle em logins | V2-21 | G |
| V2-24 | Biblioteca e prévia | Arquivos criados aparecem como cartões, com prévia de imagem, Markdown, PDF e HTML isolado | | M |
| V2-25 | Páginas | Um relatório fica salvo, e o agente atualiza sempre o mesmo | V2-24 | M |
| V2-26 | Rascunhos editáveis | E-mail, mensagem e issue podem ser editados no cartão antes de enviar | V2-03 | M |

### Onda 5: confiança

| ID | Item | Pronto quando | Depende | Tam. |
|---|---|---|---|---|
| V2-27 | Revisor automático | Opcional. Um segundo modelo confere ações arriscadas. Na dúvida ou em falha, pergunta à pessoa | V2-03 | G |
| V2-28 | Registro de ações | Histórico pesquisável e exportável do que rodou, com que regra e quem aprovou, sem segredos | V2-03 | M |
| V2-29 | Testes contra instruções escondidas | Um conjunto de arquivos e páginas maliciosos roda nos testes e não dispara ação sem aprovação | V2-03, V2-21 | M |
| V2-30 | Hooks | A pessoa roda um programa antes ou depois de cada ação. Os do projeto exigem confiar na pasta | V2-03 | M |

### Onda 6: chegar às pessoas

| ID | Item | Pronto quando | Depende | Tam. |
|---|---|---|---|---|
| V2-31 | App assinado e atualização | Instala sem aviso da Apple e avisa de versão nova. Exige a inscrição no Apple Developer Program | | M |
| V2-32 | Rodar com a janela fechada | Ícone na barra de menus e opção de abrir com o Mac. As tarefas seguem sem a janela | | M |
| V2-33 | Modelos de agente | Exporta e importa um agente com instruções e skills, sem memória nem acessos | V2-15 | P |
| V2-34 | Organizar a equipe | Fixar, duplicar, ocultar, não lido e "precisa de você" | | P |
| V2-35 | Celular pareado | Conversa e aprova pelo celular, pareado por código. Não cria regra permanente. Exige um caminho seguro até o computador, a definir | V2-03, V2-28 | G |
| V2-36 | Windows e Linux | Instalador, cofre e isolamento próprios de cada sistema | V2-02 | G |

### Por onde começar

A ordem é a das ondas. **Lançar após a onda 1 já é razoável**, desde que o V2-31 seja adiantado. A onda 1 resolve o que mais incomoda no uso diário e o maior risco de segurança. As ondas 2 e 3 são as que mais aproximam o CubeTrail do Grok.

## 9. Fontes

**Grok Bot, em `docs.grok.com/grok-bot/`:** `how-grok-bot-works`, `bots`, `chat-and-collaboration`, `skills-routines-and-automations`, `routine-triggers`, `initiative`, `computer-and-apps`, `files-and-results`, `pages`, `apps`, `mcp`, `vault`, `settings-and-notifications`, `faq`, `security`, `security/approvals-and-auto-review`, `security/bot-computers`, `security/data-and-privacy`.

**Grok Build, em `docs.grok.com/build/`:** `overview`, `modes-and-commands` e, em `features/`, `permissions`, `plan-mode`, `sandbox`, `worktrees`, `subagents`, `background-tasks`, `hooks`, `agent-messaging`, `workflows`, `remote-control`, `sessions`, `project-rules`, `skills-plugins-marketplaces`, `mcp-servers`.

**Código:** `github.com/xai-org/grok-build`, commit `2bdd1d6`. Principais módulos lidos, em parte: `xai-grok-shell`, `xai-grok-tools`, `xai-grok-workspace`, `xai-grok-memory`, `xai-grok-sandbox`, `xai-grok-session-search`, `xai-chat-state`, `xai-grok-compaction`, e o guia do usuário em `xai-grok-pager`.
