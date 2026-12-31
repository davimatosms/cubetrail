# Architecture Specification — Chat-First Multi-Agent ADE

> **Contexto para Agentes de Código (Claude Code / LLM):**
> Este documento é a fonte de verdade arquitetural do projeto. Ao implementar qualquer módulo, siga estritamente as decisões de stack, isolamento de contexto, controle de tokens e separação de camadas definidas aqui. **Não introduza dependências pesadas (ORMs complexos, brokers externos, runtimes Node no backend) sem solicitação explícita.**

---

## 1. Visão Geral e Objetivo

Construir uma **ADE (Agent Development Environment) Chat-First**, inspirada na experiência conversacional de bots especializados (estilo Grok Bot) combinada com o isolamento e poder de execução de IDEs agênticas (estilo Orca).

* **Paradigma:** Conversational-first. O usuário interage em threads/canais com múltiplos agentes especializados (ex.: `@arquiteto`, `@coder`, `@revisor`, `@devops`) que possuem identidade (`SOUL.md`), memória persistente (`MEMORY.md`), ferramentas reais (MCP / function calling) e capacidade de delegar tarefas entre si.
* **Meta de Performance:** Baixíssimo consumo de RAM/CPU em idle (< 40 MB no backend), binário único, execução fluida localmente (macOS Apple Silicon / Linux) e suporte híbrido a LLMs locais (Ollama) e APIs externas.

---

## 2. Stack Tecnológica

* **Backend / Orquestrador:** **Go (Golang)** 1.27+
  * HTTP/Router: `net/http` padrão (ou `go-chi/chi`)
  * Real-time: WebSockets (`coder/websocket` ou `gorilla/websocket`) para streaming de tokens, eventos de tool calling e pedidos de aprovação humana.
  * Concorrência: **Goroutines + Channels** (cada agente/execução de tarefa roda em goroutine isolada com `context.Context` cancelável).
* **Banco de Dados:** **SQLite** em modo `WAL` (zero containers externos, arquivo `ade.db` na pasta de dados do usuário, por padrão `~/Library/Application Support/CubeTrail` no macOS).
  * Driver recomendado: `modernc.org/sqlite` (pure Go, sem CGO para facilitar cross-compilation) ou `mattn/go-sqlite3`.
* **Frontend:** **Vite + React + TypeScript + Tailwind CSS** (leve, SPA servida pelo próprio binário Go em produção via `embed`, ou dev server em desenvolvimento). *Opcional futuro:* empacotamento desktop com **Tauri**.
* **Provedores de LLM (Agnóstico):** Interface única compatível com:
  * APIs OpenAI-compatible (Ollama local, OpenAI, xAI/Grok, DeepSeek, Groq)
  * Anthropic / Gemini (via adapters dedicados implementando a mesma interface).
  * Plano do próprio usuário, sem chave de API: Claude Code e ChatGPT (ver seção 13).

---

## 3. Arquitetura em 4 Camadas

```text
┌─────────────────────────────────────────────────────────────────┐
│                    FRONTEND (Vite + React)                      │
│  Canais/Threads • Chat Streaming • Cards de Tool Call • HITL    │
└───────────────────────────────┬─────────────────────────────────┘
                                │ WebSocket (JSON Events) + REST
┌───────────────────────────────▼─────────────────────────────────┐
│                    ORCHESTRATOR CORE (Go)                       │
│  Event Hub • @Mention Router • Agent Loop (Goroutines)          │
│  Token Budget Guard • Max-Steps Guard • Human-in-the-Loop Gate  │
└──────┬────────────────────────┬────────────────────────┬────────┘
       │                        │                        │
┌──────▼──────┐        ┌────────▼────────┐      ┌────────▼────────┐
│   MEMORY &  │        │   LLM ADAPTERS  │      │  TOOL / MCP     │
│   IDENTITY  │        │  Ollama / APIs  │      │   EXECUTOR      │
│ SQLite WAL  │        │ Prompt Caching  │      │ File Ops / Bash │
│ SOUL/MEMORY │        │ Tiered Routing  │      │ Git Worktrees   │
└─────────────┘        └─────────────────┘      └─────────────────┘
```

---

## 4. Estrutura de Pastas

```text
cmd/ade/            Entrada: opções, montagem dos módulos e encerramento
cmd/sign-release/   Assina o version.json de uma versão publicada
internal/
├── api/            Rotas REST, WebSocket, segurança da sessão e entrega da interface
├── orchestrator/   Turno dos agentes: @menções, limites, aprovação, resumo do histórico
├── scheduler/      Disparo das tarefas agendadas (seção 11)
├── llm/            Protocolos dos provedores (OpenAI, Anthropic, Gemini)
├── models/         Escolha do provedor e do modelo de cada pedido
├── claudecode/     Uso do plano Claude pelo Claude Code (seção 14)
├── chatgpt/        Uso do plano ChatGPT
├── ollama/         Estado, modelos e downloads do Ollama
├── tools/          Ferramentas dos agentes: arquivos, comandos, git e memória
├── apps/           Apps por MCP: catálogo, login, permissão e chamadas (seção 12)
├── oauth/          Partes do OAuth comuns ao ChatGPT e aos apps
├── secrets/        Cofre do sistema
├── workspace/      Quais pastas e arquivos os agentes podem tocar
├── git/            Execução segura do git
├── worktree/       Cópia isolada do projeto por conversa
├── diff/           Comparação de textos
├── memory/         SQLite, migrations e os arquivos SOUL.md e MEMORY.md
├── events/         Eventos e sua distribuição
├── notify/         Quais eventos viram notificação
├── desktop/        Navegador e notificações do sistema
├── domain/         Entidades e suas regras
└── config/, datadir/, logging/
web/                Interface, incluída no binário pelo embed.go
docs/API.md         Contrato entre o servidor e a interface
```

