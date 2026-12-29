// Dados fictícios das telas. O relógio fica parado para que o desenho saia sempre igual.
import { readFileSync } from "node:fs";
const catalogo = JSON.parse(readFileSync(new URL("catalogo.json", import.meta.url)));
export const AGORA = new Date(2026, 11, 22, 14, 32).getTime();
const ha = (minutos) => new Date(AGORA - minutos * 60_000).toISOString();
const DIA = 1440;

const agente = (id, nome, papel, cor, acessorio, mais = {}) => ({
  id, slug: id, name: nome, role: papel, provider: "", model: "", workspace_mode: "shared", max_steps: 8, color: cor, accessory: acessorio,
  permissions: { read_files: "allow", write_files: "ask", run_commands: "ask" }, pinned: false, hidden: false, seen_at: ha(0), ...mais,
});
const agentes = [
  agente("architect", "Architect", "Plans the solution and splits the work", "violet", "beret"),
  agente("coder", "Coder", "Writes and changes the code", "blue", "headphones"),
  agente("reviewer", "Reviewer", "Looks for mistakes before you approve", "teal", "glasses"),
  agente("devops", "DevOps", "Runs tests, builds and releases", "pink", "hardhat"),
];
const conversa = (id, dono, titulo, minutos, previa, mais = {}) => ({ id, agent_id: dono, title: titulo, created_at: ha(minutos + 9), updated_at: ha(minutos), busy: false, preview: previa, preview_role: "agent", ...mais });
const conversas = [
  conversa("t-coder", "coder", "Step limit of the agents", 2, "I can change guard.go."),
  conversa("t-arq", "architect", "Plan the login screen", 5, "Done. I split it into three steps."),
  conversa("t-dev", "devops", "Tests before the release", DIA, "All 148 tests passed"),
  conversa("t-rev", "reviewer", "Review the new code", 330, "Nothing to fix"),
];
let posicao = 0;
const fala = (conversa, papel, texto, minutos, mais = {}) => ({ id: `m${++posicao}`, position: posicao, thread_id: conversa, role: papel, content: texto, status: "complete", created_at: ha(minutos), ...mais });
const ferramenta = (conversa, dono, nome, argumentos, minutos, texto = "") => {
  const id = `c${posicao}`;
  return [fala(conversa, "agent", texto, minutos, { agent_id: dono, tool_calls: [{ id, name: nome, arguments: argumentos }] }), fala(conversa, "tool", "ok", minutos, { agent_id: dono, tool_call_id: id })];
};
const pedido = (id, conversa, dono, ferramenta, titulo, detalhes, mais = {}) => ({ id, thread_id: conversa, agent_id: dono, tool_call_id: `pede-${id}`, tool_name: ferramenta, title: titulo, status: "pending", can_always_allow: false, created_at: ha(1), details: detalhes, ...mais });
const linha = (kind, number, text) => ({ kind, number, text });
const mudanca = pedido("a1", "t-coder", "coder", "fs_edit", "Change guard.go", {
  path: "internal/orchestrator/guard.go", created: false,
  diff: { added: 8, removed: 1, truncated: false, lines: [
    linha("unchanged", 3, "// Guard keeps an agent from looping."), linha("unchanged", 4, "type Guard struct {"), linha("removed", 5, "    steps int"), linha("added", 5, "    steps    int"), linha("added", 6, "    maxSteps int"),
    linha("unchanged", 7, "}"), linha("unchanged", 8, ""), linha("added", 9, "func (g *Guard) Allow() bool {"), linha("added", 10, "    if g.steps >= g.maxSteps {"), linha("added", 11, "        return false"), linha("added", 12, "    }"), linha("added", 13, "    return true"), linha("added", 14, "}"),
  ] },
});
const chama = (conversa, { id, tool_call_id, tool_name, agent_id }, texto) => fala(conversa, "agent", texto, 1, { agent_id, tool_calls: [{ id: tool_call_id, name: tool_name, arguments: {} }] });
const uso = (total) => ({ tokens_in: total - 900, tokens_out: 900, cached_tokens: Math.round(total * 0.7), total });
const nada = { tokens_in: 0, tokens_out: 0, cached_tokens: 0, total: 0 };
const app = (nome, donos) => ({ id: nome, name: nome, url: catalogo.apps.find(({ name }) => name === nome).url, trusts_read_only: true, tools: Array.from({ length: 12 }, (_, i) => ({ name: `tool_${i}`, description: "", read_only: true })), agent_ids: donos });
const agendada = (id, dono, titulo, cron, proxima, ultima, mais = {}) => ({
  id, thread_id: `s-${id}`, agent_id: dono, title: titulo, prompt: titulo, cron, timezone: "America/Sao_Paulo", enabled: true, next_run_at: ha(-proxima), last_run: { id: `r-${id}`, scheduled_for: ha(ultima), status: "done", started_at: ha(ultima), finished_at: ha(ultima - 2) }, ...mais,
});
const fato = (id, tipo, dono, texto, minutos, status = "done") => ({ id, kind: tipo, agent_id: dono, thread_id: "t-coder", text: texto, status, at: ha(minutos) });
const acao = (position, dono, titulo, alvo, decision, minutos, mais = {}) => ({ position, at: ha(minutos), agent_id: dono, agent_name: agentes.find(({ id }) => id === dono).name, thread_id: "t-coder", owner_id: dono, tool: "shell_exec", title: titulo, target: alvo, decision, rule: "", outcome: "done", ...mais });
const regra = (id, dono, pattern, effect, kind = "", nome = "") => ({ id, agent_id: dono, app: nome, kind, pattern, effect, created_at: ha(DIA) });

