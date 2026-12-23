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

## 4. Estrutura de Pastas Sugerida

```text
ade/
├── cmd/
│   └── ade/
│       └── main.go              # Entrypoint, flags, bootstrap do DB, HTTP/WS server
├── internal/
│   ├── api/
│   │   ├── http.go              # Rotas REST (threads, agentes, config, worktrees)
│   │   └── ws.go                # Hub WebSocket, broadcast e despacho de comandos
│   ├── orchestrator/
│   │   ├── router.go            # Parser de @mencoes e roteamento entre agentes
│   │   ├── runner.go            # Agent Loop principal (Prompt -> LLM -> Tool -> Reply)
│   │   ├── hitl.go              # Gate de aprovação humana via Go channels
│   │   └── guard.go             # Limite de tokens, max iterations e anti-loop
│   ├── llm/
│   │   ├── provider.go          # Interface LLMProvider + structs de Message/ToolCall
│   │   ├── openai_compat.go     # Adapter para Ollama, Grok/xAI, OpenAI, etc.
│   │   └── router.go            # Roteamento multi-modelo (tier barato vs frontier)
│   ├── memory/
│   │   ├── db.go                # Conexão SQLite (WAL), migrations e queries
│   │   ├── store.go             # Persistência de threads, mensagens e usage
│   │   └── identity.go          # SOUL.md e MEMORY.md de cada agente, em `agents/<slug>/` na pasta de dados
│   ├── tools/
│   │   ├── registry.go          # Registry com suporte a lazy loading de schemas
│   │   ├── fs.go                # Leitura/escrita de arquivos com geração de diff
│   │   ├── shell.go             # Execução de comandos com timeout e truncamento
│   │   └── git_worktree.go      # Gerenciamento isolado de git worktrees por tarefa
│   ├── scheduler/
│   │   └── scheduler.go         # Disparo de tarefas agendadas (ver seção 11)
│   ├── connections/
│   │   ├── oauth.go             # Login nos apps (OAuth com PKCE) e renovação de tokens
│   │   ├── keychain.go          # Credenciais no cofre do sistema operacional
│   │   └── mcp_client.go        # Cliente MCP dos apps conectados (ver seção 12)
│   └── domain/
│       └── models.go            # Entidades centrais (Agent, Thread, Message, Event)
├── web/                         # Frontend Vite + React + Tailwind
├── ARCHITECTURE.md
└── go.mod
```

---

## 5. Estratégias Obrigatórias de Economia de Tokens

O backend deve impor controle de custos na arquitetura, sem depender apenas do prompt do agente:

1. **Prefix / Prompt Caching (Ordem Estática):**
   Sempre montar o array de mensagens na ordem:
   `[1. System Prompt Estático + SOUL.md]` -> `[2. Definições de Ferramentas Ativas]` -> `[3. Resumo Compactado + MEMORY.md]` -> `[4. Últimas N mensagens dinâmicas]`.
   *Nunca* injetar timestamps voláteis ou metadados dinâmicos no início do system prompt.
2. **Lazy Loading de Ferramentas (MCP):**
   O agente recebe inicialmente apenas `nome` + `descrição curta (1 linha)` das ferramentas disponíveis. O schema JSON completo só é anexado quando o agente invoca/solicita explicitamente a ferramenta ou quando ela faz parte do *core set* daquele agente.
3. **Truncamento de Saída de Ferramentas:**
   Saídas de terminal (`stdout`/`stderr`) ou leituras de arquivos maiores que um limite configurável (ex.: 4.000 caracteres) devem ser truncadas/resumidas antes de retornar ao histórico do LLM.
4. **Roteamento Multi-Modelo (Tiered Routing):**
   Cada agente declara seu `model_tier` / `provider` no banco:
   * Tarefas mecânicas, resumos de histórico e triagem -> modelo local (Ollama) ou modelo rápido/barato.
   * Arquitetura, debugging complexo e revisão final -> modelo frontier.
5. **Guardrails Anti-Loop (`internal/orchestrator/guard.go`):**
   * `max_steps_per_turn`: padrão `8` (impede loops infinitos de tool calling).
   * `max_tokens_per_thread_turn`: interrompe e avisa o usuário no chat se o orçamento for excedido.

---

## 6. Esquema de Banco de Dados (SQLite)