---

## 5. Estratégias Obrigatórias de Economia de Tokens

O backend deve impor controle de custos na arquitetura, sem depender apenas do prompt do agente:

1. **Prefix / Prompt Caching (Ordem Estática):**
   Sempre montar o array de mensagens na ordem:
   `[1. System Prompt Estático + SOUL.md]` -> `[2. Definições de Ferramentas Ativas]` -> `[3. Resumo Compactado + MEMORY.md]` -> `[4. Últimas N mensagens dinâmicas]`.
   *Nunca* injetar timestamps voláteis ou metadados dinâmicos no início do system prompt.
   No Claude Code, cada mensagem da pessoa fecha um bloco de texto, sem quebra de linha no fim: um bloco que termina em quebra de linha não é reaproveitado do cache.
2. **Lazy Loading de Ferramentas (MCP):**
   O agente recebe inicialmente apenas `nome` + `descrição curta (1 linha)` das ferramentas disponíveis. O schema JSON completo só é anexado quando o agente invoca/solicita explicitamente a ferramenta ou quando ela faz parte do *core set* daquele agente.
   No Claude Code, quem carrega é a busca do próprio programa (`ToolSearch`), ligada só quando as descrições das ferramentas extras passam de 20.000 caracteres. Abaixo disso ela gasta mais do que economiza, porque repete os nomes fora do cache a cada mensagem.
3. **Truncamento de Saída de Ferramentas:**
   Saídas de terminal (`stdout`/`stderr`) ou leituras de arquivos maiores que um limite configurável (ex.: 4.000 caracteres) devem ser truncadas/resumidas antes de retornar ao histórico do LLM.
4. **Roteamento Multi-Modelo (Tiered Routing):**
   Cada agente declara seu `model_tier` / `provider` no banco:
   * Tarefas mecânicas, resumos de histórico e triagem -> modelo local (Ollama) ou modelo rápido/barato.
   * Arquitetura, debugging complexo e revisão final -> modelo frontier.
   * Sem escolha da pessoa, a conta conectada decide: pergunta simples vai para o modelo leve (`haiku` no Claude Code, o primeiro `mini` no ChatGPT) e o resto para o modelo do plano. O que a pessoa escolheu em Settings ou no agente vale sempre.
   * No Claude, o tipo (`opus`) acompanha a versão mais nova, e uma versão exata (`claude-opus-5-5`) fica fixa. O Claude Code não lista as versões, então elas ficam em `internal/claudecode/client.go` e mudam com o app. Uma versão fora do plano é explicada na conversa.
5. **Guardrails Anti-Loop (`internal/orchestrator/guard.go`):**
   * Quando um colega termina, falha ou devolve a tarefa, quem pediu recebe o resultado e continua sozinho (`delegation.go`). Com várias tarefas, continua depois da última. Se quem pediu estiver ocupado, o resultado espera.
   * Se a pessoa para o colega ou fecha o app, ninguém continua sozinho. A tarefa fica em `pending_tasks`, e o resultado volta quando a pessoa continuar a conversa do colega.
   * `max_steps_per_turn`: padrão `8` (impede loops infinitos de tool calling).
   * `turn_token_budget`: padrão `200.000` por tarefa, com os tokens do cache, somando delegações e subtarefas. Ao chegar nele, a tarefa inicia uma nova contagem e continua sozinha, até 10 vezes. Depois disso, para e avisa o usuário no chat. Continuar não renova os passos, e uma tarefa agendada com limite próprio para nele, porque roda sem ninguém olhando.

---

## 6. Banco de Dados (SQLite)

O esquema está em `internal/memory/migrations/`, a única fonte. Cada arquivo roda uma vez, na ordem, e um arquivo já publicado não muda: uma alteração é sempre um arquivo novo. As datas são milissegundos em UTC.