export const BASE = {
  "/agents": { agents: agentes }, "/agents/templates": { templates: catalogo.templates }, "/threads": { threads: conversas }, "/approvals": { approvals: [] },
  "/permission-rules": { rules: [regra("1", "coder", "npm test", "allow"), regra("2", "architect", "docs.example.org", "allow", "site"), regra("3", "", "curl *", "deny")] },
  "/onboarding": { done: true, project: { dir: "~/projects/my-app", valid: true, git: true, branch: "main", rules_files: ["AGENTS.md"] }, ready_providers: ["claude_code"], missing: [] },
  "/connections": { connections: [app("GitHub", ["coder", "reviewer", "devops"]), app("Google Calendar", ["architect"])] }, "/connections/catalog": { apps: catalogo.apps }, "/connections/login": { state: "idle" },
  "/skills": { skills: [] }, "/memory": { content: "## Project\n\n- The site is in the web folder\n- Run npm test before every commit" }, "/phone": { host: "", phones: [], relay: { address: "", connected: false } },
  "/hooks": { hooks: [], project: { file: ".cubetrail/hooks.json", status: "none", digest: "", error: "", hooks: [] } }, "/version": { version: "0.1.12", newer: null, update: { stage: "", done: 0, total: 0 } },
  "/claude-code": { installed: true, signed_in: true, plan: "pro" }, "/chatgpt": { signed_in: true, plan_allowed: true, signing_in: false, usage_page: "https://chatgpt.com" }, "/claude-code/models": { models: [] }, "/chatgpt/models": { models: [] },
  "/claude-code/usage": { five_hours: { used_percent: 14, resets_at: ha(-192) }, week: { used_percent: 34, resets_at: ha(-DIA - 88) }, updated_at: ha(2) },
  "/ollama": { state: "not_installed" }, "/ollama/models": { models: [] }, "/ollama/downloads": { downloads: [] }, "/providers": { providers: [] },
  "/settings": { project_dir: "~/projects/my-app", simple_model: { provider: "", model: "" }, complex_model: { provider: "", model: "" }, reviewer_model: { provider: "", model: "" }, max_steps: 8, turn_token_budget: 200000, tool_output_limit: 4000, notifications: { needs_approval: true, failure: true, schedule_done: false }, animations: true, onboarding_done: true },
  "/schedules": { schedules: [agendada("1", "devops", "Run all the tests", "0 18 * * *", 208, DIA - 208), agendada("2", "reviewer", "Review the new code", "0 9 * * 1-5", 1108, 332), agendada("3", "architect", "Sum up the week", "0 8 * * 1", 8248, DIA + 392), agendada("4", "devops", "Clean old copies", "0 20 * * 0", 7528, 2 * DIA + 1112, { enabled: false, next_run_at: null })] },
  "/usage": { total: uso(14060), agents: [["coder", 8420], ["architect", 3180], ["reviewer", 2460]].map(([agent_id, n]) => ({ agent_id, ...uso(n) })), models: [{ origin: "plan", provider: "claude_code", model: "sonnet", ...uso(14060) }], origins: { local: nada, plan: uso(14060), key: nada } },
  "/activity": { next_cursor: "", activity: [fato("1", "answer", "coder", "Prepared the change in guard.go", 2), fato("2", "event", "architect", "Architect handed a task to Coder", 5), fato("3", "schedule", "reviewer", "Review the new code", 332), fato("4", "approval", "devops", "Run a command", DIA, "approved"), fato("5", "schedule", "devops", "Run all the tests", DIA + 30), fato("6", "answer", "architect", "Summed up the week", DIA + 392)] },
  "/actions": { next_before: 0, actions: [acao(6, "coder", "Read a file", "internal/orchestrator/guard.go", "permission", 3), acao(5, "coder", "Run a command", "npm test", "rule", 20, { rule: "npm test" }), acao(4, "reviewer", "Read a file", "internal/orchestrator/runner.go", "permission", 331), acao(3, "devops", "Run a command", "go test ./...", "user", DIA), acao(2, "devops", "Run a command", "curl example.com", "rule", DIA + 4, { rule: "curl *", outcome: "not_run" })] },
  "/pages": { pages: [["Weekly status", "architect", 332], ["Open bugs", "reviewer", DIA], ["Deploy checklist", "devops", 2 * DIA]].map(([title, agent_id, m], i) => ({ id: `p${i}`, title, agent_id, owner_id: agent_id, thread_id: "t-arq", updated_at: ha(m), content: `# ${title}\n\nFour tasks done, one waiting for you.\n\n## Done\n\n- Library with preview\n- Agent browser\n- Web search with sources\n- Local apps\n\n## Waiting for you\n\nChoose the date of the first public version.` })) },
  "/files": { next_before: 0, files: [["launch-report.md", "text/markdown", 4096, "architect", 2], ["launch-report.pdf", "application/pdf", 83968, "architect", 4], ["prices.html", "text/html", 12288, "coder", DIA], ["test-results.txt", "text/plain", 3072, "reviewer", DIA], ["deploy-notes.md", "text/markdown", 2048, "devops", 2 * DIA]].map(([name, media_type, size, agent_id, m], i) => ({ id: `f${i}`, name, media_type, size, agent_id, owner_id: agent_id, thread_id: "t-arq", created_at: ha(m), position: 9 - i })) },
};
const troca = (rota, id, mais) => ({ [rota]: { threads: conversas.map((c) => (c.id === id ? { ...c, ...mais } : c)) } });
const historia = (id, mensagens) => ({ [`/threads/${id}/messages`]: { messages: mensagens, has_more: false } });
const oi = [fala("t-arq", "user", "Hi", 9), fala("t-arq", "agent", "Hi! What are we going to build today?", 9, { agent_id: "architect" }), fala("t-arq", "user", "I want DevOps to run the tests of the login screen", 0)];
const passou = fala("t-arq", "agent", "Sure. DevOps can run them.\n\n@devops Run all the tests of the login screen. If one fails, say which one and why.", 0, { agent_id: "architect" });
const evento = (texto, dono) => fala("t-arq", "event", texto, 0, { agent_id: dono, linked_thread_id: "t-dev" });
const recebeu = [fala("t-dev", "agent", "Run all the tests of the login screen. If one fails, say which one and why.", 0, { agent_id: "architect", linked_thread_id: "t-arq" })];
const trabalhando = { title: "Run all the tests of the login screen", busy: true, updated_at: ha(0), task_from: "architect", preview: "Run all the tests", preview_role: "agent" };
const naoVisto = { "/agents": { agents: agentes.map((a) => (a.id === "devops" ? { ...a, seen_at: ha(DIA) } : a)) } };
const leitura = pedido("a2", "t-arq", "architect", "web_read", "Read a page", { url: "https://docs.example.org/releases" }, { can_always_allow: true });
const inicio = { "/onboarding": { ...BASE["/onboarding"], done: false } };
const semTime = { "/agents": { agents: [] }, "/threads": { threads: [] }, "/chatgpt": { ...BASE["/chatgpt"], signed_in: false } };

