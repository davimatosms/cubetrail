import { act } from "@testing-library/react";
import type { Agent } from "../domain/agent";
import type { Approval } from "../domain/approval";
import type { Message, Thread } from "../domain/conversation";

type Handler = (body: unknown, url: URL) => unknown;

/** Resposta de erro no formato do servidor. */
export class FakeError {
  constructor(
    readonly status: number,
    readonly code: string,
    readonly message: string,
    readonly field?: string,
  ) {}
}

/** Servidor em memória: responde ao fetch e guarda o que a interface enviou. */
export class FakeServer {
  readonly requests: { route: string; body: unknown }[] = [];
  readonly commands: { type: string; thread_id: string; payload: Record<string, unknown> }[] = [];
  private readonly sockets: FakeSocket[] = [];
  private readonly handlers = new Map<string, Handler>();

  constructor() {
    this.on("GET /api/agents", { agents: [buildAgent("arquiteto", "Architect"), buildAgent("coder", "Coder")] });
    this.on("GET /api/agents/templates", {
      templates: [
        { id: "architect", name: "Architect", role: "Plans the work", group: "Development", color: "violet", accessory: "beret", instructions: "Plan." },
        { id: "coder", name: "Coder", role: "Writes the code", group: "Development", color: "blue", accessory: "headphones", instructions: "Write code." },
        { id: "reviewer", name: "Reviewer", role: "Looks for mistakes", group: "Development", color: "teal", accessory: "glasses", instructions: "Review." },
        { id: "devops", name: "DevOps", role: "Runs tests", group: "Development", color: "pink", accessory: "hardhat", instructions: "Run." },
        { id: "personal", name: "Personal agent", role: "Helps with your day", group: "Research and everyday", color: "ice", accessory: "bowtie", instructions: "Help the user." },
      ],
    });
    this.on("GET /api/threads", { threads: [] });
    this.on("GET /api/approvals", { approvals: [] });
    this.on("GET /api/permission-rules", { rules: [] });
    this.on("GET /api/onboarding", { done: true, project: { dir: "/projeto", valid: true, git: true }, ready_providers: ["ollama"], missing: [] });
    this.on("GET /api/projects", { projects: [{ id: "p1", current: true, dir: "/projeto", valid: true, git: true }] });
    this.on("GET /api/connections", { connections: [] });
    this.on("GET /api/skills", { skills: [] });
    this.on("GET /api/memory", { content: "" });
    this.on("GET /api/pages", { pages: [] });
    this.on("GET /api/phone", { host: "", phones: [], relay: { address: "", connected: false } });
    this.on("GET /api/hooks", { hooks: [], project: { file: ".cubetrail/hooks.json", status: "none", digest: "", error: "", hooks: [] } });
    this.on("GET /api/version", { version: "", newer: null, update: { stage: "", done: 0, total: 0 } });
    this.on("GET /api/claude-code", { installed: false, signed_in: false });
    this.on("GET /api/claude-code/usage", {});
    this.on("GET /api/chatgpt", { signed_in: false, plan_allowed: false, signing_in: false, usage_page: "https://chatgpt.com" });
    this.on("GET /api/ollama", { state: "ready", version: "1" });
    this.on("GET /api/ollama/models", { models: [{ name: "qwen2.5-coder:7b", size_bytes: 4_700_000_000 }] });
    this.on("GET /api/ollama/downloads", { downloads: [] });
    this.on("GET /api/providers", { providers: [{ id: "gemini", name: "Google Gemini", connected: false }] });
    let settings = {
      project_dir: "/projeto", simple_model: { provider: "", model: "" }, complex_model: { provider: "", model: "" }, reviewer_model: { provider: "", model: "" }, max_steps: 8, turn_token_budget: 20_000, tool_output_limit: 4000,
      notifications: { needs_approval: true, failure: true, schedule_done: false }, animations: true, island: true, shortcut_on: true, shortcut: "Alt+Shift+Space", onboarding_done: true,
    };
    this.on("GET /api/settings", () => settings);
    this.on("PATCH /api/settings", (changes: unknown) => (settings = { ...settings, ...(changes as object) }));
  }