| Tabela | Guarda |
|---|---|
| `agents` | Identidade, modelo, permissões, limites e aparência. `SOUL.md` e `MEMORY.md` ficam em `agents/<slug>/`, na pasta de dados |
| `threads` e `messages` | Conversas, resumo do histórico antigo e o estado que o provedor pede de volta (`provider_state`) |
| `pending_tasks` | Tarefa passada a um colega cujo resultado ainda não voltou para quem pediu |
| `approvals` | Pedidos de aprovação e a decisão |
| `settings` | Uma linha com as preferências. `project_dir` é a pasta do projeto que a pessoa está vendo |
| `projects` | Pastas de trabalho. Conversas e regras de permissão apontam para o `id`, que não muda se a pasta mudar de lugar. Remover só esconde |
| `worktrees` | Cópias isoladas. Não somem junto com a conversa, para que nenhuma pasta fique esquecida no disco |
| `connections` e `agent_connections` | Apps e quais agentes podem usá-los. **Sem credenciais** |
| `scheduled_tasks` e `scheduled_runs` | Tarefas agendadas e execuções |
| `usage` | Consumo de tokens. Continua contando depois que a conversa é apagada |

---

## 7. Contrato entre Servidor e Interface

Rotas, comandos e eventos estão em [`docs/API.md`](docs/API.md), e um teste acusa o que faltar lá.

* **REST** lê e configura. **WebSocket** conversa: a interface manda comandos e recebe eventos com o envelope `{type, thread_id, payload}`.
* Um cliente lento é desconectado e deve ler a conversa de novo, em vez de perder eventos sem saber.

---

## 8. Fluxo de Aprovação Humana (Human-in-the-Loop)

Quando um agente solicita uma ferramenta classificada como sensível (ex.: `shell_exec`, `fs_write`, `git_push`):
1. O `runner.go` cria um registro em `approvals` e registra um `chan ApprovalDecision` em memória indexado por `approval_id`.
2. O backend envia `approval.required` via WebSocket.
3. A goroutine do agente bloqueia no `select` aguardando decisão do canal, timeout ou cancelamento de contexto (`<-ctx.Done()`).
4. Ao receber `approval.decision` do frontend, o canal é desbloqueado e o loop continua ou informa ao LLM que o usuário recusou a ação.

---

## 9. Roadmap de Implementação (Ordem Recomendada)

Ao iniciar o desenvolvimento, siga esta sequência incremental para manter o projeto sempre compilável e testável:

1. **Fase 1 — Fundação & Chat Simples (MVP):**
   * Configurar `go.mod`, `internal/domain`, `internal/memory` (SQLite WAL + migrations).
   * Implementar `internal/llm/openai_compat.go` com suporte a streaming SSE (testar contra Ollama local).
   * Subir servidor HTTP + WebSocket em `cmd/ade/main.go`.
2. **Fase 2 — Multi-Agentes & Identidade:**
   * Implementar leitura de `agents/*/SOUL.md` e `MEMORY.md`.
   * Implementar `internal/orchestrator/router.go` para roteamento via `@mencoes` e encadeamento entre agentes.
   * Adicionar `guard.go` (limites de passos e tokens).
3. **Fase 3 — Ferramentas & HITL:**
   * Criar `internal/tools/registry.go` com `fs_read`, `fs_write` (com diff) e `shell_exec` (com truncamento).
   * Implementar `internal/orchestrator/hitl.go` com aprovação em tempo real via WebSocket.
4. **Fase 4 — Isolamento Git & UI Completa:**
   * Adicionar `internal/worktree` para que agentes com `workspace_mode = 'worktree'` trabalhem em branches isoladas.
   * Finalizar interface `web/` (Vite + React + Tailwind) com cards colapsáveis de tool call, indicador de tokens cacheados e botões de Aprovar/Recusar.
5. **Fase 5 — Plugins (apps via MCP):**
   * Implementar `internal/connections` (login, cofre do sistema e cliente MCP) e a permissão por agente.
   * Começar pelo GitHub e por um servidor MCP próprio; os demais apps seguem o mesmo caminho.
6. **Fase 6 — Tarefas agendadas:**
   * Implementar `internal/scheduler`, reaproveitando o `runner.go`, o `guard.go` e a aprovação humana.

---

## 10. Regras para Contribuição (Claude Code)

* Mantenha o código Go idiomático, simples e explícito (sem over-engineering de abstrações).
* Toda goroutine lançada para um agente **deve** aceitar e respeitar `context.Context` para evitar leaks e permitir cancelamento imediato pelo usuário.
* Sempre logue e persista `tokens_in`, `tokens_out` e `cached_tokens` quando retornados pelo provedor.
* Nunca execute comandos de shell do LLM sem passar pelo timeout configurado e pelo gate de `approvals` (a menos que explicitamente marcado como modo *auto-approve* pelo usuário).

---

## 11. Tarefas Agendadas