const equipe = { ...historia("t-arq", oi.slice(0, 2)), "/approvals": { approvals: [mudanca] }, "/agents": { agents: agentes.map((a) => (a.id === "devops" ? { ...a, pinned: true, seen_at: ha(2 * DIA) } : a.id === "reviewer" ? { ...a, hidden: true } : a)) } };

/** arquivo, endereço, o que muda nos dados, o que fazer na tela antes do desenho. */
const peca = (id, dono, ferramentaUsada, titulo, detalhes, mais) => pedido(id, `t-${{ architect: "arq", coder: "coder", devops: "dev" }[dono]}`, dono, ferramentaUsada, titulo, detalhes, mais);
/** Uma conversa parada em um pedido. */
const esperando = (aprovacao, pergunta, antes = []) => ({ "/approvals": { approvals: [aprovacao] }, ...historia(aprovacao.thread_id, [fala(aprovacao.thread_id, "user", pergunta, 3), ...antes, chama(aprovacao.thread_id, aprovacao, "")]) });
const testes = peca("r1", "devops", "shell_exec", "Run a command", { command: "npm test" }, { can_always_allow: true });
const apaga = peca("r2", "devops", "shell_exec", "Run a command", { command: "rm -rf dist" });
const plano = peca("r3", "coder", "plan_submit", "Follow this plan", { plan: "## Goal\n\nRound prices once, at the total.\n\n1. Change `total()` in cart.go\n2. Add a test with three items\n\n**Check:** `go test ./...`" });
const pergunta = peca("r4", "coder", "ask_user", "Ask a question", { question: "How should prices be rounded?", options: ["Half to even, as banks do", "Always up", "Keep the current rule"] });
const clique = peca("r5", "coder", "browser_click", "Click in the browser", { element: "button: Create account", site: "app.example.com" });
const vez = peca("r6", "coder", "browser_hand_over", "Your turn in the browser", { question: "Your turn in the browser: sign in to app.example.com", options: ["I am done"] });
const abriu = ferramenta("t-coder", "coder", "browser_open", { url: "https://app.example.com" }, 2);
const navegando = { "/threads/t-coder/browser": { url: "https://app.example.com/sign-up" } };
const habilidade = (name, description, agent_ids, origin = "") => ({ name, description, steps: "1. List the commits since the last tag.\n2. Group them by feature, fix and other.\n3. Write one line for each, for people who use the app.", origin, agent_ids });
const habilidades = { "/skills": { skills: [habilidade("release-notes", "Writes the notes of a version from the commits", ["architect", "coder", "reviewer", "devops"]), habilidade("weekly-report", "Sums up the week for the team", ["architect"]), habilidade("deploy", "Publishes the site and checks it", ["devops"], ".claude/skills")] } };
const anexo = (id, name, media_type, size) => ({ id, name, media_type, size });
/** Roda na página: um desenho no lugar da imagem que a pessoa enviaria. */
const FOTO = `(() => { const c = Object.assign(document.createElement("canvas"), { width: 440, height: 280 }), g = c.getContext("2d"); [["#24365f", 0, 0, 440, 280], ["#4c68a8", 50, 50, 340, 40], ["#6f8fd6", 50, 120, 210, 30], ["#4cb4ff", 50, 180, 150, 44]].forEach(([cor, ...r]) => { g.fillStyle = cor; g.fillRect(...r); }); return c; })()`;
const mostraFoto = `() => document.querySelectorAll('main img[alt="button.png"]').forEach((e) => (e.src = ${FOTO}.toDataURL()))`;
const escolheArquivos = `async () => { const foto = await new Promise((pronto) => ${FOTO}.toBlob(pronto)), d = new DataTransfer(); d.items.add(new File([foto], "button.png", { type: "image/png" })); d.items.add(new File(["x".repeat(12288)], "log.txt", { type: "text/plain" })); const campo = document.querySelector("input[type=file]"); campo.files = d.files; campo.dispatchEvent(new Event("change", { bubbles: true })); }`;
const arrasta = `() => { const d = new DataTransfer(); d.items.add(new File(["x"], "a.txt")); document.querySelector("main").dispatchEvent(new DragEvent("dragenter", { bubbles: true, cancelable: true, dataTransfer: d })); }`;
const enviados = historia("t-coder", [fala("t-coder", "user", "The button is off in this screenshot", 3, { attachments: [anexo("x1", "button.png", "image/png", 84000), anexo("x2", "spec.pdf", "application/pdf", 245760)] }), fala("t-coder", "agent", "The padding is wrong in Button.tsx. I can fix it.", 2, { agent_id: "coder" })]);