```sql
CREATE TABLE IF NOT EXISTS agents (
    id TEXT PRIMARY KEY,
    slug TEXT UNIQUE NOT NULL,          -- ex: "arquiteto", "coder"
    name TEXT NOT NULL,
    role TEXT NOT NULL,
    provider TEXT NOT NULL,             -- ex: "ollama", "claude-code", "chatgpt", "openai", "xai"
    model TEXT NOT NULL,                -- ex: "qwen2.5-coder:7b", "grok-3"
    workspace_mode TEXT DEFAULT 'none', -- "none" | "shared" | "worktree"
    max_steps INTEGER DEFAULT 8,
    color TEXT NOT NULL,                -- "violet" | "blue" | "teal" | "pink" | "lime" | "red"
    accessory TEXT NOT NULL,            -- "beret" | "headphones" | "glasses" | "hardhat" | "gradcap"
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS agent_permissions (
    agent_id TEXT NOT NULL,
    action TEXT NOT NULL,               -- "read_files" | "write_files" | "run_commands"
    policy TEXT NOT NULL,               -- "allow" | "ask"
    PRIMARY KEY (agent_id, action),
    FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS threads (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    summary TEXT DEFAULT '',            -- Histórico antigo compactado
    worktree_path TEXT DEFAULT '',      -- Caminho da git worktree se aplicável
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS messages (
    id TEXT PRIMARY KEY,
    thread_id TEXT NOT NULL,
    sender_type TEXT NOT NULL,          -- "user" | "agent" | "system" | "tool"
    sender_id TEXT,                     -- agent_id ou "user"
    content TEXT NOT NULL,
    tool_calls_json TEXT,               -- Chamadas executadas pelo agente
    tokens_in INTEGER DEFAULT 0,
    tokens_out INTEGER DEFAULT 0,
    cached_tokens INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (thread_id) REFERENCES threads(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS approval_requests (
    id TEXT PRIMARY KEY,
    thread_id TEXT NOT NULL,
    agent_id TEXT NOT NULL,
    tool_name TEXT NOT NULL,
    args_json TEXT NOT NULL,
    status TEXT DEFAULT 'pending',      -- "pending" | "approved" | "rejected" | "expired"
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS scheduled_tasks (
    id TEXT PRIMARY KEY,
    agent_id TEXT NOT NULL,
    thread_id TEXT NOT NULL,            -- Thread onde o resultado aparece
    title TEXT NOT NULL,
    prompt TEXT NOT NULL,
    cron TEXT NOT NULL,                 -- ex: "0 9 * * 1-5"
    timezone TEXT NOT NULL,             -- ex: "America/Sao_Paulo"
    enabled INTEGER NOT NULL DEFAULT 1,
    next_run_at DATETIME,               -- UTC
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE,
    FOREIGN KEY (thread_id) REFERENCES threads(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS scheduled_runs (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL,
    scheduled_for DATETIME NOT NULL,    -- UTC
    status TEXT NOT NULL,               -- "running" | "waiting_approval" | "done" | "failed" | "interrupted"
    error TEXT DEFAULT '',
    started_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    finished_at DATETIME,
    UNIQUE (task_id, scheduled_for),    -- Impede rodar o mesmo horário duas vezes
    FOREIGN KEY (task_id) REFERENCES scheduled_tasks(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS connections (
    id TEXT PRIMARY KEY,
    app TEXT NOT NULL,                  -- ex: "github", "slack", "custom"
    display_name TEXT NOT NULL,
    server_url TEXT NOT NULL,           -- Endereço do servidor MCP
    status TEXT NOT NULL,               -- "connected" | "needs_login" | "error"
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);                                      -- Sem tokens aqui: eles ficam no cofre do sistema

CREATE TABLE IF NOT EXISTS agent_connections (
    agent_id TEXT NOT NULL,
    connection_id TEXT NOT NULL,
    PRIMARY KEY (agent_id, connection_id),
    FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE,
    FOREIGN KEY (connection_id) REFERENCES connections(id) ON DELETE CASCADE
);
```

---

## 7. Protocolo de Eventos WebSocket (Contrato Backend ↔ Frontend)

Todas as mensagens via WS usam o envelope JSON:
```json
{
  "type": "string",
  "thread_id": "string",
  "payload": {}
}
```