* **Onde roda:** no próprio processo Go, sem serviço externo. As tarefas só rodam com o CubeTrail aberto e o computador ligado, e a interface deve dizer isso.
* **Disparo:** uma goroutine confere os horários a cada 10 segundos (um timer longo pararia com o computador suspenso), grava a execução em `scheduled_runs` e chama o `runner.go` normal. Os limites do `guard.go` valem igual.
* **Horários:** guardar o cron e o fuso do usuário; calcular `next_run_at` em UTC. No início do horário de verão, um horário que não existe roda quando o relógio salta; no fim, um horário que se repete roda uma vez.
* **Horário perdido:** ao abrir o app, uma tarefa atrasada roda **uma única vez**, mesmo que tenha perdido vários horários.
* **Sem sobreposição:** se a execução anterior ainda estiver ativa ou aguardando aprovação, o novo horário é pulado.
* **Aprovação humana:** agendar **não** dispensa a aprovação. Uma ferramenta sensível deixa a execução em `waiting_approval` até o usuário responder.
* **App fechado no meio:** ao reiniciar, execuções abertas viram `interrupted` e suas aprovações pendentes viram `expired`. Nada sensível é repetido automaticamente.

---

## 12. Plugins: Apps Conectados via MCP

* **Apps iniciais:** GitHub, Google Calendar, Slack, Notion, Trello, Google Drive, Gmail, Figma, Jira e Linear, além de "Outro app" (endereço de um servidor MCP próprio). Os endereços em `internal/apps/catalog.go` vieram dos fabricantes e foram conferidos em 23/12/2026. O servidor online do Figma só aceita programas aprovados, então o catálogo usa o do aplicativo no computador. GitHub, Slack e os do Google não registram o CubeTrail sozinhos: o usuário cola um token (GitHub) ou cria um cliente OAuth.
* **Login:** OAuth com PKCE no navegador do usuário, com retorno em `127.0.0.1` numa porta temporária e validação do `state`. Para servidores sem OAuth, aceitar um token colado pelo usuário.
* **Credenciais:** guardar somente no cofre do sistema (Keychain no macOS, Secret Service no Linux). **Nunca** gravar tokens no SQLite, em logs, em eventos WebSocket ou no contexto enviado ao LLM.
* **Permissão por agente:** um agente só enxerga e chama ferramentas das conexões listadas para ele em `agent_connections`. A checagem é feita no backend a cada chamada, não no prompt.
* **Aprovação humana:** ferramentas que enviam, alteram ou apagam algo no app externo seguem a seção 8. Ferramenta sem classificação conhecida é tratada como sensível. A marca de "somente leitura" vem do próprio app, então só dispensa a aprovação se o usuário disser que confia nele.
* **Conteúdo externo não é instrução:** textos vindos dos apps (e-mails, mensagens, issues) entram no histórico como dados e não podem liberar ferramentas nem aprovar ações.
* **Tokens do LLM:** os schemas dos apps seguem o lazy loading da seção 5.
* **Desconectar:** apagar a credencial do cofre, revogar no provedor quando houver suporte e remover as permissões dos agentes.

---

## 13. Acesso aos Modelos: Plano do Usuário, Local e Chave de API

O CubeTrail é **gratuito e de código aberto**. Regras consultadas em 22/12/2026; reler as páginas oficiais antes de implementar e antes de lançar.

* **Claude Code (plano Claude):** executar como subprocesso o binário oficial instalado pelo usuário.
  * O binário não pode ser modificado, nem ter métodos de login removidos.
  * O login acontece somente no fluxo da Anthropic, aberto pelo próprio Claude Code. O CubeTrail **não** oferece login do Claude, e **não** lê, guarda ou reutiliza as credenciais.
  * Aceitar os Commercial Terms e confirmar o caso de uso com a Anthropic antes do lançamento. Não usar os logos da Anthropic.
  * Referência: https://code.claude.com/docs/en/legal-and-compliance
* **ChatGPT (planos elegíveis):** usar "Sign in with ChatGPT", no caminho para apps de código aberto ou locais (em prévia). Guardar os tokens no cofre do sistema, como na seção 12.
  * O registro do app acontece no primeiro login, sem segredo nem cadastro prévio. O `client_id` recebido vale para aquela conta e é reutilizado.
  * O cofre guarda só o token de renovação e a identidade. O token de acesso dura uma hora e fica apenas na memória, porque o Keychain limita cada segredo a cerca de 3 KB.
  * O uso é pela Responses API com `store: false`, e as ferramentas vão dentro de um `namespace`, como a prévia exige.
  * O botão precisa seguir as diretrizes de marca da OpenAI, com o texto oficial "Continue with ChatGPT".
  * Referência: https://developers.openai.com/siwc/token-sharing-open-source
* **Ollama:** detectar se está instalado e rodando, listar os modelos, e baixar ou remover modelos pela API local. Se faltar, o botão "Instalar" usa o instalador oficial, sempre após a confirmação do usuário.
* **Chave de API (opcional):** para Gemini, xAI e quem preferir pagar por uso. A chave fica no cofre do sistema.
* **Dois tipos de adapter:** Ollama e APIs usam o loop do `runner.go`. O Claude Code tem o próprio loop de agente; nesse caso o CubeTrail repassa os eventos ao WebSocket e liga os pedidos de permissão dele ao fluxo da seção 8. Validar isso com um protótipo **antes** da Fase 2, incluindo como aplicar `max_steps` e a permissão por agente.
* **Não é MCP:** MCP conecta agentes a apps (seção 12). O acesso ao modelo é sempre um dos caminhos acima.

---