export const CENAS = [
  ["01-conversation", "/agents/coder/conversations/t-coder", { "/approvals": { approvals: [mudanca] }, ...historia("t-coder", [fala("t-coder", "user", "An agent must not loop forever. Limit it to 8 steps.", 6), fala("t-coder", "agent", "Right. I will read the main loop first.", 5, { agent_id: "coder" }), ...ferramenta("t-coder", "coder", "fs_read", { path: "internal/orchestrator/runner.go" }, 4), chama("t-coder", mudanca, "The right place is guard.go, which runs before each call to the model.")]) }],
  ["01-new-conversation", "/agents/coder/new-conversation"],
  ["02-plugins", "/plugins", { "/approvals": { approvals: [] } }, [["inteira"]]],
  ["03-scheduled", "/scheduled"],
  ["04-new-agent-1-template", "/new-agent"],
  ["04-new-agent-2-details", "/new-agent", {}, [["clica", "Coder", "main"], ["inteira"]]],
  ["05-activity", "/activity", { "/approvals": { approvals: [mudanca] } }],
  ["05-action-log", "/activity", {}, [["clica", "Action log"]]],
  ["06-settings", "/settings", {}, [["inteira"]]],
  ["07-welcome-1-project", "/welcome", { ...inicio, ...semTime }],
  ["07-welcome-2-ai", "/welcome", { ...inicio, ...semTime }, [["clica", "Continue"]]],
  ["07-welcome-3-first-agent", "/welcome", { ...inicio, ...semTime }, [["clica", "Continue"], ["clica", "Continue"]]],
  ["07-welcome-4-make-it-yours", "/welcome", { ...inicio, ...semTime }, [["clica", "Continue"], ["clica", "Continue"], ["clica", "Continue"], ["escreve", "input:not([type=radio])", "Nico"]]],
  ["11-permission-rules-1-allow", "/agents/devops/conversations/t-dev", esperando(testes, "Check if everything still works")],
  ["11-permission-rules-2-always-asks", "/agents/devops/conversations/t-dev", esperando(apaga, "Clean the old build")],
  ["11-permission-rules-3-settings", "/settings", {}, [["monta", `() => [...document.querySelectorAll("h2")].find((e) => e.innerText === "Permission rules").scrollIntoView()`]]],
  ["12-attachments-1-sent", "/agents/coder/conversations/t-coder", { ...enviados, "/agents/coder/vision": { model: "sonnet", images: true, pdfs: true } }, [["monta", mostraFoto], ["monta", escolheArquivos], ["espera", 500]]],
  ["12-attachments-2-no-images", "/agents/coder/new-conversation", { "/agents/coder/vision": { model: "qwen3:8b", images: false, pdfs: false } }, [["monta", escolheArquivos], ["espera", 500]]],
  ["12-attachments-3-drop", "/agents/coder/conversations/t-coder", enviados, [["monta", mostraFoto], ["monta", arrasta], ["espera", 300]]],
  ["13-search", "/agents/architect/conversations/t-arq", { ...historia("t-arq", oi.slice(0, 2)), "/search": { messages: [["t-arq", "The ", "login", " button lost its padding in the last change", 2], ["t-rev", "Tests for ", "login", " are missing the empty password case", 330], ["t-dev", "All tests of the ", "login", " screen passed", DIA]].map(([thread_id, a, b, c, m], i) => ({ position: i + 1, thread_id, role: "agent", created_at: ha(m), snippet: [{ text: a, is_match: false }, { text: b, is_match: true }, { text: c, is_match: false }] })) } }, [["clica", "Search"], ["escreve", "dialog input", "login"]]],
  ["15-plan", "/agents/coder/conversations/t-coder", { ...esperando(plano, "Fix the rounding"), ...troca("/threads", "t-coder", { plan_mode: true }) }],
  ["15-question", "/agents/coder/conversations/t-coder", esperando(pergunta, "Fix the rounding")],
  ["16-skills-1-list", "/plugins/skills", habilidades],
  ["16-skills-2-edit", "/plugins/skills", habilidades, [["clica", "release-notes"], ["espera", 400]]],
  ["17-web", "/agents/architect/conversations/t-arq", { "/approvals": { approvals: [leitura] }, ...historia("t-arq", [fala("t-arq", "user", "Which Node version should we use now?", 3), ...ferramenta("t-arq", "architect", "web_search", { query: "node.js release schedule" }, 2), chama("t-arq", leitura, "")]) }],
  ["18-browser-1-click", "/agents/coder/conversations/t-coder", { ...esperando(clique, "Check if the sign-up form works", abriu), ...navegando }],
  ["18-browser-2-your-turn", "/agents/coder/conversations/t-coder", { ...esperando(vez, "Check if the sign-up form works", abriu), ...navegando }],
  ["19-library", "/library"],
  ["20-page", "/library", {}, [["clica", "Weekly status"], ["espera", 500]]],
  ["21-team-1-list", "/agents/architect/conversations/t-arq", equipe, [["clica", "Hidden"]]],
  ["21-team-2-menu", "/agents/architect/conversations/t-arq", equipe, [["menu", "Architect"]]],
  ["26-plan-usage", "/agents/architect/conversations/t-arq", historia("t-arq", oi.slice(0, 2)), [["passa", "Activity"]]],
  ["26-thinking", "/agents/architect/conversations/t-arq", { ...historia("t-arq", oi), ...troca("/threads", "t-arq", { busy: true, updated_at: ha(0) }) }],
  ["26-task-1-handed", "/agents/architect/conversations/t-arq", { ...historia("t-arq", [...oi, passou, evento("Architect handed a task to DevOps", "architect")]), ...troca("/threads", "t-dev", trabalhando), ...naoVisto }],
  ["26-task-2-received", "/agents/devops/conversations/t-dev", { ...historia("t-dev", [...recebeu, ...ferramenta("t-dev", "devops", "fs_list", { path: "web/tests" }, 0, "On it. I will find the tests first.")]), ...troca("/threads", "t-dev", trabalhando) }],
  ["26-task-3-returned", "/agents/architect/conversations/t-arq", { ...historia("t-arq", [...oi, passou, evento("Architect handed a task to DevOps", "architect"), evento("DevOps finished the task", "devops"), fala("t-arq", "agent", "All 12 tests of the login screen passed.", 0, { agent_id: "devops" })]), ...troca("/threads", "t-dev", { ...trabalhando, busy: false, preview: "All 12 tests of the login screen passed." }), ...naoVisto }],
];
export { fala, ferramenta, historia, troca, evento, mudanca, chama, oi, passou, trabalhando, naoVisto, inicio, semTime, ha };