  on(route: string, response: unknown): this {
    this.handlers.set(route, typeof response === "function" ? (response as Handler) : () => response);
    return this;
  }

  install(): this {
    // eslint-disable-next-line @typescript-eslint/no-this-alias -- o socket precisa do servidor que o recebeu
    const server = this;
    vi.stubGlobal("fetch", async (path: string, init: RequestInit = {}) => {
      const url = new URL(path, window.location.origin);
      const route = `${init.method ?? "GET"} ${url.pathname}`;
      if (/^GET \/api\/threads\/[^/]+\/changes$/.test(route) && !server.handlers.has(route)) return Response.json({ answers: [] });
      const body = init.body instanceof File ? init.body.name : init.body ? JSON.parse(String(init.body)) : undefined;
      if (route.split(" ")[0] !== "GET") server.requests.push({ route, body });
      const handler = server.handlers.get(route);
      const result = handler ? await handler(body, url) : new FakeError(404, "not_found", `sem resposta para ${route}`);
      if (result instanceof FakeError) {
        return new Response(JSON.stringify({ error: { code: result.code, message: result.message, field: result.field } }), { status: result.status });
      }
      // Um texto é o conteúdo de um arquivo, que chega como está.
      return new Response(typeof result === "string" ? result : result === undefined ? "" : JSON.stringify(result), { status: 200 });
    });
    vi.stubGlobal(
      "WebSocket",
      class extends FakeSocket {
        constructor() {
          super();
          this.onCommand = (text) => server.commands.push(JSON.parse(text));
          server.sockets.push(this);
        }
      },
    );
    return this;
  }

  /** Envia um evento, como o servidor faria. */
  emit(type: string, threadId: string, payload: unknown): void {
    act(() => this.sockets.at(-1)?.onmessage?.({ data: JSON.stringify({ type, thread_id: threadId, payload }) }));
  }

  disconnect(): void {
    act(() => this.sockets.at(-1)?.close());
  }
}

class FakeSocket {
  static readonly OPEN = 1;
  readyState = 0;
  onopen?: () => void;
  onclose?: () => void;
  onmessage?: (event: { data: string }) => void;
  onCommand?: (text: string) => void;

  constructor() {
    queueMicrotask(() => {
      if (this.readyState !== 0) return;
      this.readyState = 1;
      act(() => this.onopen?.());
    });
  }
  send(text: string) {
    this.onCommand?.(text);
  }
  close() {
    this.readyState = 3;
    this.onclose?.();
  }
}

export function buildAgent(id: string, name: string, changes: Partial<Agent> = {}): Agent {
  return {
    id, slug: id, name, role: `Role of ${name}`, provider: "", model: "", workspace_mode: "shared", max_steps: 8, color: "blue", accessory: "headphones",
    permissions: { read_files: "allow", write_files: "ask", run_commands: "ask" }, full_access: false, pinned: false, hidden: false, seen_at: "2026-01-02T12:00:00Z", ...changes,
  };
}

export function buildThread(id: string, agentId: string, changes: Partial<Thread> = {}): Thread {
  return { id, agent_id: agentId, project_id: "p1", title: `Conversation ${id}`, created_at: "2026-01-01T12:00:00Z", updated_at: "2026-01-01T12:00:00Z", busy: false, ...changes };
}

let position = 0;
export function buildMessage(changes: Partial<Message>): Message {
  position += 1;
  return { id: `m${position}`, position, thread_id: "t1", role: "agent", agent_id: "coder", content: "", status: "complete", created_at: "2026-01-01T12:00:00Z", ...changes };
}

export function buildApproval(changes: Partial<Approval> = {}): Approval {
  return {
    id: "a1", thread_id: "t1", agent_id: "coder", tool_call_id: "c1", tool_name: "fs_edit", title: "Change guard.go", status: "pending", can_always_allow: false, created_at: "2026-01-01T12:00:00Z",
    details: { path: "internal/guard.go", created: false, diff: { added: 1, removed: 1, truncated: false, lines: [{ kind: "removed", number: 5, text: "steps int" }, { kind: "added", number: 5, text: "maxSteps int" }] } },
    ...changes,
  };
}