## 14. Integração com o Claude Code (validada em 23/12/2026, versão 2.1.356)

O protótipo rodou o binário oficial com a assinatura do usuário e confirmou que aprovação, limite e cancelamento ficam sob controle do CubeTrail.

* **Comando:** `claude -p --output-format stream-json --verbose --include-partial-messages`, com o texto pela entrada padrão e a pasta do projeto como diretório atual.
* **Ferramentas:** `--tools ""` desliga todas as ferramentas do Claude Code. Ele recebe só as do CubeTrail, por um servidor MCP HTTP local que existe durante cada execução. Assim, permissões, aprovações, limites e histórico são os mesmos de qualquer outro provedor, e não dependem de regras do Claude Code.
* **Ordem:** o Claude Code pode chamar a ferramenta antes de informar o fim da resposta que a pediu. A chamada traz `_meta["claudecode/toolUseId"]`, e o CubeTrail espera a resposta ser salva antes de executar.
* **Espera pelo usuário:** sem `MCP_TOOL_TIMEOUT`, o pedido expira em 60 segundos e é repetido. A variável precisa cobrir o tempo máximo de aprovação.
* **Isolamento:** `--setting-sources ""` e `--strict-mcp-config` impedem que hooks, permissões e servidores MCP pessoais do usuário mudem o comportamento.
* **Limite de passos:** `--max-turns` encerra com `subtype: "error_max_turns"` e código de saída 1.
* **Cancelamento:** `SIGTERM` encerra em menos de um segundo, com código 143, e a ação pendente não é executada.
* **Uso de tokens:** a mensagem `result` traz `usage` e `num_turns`. A entrada total é a soma de `input_tokens`, `cache_creation_input_tokens` e `cache_read_input_tokens`.
* **Segredos:** a configuração MCP leva um token próprio de cada execução, em arquivo com permissão `0600`, nunca nos argumentos do processo. As variáveis `ANTHROPIC_*` e `CLAUDE*` do ambiente são removidas, para usar o plano e não uma chave perdida no ambiente.
* **Limite conhecido:** o orçamento de tokens só pode ser conferido entre mensagens do fluxo, não antes de cada chamada interna.

## 15. Isolamento de Comandos (V2-02)

No Mac, `shell_exec` roda dentro do `sandbox-exec`, com o perfil escrito em `internal/tools/sandbox.go`. Um agente com pasta própria, que fica dentro da pasta de dados, vê só que as pastas acima da dele existem, porque o Git confere isso. Ele não lista nem lê o que há nelas.

* **Gravação:** só no projeto, no repositório Git dele, nas pastas temporárias e em um cache próprio (`~/Library/Caches/CubeTrail/commands`), para onde vão os downloads de npm, Go, Cargo e outros.
* **Leitura:** livre, menos nas pastas de segredos (`.ssh`, `.aws`, chaves, navegadores) e nos dados do CubeTrail.
* **Git:** os ganchos e a configuração do repositório não podem ser alterados, porque o próximo comando `git` da pessoa executaria o que estivesse neles.
* **Serviços do sistema:** só os da lista. Sem ela, um comando grava preferências, abre programas ou consulta o Keychain por meio de outro processo.
* **Rede:** aberta, porque instalar pacotes precisa dela. Um comando ainda pode enviar para fora o que consegue ler.
* **Sair do isolamento:** o agente pede com `unprotected` e um motivo, e isso sempre exige aprovação, mesmo que comandos estejam liberados. `git push` segue o mesmo caminho, porque usa as credenciais da pessoa.
* **Outros sistemas:** ainda não há isolamento, então todo comando pede aprovação.

A Apple marca o `sandbox-exec` como obsoleto, mas ele continua no sistema e é usado por outras ferramentas de agentes. Se for removido, os comandos falham em vez de rodar sem proteção.

### Fim de um comando em segundo plano (V5-19)

Quando o comando termina sozinho, com sucesso ou erro, o agente que o iniciou é chamado de novo (`internal/orchestrator/commandend.go`).

- **Hora:** só com a conversa livre. Se há uma resposta em andamento, o resultado espera o fim dela.
- **Quem espera:** o agente recebe esse aviso junto com a resposta do comando, e `shell_output` espera no máximo 10 segundos. Só com a regra na descrição da ferramenta, o Claude Haiku continuava esperando.
- **Formato:** entra na conversa como se o agente tivesse usado `shell_output`. A saída continua sendo resultado de ferramenta, nunca um pedido da pessoa.
- **Limites:** a continuação gasta do mesmo limite de tokens e mantém as restrições do pedido que iniciou o comando. O mesmo comando chama o agente no máximo 10 vezes por pedido.
- **Só anota, sem chamar:** quando a última resposta foi parada, falhou ou chegou a um limite. A pessoa decide se continua.
- **Não avisa:** comando que o agente já viu terminar, que alguém parou, de conversa apagada ou quando o app fecha. Também não é chamado quem faz uma subtarefa, uma tarefa passada por um colega ou uma tarefa agendada: ali o fim da resposta é o fim do trabalho. Nesses casos, o agente é avisado de que precisa esperar, com até 1 minuto por consulta.