### Eventos do Servidor -> Cliente
* `message.created`: a mensagem salva completa, no mesmo formato do REST (mensagens do usuário, dos agentes, de ferramentas e eventos)
* `message.start`: `{ "message_id", "agent_id", "agent_slug" }`
* `message.delta`: `{ "message_id", "chunk" }` (streaming de tokens)
* `message.end`: `{ "message_id", "status", "tokens_in", "tokens_out", "cached_tokens" }`
* `tool.call`: `{ "tool_call_id", "agent_id", "tool_name", "args" }`
* `tool.result`: `{ "tool_call_id", "status", "preview" }`
* `approval.required`: `{ "id", "thread_id", "agent_id", "tool_call_id", "tool_name", "title", "details", "status", "created_at" }`, em que `details` depende da ferramenta (diff, comando)
* `approval.resolved`: o mesmo formato, com `status` igual a `approved`, `rejected` ou `expired`
* `command.error`: `{ "command", "message" }` (resposta a um comando recusado)
* `agent.error`: `{ "agent_id", "reason" }`
* `schedule.run`: `{ "task_id", "run_id", "status", "next_run_at" }`
* `connection.status`: `{ "connection_id", "app", "status" }`

### Comandos do Cliente -> Servidor
* `user.message`: `{ "content": "texto com @arquiteto..." }`
* `approval.decision`: `{ "approval_id": "...", "decision": "approved" | "rejected" }`
* `thread.stop`: `{}` (cancela o `context.Context` das goroutines ativas da thread)

---

## 8. Fluxo de Aprovação Humana (Human-in-the-Loop)

Quando um agente solicita uma ferramenta classificada como sensível (ex.: `shell_exec`, `fs_write`, `git_push`):
1. O `runner.go` cria um registro em `approval_requests` e registra um `chan ApprovalDecision` em memória indexado por `approval_id`.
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
   * Adicionar `internal/tools/git_worktree.go` para que agentes com `workspace_mode = 'worktree'` trabalhem em branches isoladas.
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
* Nunca execute comandos de shell do LLM sem passar pelo timeout configurado e pelo gate de `approval_requests` (a menos que explicitamente marcado como modo *auto-approve* pelo usuário).

---

## 11. Tarefas Agendadas

* **Onde roda:** no próprio processo Go, sem serviço externo. As tarefas só rodam com o CubeTrail aberto e o computador ligado, e a interface deve dizer isso.
* **Disparo:** uma goroutine espera o menor `next_run_at`, grava a execução em `scheduled_runs` e chama o `runner.go` normal. Os limites do `guard.go` valem igual.
* **Horários:** guardar o cron e o fuso do usuário; calcular `next_run_at` em UTC. Para interpretar o cron, usar uma biblioteca leve (ex.: `robfig/cron/v3`).
* **Horário perdido:** ao abrir o app, uma tarefa atrasada roda **uma única vez**, mesmo que tenha perdido vários horários.
* **Sem sobreposição:** se a execução anterior ainda estiver ativa ou aguardando aprovação, o novo horário é pulado.
* **Aprovação humana:** agendar **não** dispensa a aprovação. Uma ferramenta sensível deixa a execução em `waiting_approval` até o usuário responder.
* **App fechado no meio:** ao reiniciar, execuções abertas viram `interrupted` e suas aprovações pendentes viram `expired`. Nada sensível é repetido automaticamente.

---

## 12. Plugins: Apps Conectados via MCP

* **Apps iniciais:** GitHub, Google Calendar, Slack, Notion, Trello, Google Drive, Gmail, Figma, Jira e Linear, além de "Outro app" (endereço de um servidor MCP próprio). Confirmar, app por app, se existe servidor MCP oficial antes de implementar.
* **Login:** OAuth com PKCE no navegador do usuário, com retorno em `127.0.0.1` numa porta temporária e validação do `state`. Para servidores sem OAuth, aceitar um token colado pelo usuário.
* **Credenciais:** guardar somente no cofre do sistema (Keychain no macOS, Secret Service no Linux). **Nunca** gravar tokens no SQLite, em logs, em eventos WebSocket ou no contexto enviado ao LLM.
* **Permissão por agente:** um agente só enxerga e chama ferramentas das conexões listadas para ele em `agent_connections`. A checagem é feita no backend a cada chamada, não no prompt.
* **Aprovação humana:** ferramentas que enviam, alteram ou apagam algo no app externo seguem a seção 8. Ferramenta sem classificação conhecida é tratada como sensível.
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
