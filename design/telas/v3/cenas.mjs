// Mockups do V3-01: o app real com as peças propostas por cima.
// Uso: node design/telas/do-app/gerar.mjs "" ../v3/
import { execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { BASE, chama, evento, fala, ferramenta, ha, historia, inicio, mudanca, naoVisto, oi, passou, semTime, trabalhando, troca } from "../do-app/dados.mjs";

/** Peças comuns às telas. Roda dentro da página. */
function ajudantes() {
  window.folha = (titulo, texto, conteudo) => {
    document.body.innerHTML = `<div style="height:100vh;overflow:auto"><div style="padding:44px 56px 56px;width:1440px;box-sizing:border-box"><h1 style="font-size:30px;font-weight:600;margin:0">${titulo}</h1><p style="color:#a1a1a1;font-size:15px;margin:8px 0 32px">${texto}</p>${conteudo}</div></div>`;
  };
}
/** O avatar que o app usa, para as folhas montadas mostrarem o mesmo rosto. */
const WEB = import.meta.dirname + "/../../../web", AVATAR = mkdtempSync(tmpdir() + "/avatar-") + "/avatar.js";
execFileSync(WEB + "/node_modules/.bin/rolldown", [WEB + "/src/shared/penguin3d/avatar.ts", "--file", AVATAR, "--format", "iife", "--name", "AvatarDoApp"], { cwd: WEB, stdio: ["ignore", "ignore", "inherit"] });

export const SCRIPT = `${readFileSync(AVATAR, "utf8")}\n${["3d/cubetrail3d.js", "pinguim.js", "retratos.js", "ilha.js"].map((f) => readFileSync(new URL(f, import.meta.url), "utf8")).join("\n")}\n(${ajudantes})();`;

/** Uma ferramenta em uso, como o servidor avisa. */
const usa = (thread_id, tool_name) => ({ type: "tool.call", thread_id, payload: { tool_call_id: "agora", tool_name } });
const nico = { ...BASE["/agents"].agents[0], id: "nico", slug: "nico", name: "Nico", role: "Helps with your day: notes, plans and questions", color: "ice", accessory: "bowtie" };
const conversaCoder = [
  fala("t-coder", "user", "Run the tests and fix what breaks.", 3),
  ...ferramenta("t-coder", "coder", "fs_read", { path: "internal/orchestrator/runner.go" }, 2, "I will read the main loop, then run the tests."),
];

export const CENAS = [
  ["14-penguins", "/agents/coder/new-conversation", {}, [["monta", String(() => {
    const time = [["Personal agent", { color: "ice", accessory: "bowtie" }], ...Object.values(EQUIPE).map((agente) => [agente.name, agente])];
    folha("Penguins", "The ones each template starts with. Color and accessory can change at any time.",
      `<div style="display:grid;grid-template-columns:repeat(5,1fr);gap:16px">${time.map(([nome, agente]) => `<div style="background:#0e0e0e;border-radius:20px;padding:26px 14px;display:flex;flex-direction:column;align-items:center">${corpo3d(agente, "idle", 230)}<h2 style="font-size:18px;font-weight:600;margin:18px 0 16px">${nome}</h2><div style="display:flex;gap:16px;align-items:center">${avatar(agente, "idle", 76)}${avatar(agente, "idle", 38)}</div></div>`).join("")}</div>`);
  })], ["inteira"]]],
  ["27-1-penguin-states", "/agents/coder/new-conversation", {}, [["monta", String(() => {
    const linhas = [["waiting", "Needs you", "An approval or a question is open", "Leans in and waves every 4 seconds"], ["error", "Had a problem", "The last answer failed", "Looks down, shakes its head once"], ["working", "Working", "A tool is running", "Looks at the task, sways lightly"], ["thinking", "Thinking", "The model has not answered yet", "Looks up and around"], ["done", "Just finished", "The answer has just arrived", "One hop and happy eyes, then rests"], ["idle", "Resting", "Nothing is happening", "Blinks now and then"]];
    const time = Object.values(EQUIPE);
    folha("Penguin states", "In order of priority. When two are true, the one on the left wins. Text always says the same thing.",
      `<div style="display:grid;grid-template-columns:repeat(6,1fr);gap:16px">${linhas.map(([e, nome, quando, faz], i) => `<div style="background:#0e0e0e;border-radius:20px;padding:20px 14px;display:flex;flex-direction:column;align-items:center;text-align:center">${avatar(EQUIPE.coder, e, 180)}<div style="display:flex;gap:16px;align-items:center;margin:20px 0">${avatar(time[i % 4], e, 76)}${avatar(time[(i + 2) % 4], e, 38)}</div>${corpo3d(time[(i + 3) % 4], e, 190)}<h2 style="font-size:16px;font-weight:600;margin:18px 0 0;${e === "waiting" ? "color:#ff9a4a" : ""}">${nome}</h2><p style="font-size:13px;line-height:18px;margin:6px 0 0">${quando}</p><p style="color:#a1a1a1;font-size:13px;line-height:18px;margin:6px 0 0">${faz}</p></div>`).join("")}</div>`
      + `<h2 style="font-size:18px;font-weight:600;margin:36px 0 14px">What it is doing</h2><div style="display:flex;gap:40px">${[["read", "Reading files"], ["write", "Writing files"], ["run", "Running a command"], ["web", "Browsing"]].map(([t, n]) => `<div style="display:flex;gap:14px;align-items:center">${trabalho(t, 44)}<span>${n}</span></div>`).join("")}</div>`
      + `<h2 style="font-size:18px;font-weight:600;margin:36px 0 14px">Every color and accessory</h2><div style="display:flex;gap:0;align-items:flex-end">${Object.keys(CORES).map((color, i) => corpo3d({ color, accessory: ["gradcap", "beret", "headphones", "glasses", "hardhat", "bowtie", "none"][i] }, "idle", 186)).join("")}</div>`);
  })], ["inteira"]]],

  ["27-2-motion-and-base", "/agents/coder/new-conversation", {}, [["monta", String(() => {
    const linha = (celulas) => `<div style="display:grid;grid-template-columns:260px 150px 1fr;gap:20px;padding:13px 0;border-top:1px solid #333">${celulas.map((c, i) => `<span style="${i ? "color:#a1a1a1" : "font-weight:600"}">${c}</span>`).join("")}</div>`;
    folha("Motion and visual base", "Motion answers to something real. Only position and opacity move. Everything stops with Reduce Motion or a hidden window.",
      `<div style="display:grid;grid-template-columns:1fr 1fr;gap:56px"><div><h2 style="font-size:18px;font-weight:600;margin:0 0 14px">Motion</h2>${[["Press", "80 ms", "Buttons shrink to 98%"], ["Hover and focus", "120 ms", "Color only"], ["New message", "180 ms", "Rises 8 px and fades in. History opens still"], ["Menu", "140 ms", "Grows from the button that opened it"], ["Dialog", "180 ms", "Rises 12 px. The background darkens"], ["Side panel", "220 ms", "Slides in from the right, 24 px"], ["Approval arrives", "240 ms", "Rises, and its border glows orange once"], ["Penguin changes state", "200 ms", "Head and eyes move to the new pose"], ["Penguin loops", "3 to 6 s", "Only one large movement on the screen"]].map(linha).join("")}</div>`
      + `<div><h2 style="font-size:18px;font-weight:600;margin:0 0 14px">Text</h2>${[["Page title", 26, 600], ["Section title", 18, 600], ["Card title", 15, 600], ["Text", 14, 400], ["Detail", 13, 400], ["Time and label", 12, 400]].map(([n, t, p]) => `<div style="display:flex;justify-content:space-between;align-items:baseline;border-top:1px solid #333;padding:9px 0"><span style="font-size:${t}px;font-weight:${p}">${n}</span><span style="color:#a1a1a1">${t} px</span></div>`).join("")}`
      + `<h2 style="font-size:18px;font-weight:600;margin:28px 0 14px">Corners</h2><div style="display:flex;gap:18px">${[["Field", 12], ["Card", 18], ["Bubble and panel", 20], ["Button", 24]].map(([n, r]) => `<div style="width:120px"><div style="height:56px;background:#1f1f1f;border:1px solid #333;border-radius:${r}px"></div><p style="font-size:13px;margin:8px 0 0">${n}</p><p style="color:#a1a1a1;font-size:13px;margin:0">${r} px</p></div>`).join("")}</div>`
      + `<h2 style="font-size:18px;font-weight:600;margin:28px 0 14px">Button</h2><div style="display:flex;gap:18px">${[["Rest", "#f2f2f2", ""], ["Hover", "#ffffff", ""], ["Press", "#d8d8d8", "width:114px"], ["Focus", "#f2f2f2", "box-shadow:none;border:2px solid #4c8dff"], ["Off", "#6f6f6f", ""]].map(([n, c, m]) => `<div style="background:${c};color:#111;font-weight:600;border-radius:20px;padding:10px 0;width:118px;text-align:center;${m}">${n}</div>`).join("")}</div></div></div>`);
  })], ["inteira"]]],

  // Daqui em diante é o app como ele está. Só as folhas 27, 31-2 e 35 são montadas.
  ["28-1-working", "/agents/coder/conversations/t-coder", { ...historia("t-coder", conversaCoder), ...troca("/threads", "t-coder", { busy: true, updated_at: ha(0) }), eventos: [usa("t-coder", "shell_exec")] }],
  ["28-2-new-conversation", "/agents/coder/new-conversation"],
  ["29-approval", "/agents/coder/conversations/t-coder", { "/approvals": { approvals: [mudanca] }, ...historia("t-coder", [fala("t-coder", "user", "An agent must not loop forever. Limit it to 8 steps.", 6), ...ferramenta("t-coder", "coder", "fs_read", { path: "internal/orchestrator/runner.go" }, 4, "Right. I will read the main loop first."), chama("t-coder", mudanca, "The right place is guard.go, which runs before each call to the model.")]) }],
  ...[["30-1-task-sent", false], ["30-2-task-done", true]].map(([nome, pronta]) => [nome, "/agents/architect/conversations/t-arq", {
    ...historia("t-arq", [...oi, passou, { ...evento("Architect handed a task to DevOps", "architect"), linked_thread_id: "t-dev" }, ...(pronta ? [{ ...evento("DevOps finished the task", "devops"), linked_thread_id: "t-dev" }, fala("t-arq", "agent", "All 12 tests of the login screen passed.", 0, { agent_id: "devops" })] : [])]),
    ...troca("/threads", "t-dev", pronta ? { ...trabalhando, busy: false, preview: "All 12 tests passed" } : trabalhando), ...naoVisto, eventos: pronta ? [] : [usa("t-dev", "shell_exec")],
  }]),

  ["31-1-camp", "/activity", { "/approvals": { approvals: [mudanca] }, ...troca("/threads", "t-dev", { busy: true, updated_at: ha(0) }), eventos: [usa("t-dev", "shell_exec")] }],

  ["31-2-camp-sizes", "/activity", {}, [["monta", String(() => {
    const nomes = ["Architect", "Coder", "Reviewer", "DevOps", "Nico", "Writer", "Designer", "Research", "Support", "Planner", "Data", "Release"], cores = Object.keys(CORES), acess = ["beret", "headphones", "glasses", "hardhat", "bowtie", "none", "gradcap"], est = ["idle", "working", "idle", "thinking", "idle", "waiting", "idle", "idle", "working", "idle", "error", "done"];
    const time = (n) => Array.from({ length: n }, (_, i) => ({ name: nomes[i], color: ["violet", "blue", "teal", "pink", "ice", "lime", "red"][i % 7] ?? cores[0], accessory: acess[i % 7], state: est[i] }));
    const bloco = (titulo, html) => `<div><h2 style="font-size:15px;font-weight:600;margin:0 0 12px">${titulo}</h2>${html}</div>`;
    folha("The camp, from 1 to 12 agents", "Up to 6 agents stand in one row. More than that, in two. A click opens the conversation.",
      `<div style="display:flex;flex-direction:column;gap:32px"><div style="display:flex;gap:28px">${bloco("1 agent", campo3d(640, 250, time(1)))}${bloco("6 agents", campo3d(660, 250, time(6)))}</div>${bloco("12 agents", campo3d(1328, 500, time(12)))}</div>`);
  })], ["inteira"]]],

  ["32-1-welcome", "/welcome", { ...inicio, ...semTime }],
  // O estado da rota é o que o primeiro uso deixa ao criar o agente.
  ["32-2-first-agent-arrives", "/agents/nico/new-conversation", { "/agents": { agents: [nico] }, "/threads": { threads: [] } }, [["monta", `() => { history.pushState({ usr: { isFirstAgent: true }, key: "chegada", idx: 1 }, ""); dispatchEvent(new PopStateEvent("popstate", { state: history.state })); }`], ["espera", 1500]]],
  ["33-make-it-yours", "/new-agent", {}, [["clica", "Coder", "main"], ["inteira"]]],
  ["34-1-scheduled", "/scheduled", { "/schedules": { schedules: [] } }],
  ["34-2-library", "/library", { "/files": { files: [], next_before: 0 }, "/pages": { pages: [] } }],
  ["34-3-plugins", "/plugins", { "/connections": { connections: [] } }],
  ["34-4-activity", "/activity", { "/activity": { activity: [], next_cursor: "" } }],
  ["34-5-search", "/agents/coder/new-conversation", { "/search": { messages: [] } }, [["clica", "Search"], ["escreve", "dialog input", "invoice"]]],

  ["35-1-notch", "/agents/coder/new-conversation", {}, [["monta", String(() => {
    const cel = (t, d, h) => `<div><h2 style="font-size:15px;font-weight:600;margin:0">${t}</h2><p style="color:#a1a1a1;font-size:13px;margin:2px 0 10px">${d}</p>${h}</div>`;
    folha("Around the camera", "While an agent runs, the Mac shows it next to the camera, over any app. Nothing running, nothing there.",
      `<div style="display:grid;grid-template-columns:1fr 1fr;gap:26px 28px">${cel("Thinking", "The face on the left, what it does on the right", topoDoMac(84, ilhaFechada("thinking")))}${cel("Working", "The same signs as in the conversation", topoDoMac(84, ilhaFechada("working")))}${cel("Finished", "With CubeTrail in front. Stays for 6 seconds", topoDoMac(84, ilhaFechada("done")))}${cel("Several agents", "Up to 3 faces and the count", topoDoMac(84, ilhaFechada("team")))}`
      + `${cel("Needs you", "Opens by itself. It never takes the keyboard from the app you are using", topoDoMac(250, ilhaAberta("waiting", avatar(EQUIPE.coder, "waiting", 76))))}${cel("Kept for later", "Taking the mouse away puts the request back in the strip", topoDoMac(250, ilhaFechada("kept")))}${cel("Too long to answer here", "Plans, questions and long commands only open", topoDoMac(250, ilhaAberta("long", avatar(EQUIPE.architect, "waiting", 76))))}${cel("With the mouse over it", "Everyone who is working. A click opens the conversation", topoDoMac(250, ilhaAberta("list")))}${cel("The answer", "The first lines, when you were in another app", topoDoMac(210, ilhaAberta("answer", avatar(EQUIPE.coder, "done", 76))))}${cel("Screen without a camera", "The same strip, at the top center", topoDoMac(210, ilhaFechada("working"), false))}</div>`);
  })], ["inteira"]]],
];