## 16. Regras de Permissão (V2-03)

A decisão fica em `domain.DecideByRules`, consultada em `Runner.executeTool` antes de qualquer pedido de aprovação. A ordem é:

1. **Nunca:** uma regra que nega recusa a ação sem perguntar, e vence qualquer regra que permite.
2. **Sempre perguntar:** comandos comuns de apagar (como `rm`), comandos de administrador, comandos que citam um arquivo de senha ou chave, `git push` e comandos fora da área protegida pedem aprovação mesmo com regra ou permissão liberada. Só a permissão total dispensa essa pergunta. O reconhecimento é pelo texto do comando: `dangerousCommand` procura nomes como `rm` e formas como `git clean`, `git reset --hard` e `-delete`, e `workspace.MentionsSecret` procura nomes de arquivo com a mesma lista e as mesmas exceções das ferramentas de arquivo (`.env` pergunta, `.env.example` não). Opções que só tiram `.git` de uma busca não contam. O limite é este: só vale o que está escrito no comando. Um script ou `git restore .`, por exemplo, ainda pode apagar ou sobrescrever arquivos do projeto, e um script ainda pode ler os arquivos de senha do projeto e os de fora dele que a sandbox não bloqueia.
3. **Permitir:** uma regra que permite dispensa a pergunta.
4. **Permissão total:** se a pessoa a ligou naquele agente, toda ação roda sem perguntar e sem passar pelo modelo revisor, inclusive as do item 2.
5. **Permissão do agente:** sem regra nem permissão total, vale o que está na ficha dele.

A permissão total (`full_access`) nasce desligada e só a pessoa a liga, agente por agente: nenhuma ferramenta a altera, e a cópia de um agente nasce sem ela. `Call.FreedByFullAccess` vale para toda ação, menos a aprovação de um plano. Uma pergunta à pessoa volta ao agente com a ordem de decidir sozinho. O limite de passos e o de contagens de tokens também não valem para esse agente. A trava de chamadas repetidas e o limite de repasses entre agentes continuam. O valor é lido do banco a cada ação, para que desligar valha também no trabalho em andamento. Hooks, modo plano e somente leitura continuam valendo. Subtarefas e tarefas agendadas usam a chave do agente que executa a ação. No registro, a decisão aparece como `full_access`.

"Always allow" cria uma regra só para o comando exato e só para aquele agente. O texto da regra vem do pedido salvo no banco, nunca da tela. Uma regra de app fica presa à conexão, então outro servidor com o mesmo nome não a herda, e some quando o app é desconectado.

Em uma regra que permite, `*` não cobre `;`, `|`, `$( )` e outros sinais que juntam comandos: `npm run *` não libera `npm run x; curl ...`. Uma regra que nega olha cada parte do comando, mas não encontra um comando escondido de propósito, por exemplo em um script. Nesse caso, quem protege é o isolamento da seção 15.

## 17. Regras do Projeto (V2-04)

`workspace.ProjectRules` lê `AGENTS.md` e `CLAUDE.md` da raiz do repositório até a pasta do projeto, e o texto entra no fim da instrução de sistema. A mais específica vem por último e vence. Links para fora do repositório e arquivos de segredos são ignorados, e o total é limitado a 24.000 caracteres, com aviso ao modelo sobre o corte.

Essas regras orientam, mas não autorizam: permissões e isolamento são decididos no código (seções 15 e 16), então um repositório malicioso não libera ações escrevendo isso no arquivo. Um agente com worktree próprio lê a versão que está no commit, e não vê um arquivo ignorado pelo Git.

## 18. Anexos (V2-05)

Os arquivos ficam na tabela `attachments`, presos à conversa, e são apagados com ela. A tela envia cada um antes da mensagem. O que não for usado por nenhuma mensagem é removido depois de um dia. O tipo vem do conteúdo, nunca do nome.

| Tipo | Como chega ao modelo |
|---|---|
| Texto | Dentro da mensagem, até 40.000 caracteres |
| Imagem | No formato de cada provedor. No Ollama, só se o modelo declara `vision` |
| PDF | Anthropic, Claude Code e Gemini |

Quando o modelo não abre o arquivo, ele recebe um aviso no lugar, e a tela avisa a pessoa antes do envio. Cada pedido leva até 14 MB de imagens e PDFs, começando pelos mais recentes.

## 19. Busca e atalhos (V2-06)

`Cmd+K` abre a busca em qualquer tela. Agentes e conversas são filtrados na própria interface, que já os tem. As mensagens usam o FTS5 do SQLite, na tabela `message_search`, mantida por gatilhos. O índice guarda só o que a pessoa e os agentes disseram, não o resultado das ferramentas, e ignora acentos e maiúsculas.

Cada palavra digitada vai entre aspas para o FTS5, então nada do que a pessoa escreve é lido como comando da busca. Uma mensagem abre em `?message=<posição>`: a conversa carrega as páginas antigas até chegar nela.

| Atalho | Ação |
|---|---|
| `Cmd+K` | Buscar |
| `Shift+Cmd+O` | Nova conversa com o agente aberto |
| `Cmd+,` | Configurações |
| `Cmd+Enter` | Aprovar o pedido mais antigo da conversa aberta |
| `Cmd+Backspace` | Recusar esse pedido |

Fora do Mac, `Ctrl` no lugar de `Cmd`. Os atalhos param enquanto uma janela está aberta.

Os dois de aprovação só respondem quando o cartão está inteiro na parte visível da conversa há meio segundo, sem texto no campo em uso e sem a tecla presa. Em Activity eles não existem, porque pode haver vários pedidos juntos.

**Foco do teclado (V5-17).** Na janela do Mac, `tabFocusesLinks` faz o Tab chegar a botões e links, o que o WebKit não faz por padrão. O navegador perde o foco quando o elemento focado sai da tela, então quem o remove diz para onde ele vai:

- Etapa nova do primeiro uso: o título dela.
- Conversa que abre, mensagem enviada, resposta parada ou painel fechado: o campo de mensagem. Ao abrir uma conversa, só se o foco se perdeu.
- Pedido respondido: o próprio pedido.
- Janela com campo de texto: o primeiro campo. Ao fechar, o foco volta ao botão que a abriu.

## 20. Resumo por modelo (V2-07)

O histórico mais antigo vira resumo antes de cada chamada que não caberia no modelo. O limite do histórico é o menor destes dois valores:

- **Contexto do modelo:** três quartos dele, menos as instruções e as ferramentas. O resto fica para a resposta.
- **Um décimo do limite de tokens por tarefa:** cada passo envia o histórico de novo, então um histórico maior esgotaria o limite em poucos passos. Com o padrão de 200.000, são 20.000 tokens. No Claude Code, que mantém o próprio histórico enquanto roda, uma nova contagem reinicia o programa depois que todas as ferramentas pedidas têm o resultado salvo, e o resumo acontece nesse momento, se for preciso.

| Provedor | Contexto usado |
|---|---|
| Ollama | O que ele escolheu ao carregar o modelo, lido em `/api/ps`. Se não informar, 4.096 |
| Claude Code e Anthropic | 200.000 |
| Outros | 128.000 |

Os valores da nuvem são mínimos seguros, não o máximo de cada modelo. O Ollama usa 4.096 em computadores com menos de 24 GB de memória de vídeo e corta em silêncio o que passar disso. O endereço compatível com a OpenAI não permite mudar esse valor por pedido: a pessoa aumenta nos ajustes do Ollama.

O resumo lê só o começo e o fim dos resultados e dos pedidos de ferramentas, até 1.000 caracteres de cada, e tem no máximo 400 palavras. O motivo e as medições estão em [docs/ESTUDO-TOKENS.md](docs/ESTUDO-TOKENS.md).

Ao trocar para um modelo menor, o histórico é resumido em partes que cabem nele. A conversa mostra o aviso no ponto em que o resumo aconteceu, e as mensagens originais continuam lá.

## 21. Pinguim, 3D e movimento (V3)

**Estado do agente.** `web/src/domain/agentState.ts` decide um de seis estados: esperando, com problema, trabalhando, pensando, terminou ou descansando. Todas as telas usam o mesmo, então a lista, a conversa e o acampamento não se contradizem.

**Um personagem em 3D.** Fica em `web/src/shared/penguin3d/` e aparece de duas formas. O `AgentAvatar` é o rosto em círculo, usado em todo lugar que mostra um agente. O `Penguin3D` é o corpo inteiro: conversa nova, primeiro uso, criar e editar agente e telas vazias. O acampamento de Activity usa o mesmo personagem.

- Usa `three`, baixado do próprio app depois que a interface abre. Até lá, o avatar é um círculo na cor do agente.
- Todos os avatares dividem um só desenho 3D (`avatar.ts`), porque o navegador limita quantos podem ficar abertos. A serra vira uma imagem por cor, e os avatares parados iguais dividem a mesma imagem.
- Nas listas, o avatar só mexe os olhos e só é redesenhado quando algo muda.
- Desenha até 30 quadros por segundo e para quando sai da tela. O acampamento cai para 15 quando todos descansam.
- Sem WebGL, o `Mascot`, um desenho plano em SVG, entra no lugar.
- É decorativo e fica escondido do leitor de tela. O nome e o estado estão sempre em texto.
- O acampamento mostra até 12 agentes. Quem espera a pessoa tem prioridade.

**Telas vazias.** `EmptyScene` diz o que aparece ali e como começar. Em Activity ele não tem pinguim, porque o acampamento já está logo acima.

**Movimento.** O ajuste "Animations" e o "Reduzir movimento" do sistema desligam tudo: o CSS em `styles.css`, e o JavaScript por `useHasMotion` e `enterAndLeave`. O 3D vira uma imagem parada. Movimento novo precisa respeitar os dois.

**Entrada e saída.** `enterAndLeave.ts` anima mensagens, painéis de arquivo, menus e diálogos. Na saída, uma cópia inerte faz o movimento, porque o React já tirou o original. O histórico de uma conversa abre parado.

**Entrega entre agentes.** O cartão é montado na interface, a partir dos avisos com `linked_thread_id`. O servidor não guarda nada a mais.

**Ditado por voz.** Só existe no app do Mac, a partir do macOS 26. A página pede pelo canal `dictation` (`useDictation.ts`), o app abre o ajudante "CubeTrail Dictation" (`desktop/macos/dictation/`), e o texto volta por um evento.

- O ajudante é outro programa, porque todo comando de agente herda as permissões do CubeTrail. O microfone é só do ajudante.
- Ele é instalado em `CubeTrail/dictation`, na pasta de dados. Dentro do pacote do app, o macOS o trataria como o próprio CubeTrail. A cópia só é trocada quando o código dele muda, para não perder a permissão.
- Os dois conversam por um socket local, ao lado do ajudante, aberto para um ditado só, e cada um confere a assinatura do outro. Sem um Developer ID, ela prova só o nome: um comando fora do modo protegido poderia imitá-lo. No modo protegido, um comando não alcança o socket nem abre o ajudante.
- O reconhecimento é do próprio Mac. Se faltar o idioma, o macOS baixa o modelo dele uma vez.
- O ditado para com um clique, Esc, ao enviar, ao digitar, ao trocar de conversa ou de app. Três segundos depois de parar, o ajudante encerra mesmo que o macOS não responda.

**A ilha em volta da câmera.** Só existe no app do Mac. `desktop/macos/island.swift` abre uma segunda janela, por cima de qualquer app, com a rota `/island` da mesma interface e da mesma sessão. A página decide o que mostrar e o tamanho. O Swift informa a largura da câmera, se o CubeTrail está à frente e se o mouse está em cima, e abre a conversa escolhida na janela principal.

- A janela nunca recebe o teclado e tem o tamanho exato do desenho, para não cobrir cliques de outros apps.
- Responder por ali usa a mesma rota de aprovação do app. Só dá para responder ao pedido que cabe inteiro na ilha (`canAnswerOnIsland`): planos, perguntas, textos longos e pedidos com aviso do revisor só têm o botão de abrir.
- Os botões ficam travados por meio segundo, porque a ilha pode abrir embaixo do mouse.
- `settings.updated` avisa as duas janelas quando um ajuste muda.

**O atalho global.** Só existe no app do Mac. `desktop/macos/ask.swift` registra a combinação no macOS, sem pedir permissão, e mostra uma terceira janela com a rota `/ask`. A página lê os ajustes e diz ao Swift qual combinação vale. Vazia, o atalho fica desligado.

- A janela recebe o teclado sem ativar o CubeTrail. Ao fechar, o teclado volta sozinho para o app em que a pessoa estava.
- O pedido usa o mesmo envio da conversa, em uma conversa nova no projeto selecionado.
- Clicar fora esconde a janela e guarda o texto. O ditado para quando ela perde o teclado.

**Base visual.** Textos, cantos, sombras, cores e estados de botão saem de uma escala única, no `@theme` de `web/src/styles.css`. Os valores do Tailwind para texto, canto e sombra foram apagados: `text-sm` e `rounded-xl` não existem mais. Os espaços usam os passos de 4 px do Tailwind. `visualBase.test.ts` falha se aparecer um valor solto. Um link com cara de botão usa `BUTTON_LINK`. O contorno do foco pelo teclado é azul.

## 22. Atualização do app no Mac (V5-13)

O código está em `internal/updates`. O `version.json` do site traz `version`, `sha256`, `size` e `signature`.

1. **Assinatura.** `Release.isTrusted` confere a assinatura Ed25519 sobre versão, SHA-256 e tamanho. Sem ela, o cartão só leva ao site. Uma versão igual ou mais antiga não é oferecida.
2. **Download.** O endereço é fixo no programa e nunca vem da resposta. O arquivo vai para `updates/`, na pasta de dados, e precisa ter o tamanho e o SHA-256 assinados.
3. **Conferência.** O app novo é copiado para o lado do atual, com nome oculto. O `codesign` confere se está inteiro, e a versão e o identificador precisam ser os esperados.
4. **Troca.** Um processo separado fecha o app, espera a janela e o servidor terminarem, troca as pastas e abre o novo. Se a troca falha, o antigo volta ao lugar. As sobras são apagadas na próxima abertura.

**Permissões do macOS.** O app não tem certificado da Apple, então o Mac prende cada permissão ao código exato daquela versão. Depois da troca, as permissões dadas antes, como Documentos, Mesa, Downloads e Fotos, deixam de valer, e o Mac deve pedir cada uma de novo no primeiro uso. Conferido em 29/12/2026, da 0.1.11 para a 0.1.12: ao abrir o app, nenhum pedido apareceu.

Uma cópia aberta do instalador, sem permissão de escrita na pasta ou fora do Mac não se atualiza e mostra o link do site. Os endereços e a chave pública só mudam em uma compilação de teste, com `-ldflags`.
