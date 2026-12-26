// Mockups do V3-01: o app real com as peças propostas por cima.
// Uso: node design/telas/do-app/gerar.mjs "" ../v3/
import { readFileSync } from "node:fs";
import { chama, evento, fala, ferramenta, ha, historia, inicio, mudanca, naoVisto, oi, passou, semTime, trabalhando, troca } from "../do-app/dados.mjs";

/** Peças comuns às telas. Roda dentro da página. */
function ajudantes() {
  const cria = (html) => Object.assign(document.createElement("template"), { innerHTML: html.trim() }).content.firstElementChild;
  const icone = "svg[viewBox='0 0 1024 1024']";
  window.estados = (mapa) => {
    for (const [id, [estado, texto]] of Object.entries(mapa)) {
      const link = [...document.querySelectorAll("nav a")].find((a) => a.querySelector(".font-semibold")?.textContent === EQUIPE[id].name);
      link.querySelector(icone).replaceWith(cria(pinguim(EQUIPE[id], estado, 38)));
      if (texto) link.querySelector(".min-w-0.flex-1.truncate").textContent = texto;
    }
  };
  window.topo = (id, estado, texto, tipo) => {
    const cabeca = document.querySelector(`header:has(> ${icone})`);
    cabeca.querySelector(icone).replaceWith(cria(`<div style="position:relative">${pinguim(EQUIPE[id], estado, 96)}${tipo ? `<div style="position:absolute;right:-12px;bottom:-8px">${trabalho(tipo, 38)}</div>` : ""}</div>`));
    if (texto) cabeca.querySelector("[role=status]").textContent = texto;
  };
  window.cria = cria;
  window.sugestoes = (lista) => `<div style="display:flex;gap:12px;justify-content:center;width:100%;max-width:780px;padding:0 24px">${lista.map(([titulo, texto]) => `<div style="flex:1;border:1px solid #333;background:#181818;border-radius:18px;padding:16px;text-align:left"><p style="font-weight:600;margin:0">${titulo}</p><p style="color:#a1a1a1;font-size:13px;line-height:19px;margin:4px 0 0">${texto}</p></div>`).join("")}</div>`;
  window.folha = (titulo, texto, conteudo) => {
    document.body.innerHTML = `<div style="height:100vh;overflow:auto"><div style="padding:44px 56px 56px;width:1440px;box-sizing:border-box"><h1 style="font-size:30px;font-weight:600;margin:0">${titulo}</h1><p style="color:#a1a1a1;font-size:15px;margin:8px 0 32px">${texto}</p>${conteudo}</div></div>`;
  };
  window.vazia = (agente, estado, objeto, titulo, texto, botao) => `<div style="display:flex;flex-direction:column;align-items:center;text-align:center;padding:40px 24px">${corpo3d(agente, estado, 190)}<h2 style="font-size:18px;font-weight:600;margin:18px 0 0">${titulo}</h2><p style="color:#a1a1a1;max-width:380px;line-height:20px;margin:6px 0 0">${texto}</p>${botao ? `<div style="margin-top:18px;background:#f2f2f2;color:#111;font-weight:600;border-radius:20px;padding:10px 20px">${botao}</div>` : ""}</div>`;
}
export const SCRIPT = `${["3d/cubetrail3d.js", "pinguim.js", "retratos.js", "ilha.js"].map((f) => readFileSync(new URL(f, import.meta.url), "utf8")).join("\n")}\n(${ajudantes})();`;

const GELO = `{ color: "ice", accessory: "none" }`;
const conversaCoder = [
  fala("t-coder", "user", "Run the tests and fix what breaks.", 3),
  ...ferramenta("t-coder", "coder", "fs_read", { path: "internal/orchestrator/runner.go" }, 2, "I will read the main loop, then run the tests."),
];

export const CENAS = [
  ["27-1-penguin-states", "/agents/coder/new-conversation", {}, [["monta", String(() => {
    const linhas = [["waiting", "Needs you", "An approval or a question is open", "Leans in and waves every 4 seconds"], ["error", "Had a problem", "The last answer failed", "Looks down, shakes its head once"], ["working", "Working", "A tool is running", "Looks at the task, sways lightly"], ["thinking", "Thinking", "The model has not answered yet", "Looks up and around"], ["done", "Just finished", "The answer has just arrived", "One hop and happy eyes, then rests"], ["idle", "Resting", "Nothing is happening", "Blinks now and then"]];
    const time = Object.values(EQUIPE);
    folha("Penguin states", "In order of priority. When two are true, the one on the left wins. Text always says the same thing.",
      `<div style="display:grid;grid-template-columns:repeat(6,1fr);gap:16px">${linhas.map(([e, nome, quando, faz], i) => `<div style="background:#0e0e0e;border-radius:20px;padding:20px 14px;display:flex;flex-direction:column;align-items:center;text-align:center">${pinguim(EQUIPE.coder, e, 180)}<div style="display:flex;gap:16px;align-items:center;margin:20px 0">${pinguim(time[i % 4], e, 76)}${pinguim(time[(i + 2) % 4], e, 38)}</div>${corpo3d(time[(i + 3) % 4], e, 190)}<h2 style="font-size:16px;font-weight:600;margin:18px 0 0;${e === "waiting" ? "color:#ff9a4a" : ""}">${nome}</h2><p style="font-size:13px;line-height:18px;margin:6px 0 0">${quando}</p><p style="color:#a1a1a1;font-size:13px;line-height:18px;margin:6px 0 0">${faz}</p></div>`).join("")}</div>`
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

  ["28-1-working", "/agents/coder/conversations/t-coder", { ...historia("t-coder", conversaCoder), ...troca("/threads", "t-coder", { busy: true, updated_at: ha(0) }) }, [["monta", String(() => {
    estados({ architect: ["done", ""], coder: ["working", "Running the tests…"], reviewer: ["idle", ""], devops: ["idle", ""] });
    topo("coder", "working", "Running the tests…", "run");
  })]]],
  ["28-2-new-conversation", "/agents/coder/new-conversation", {}, [["monta", String(() => {
    const cabeca = document.querySelector("header:has(> svg[viewBox='0 0 1024 1024'])"), area = cabeca.parentElement;
    area.innerHTML = `${corpo3d(EQUIPE.coder, "waiting", 260)}<h1 style="font-size:24px;font-weight:600;margin:4px 0 0">Hi, I'm Coder</h1><p style="color:#a1a1a1;margin:4px 0 28px">I write and change the code. What are we going to do?</p>${sugestoes([["Explain this project", "How it is organized and where to start"], ["Find and fix a bug", "Describe what goes wrong"], ["Write tests", "For a file or a function you choose"]])}`;
  })]]],
  ["29-approval", "/agents/coder/conversations/t-coder", { "/approvals": { approvals: [mudanca] }, ...historia("t-coder", [fala("t-coder", "user", "An agent must not loop forever. Limit it to 8 steps.", 6), ...ferramenta("t-coder", "coder", "fs_read", { path: "internal/orchestrator/runner.go" }, 4, "Right. I will read the main loop first."), chama("t-coder", mudanca, "The right place is guard.go, which runs before each call to the model.")]) }, [["monta", String(() => {
    estados({ coder: ["waiting", ""] });
    topo("coder", "waiting");
    const cartao = document.querySelector("section[aria-label^='Can I']");
    cartao.style.borderColor = "#ff9a4a";
    cartao.style.maxWidth = "512px";
    const [sim, nao] = cartao.querySelectorAll(".flex-wrap button"), tecla = (t, c) => `<span style="margin-left:10px;font-size:12px;font-weight:500;color:${c}">${t}</span>`;
    sim.insertAdjacentHTML("beforeend", tecla("⌘ ↩", "#555"));
    nao.insertAdjacentHTML("beforeend", tecla("⌘ ⌫", "#a1a1a1"));
    const linha = cria(`<div style="display:flex;gap:14px;align-items:flex-start;align-self:stretch">${pinguim(EQUIPE.coder, "waiting", 44)}</div>`);
    cartao.replaceWith(linha);
    linha.append(cartao);
  })]]],
  ...[["30-1-task-sent", false], ["30-2-task-done", true]].map(([nome, pronta]) => [nome, "/agents/architect/conversations/t-arq", { ...historia("t-arq", [...oi, passou, evento("Architect handed a task to DevOps", "architect"), ...(pronta ? [fala("t-arq", "agent", "All 12 tests of the login screen passed.", 0, { agent_id: "devops" })] : [])]), ...troca("/threads", "t-dev", pronta ? { ...trabalhando, busy: false, preview: "All 12 tests passed" } : trabalhando), ...naoVisto }, [["monta", `() => (${(pronta) => {
    estados({ architect: ["idle", ""], devops: pronta ? ["done", "All 12 tests passed"] : ["working", "Running the tests…"] });
    topo("architect", "idle");
    const nota = [...document.querySelectorAll("p")].find((p) => p.textContent.startsWith("Architect handed"));
    const passo = (texto, feito, atual) => `<span style="display:flex;align-items:center;gap:7px;color:${feito || atual ? "#f2f2f2" : "#a1a1a1"}"><span style="width:8px;height:8px;border-radius:4px;background:${feito ? "#5fe0b0" : atual ? "#4c8dff" : "#4a4a4a"}"></span>${texto}</span>`;
    nota.replaceWith(cria(`<section style="align-self:center;width:560px;border:1px solid #333;background:#181818;border-radius:20px;padding:18px 20px"><div style="display:flex;align-items:center;gap:14px">${pinguim(EQUIPE.architect, "idle", 48)}<svg width="96" height="20" viewBox="0 0 96 20"><path d="M4 10H84" stroke="${pronta ? "#5fe0b0" : "#4c8dff"}" stroke-width="2.5" stroke-linecap="round" stroke-dasharray="2 8"/><path d="M82 4L90 10L82 16" fill="none" stroke="${pronta ? "#5fe0b0" : "#4c8dff"}" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/></svg>${pinguim(EQUIPE.devops, pronta ? "done" : "working", 48)}<div style="flex:1"><p style="font-weight:600;margin:0">${pronta ? "DevOps finished the task" : "DevOps is on it"}</p><p style="font-size:13px;color:#a1a1a1;margin:2px 0 0">Run all the tests of the login screen</p></div></div><div style="display:flex;gap:22px;align-items:center;font-size:13px;margin-top:16px">${passo("Sent", true)}${passo("Working", pronta, !pronta)}${passo("Answered", pronta)}<span style="margin-left:auto;color:#4c8dff;font-weight:500">Open conversation</span></div></section>`));
  }})(${pronta})`]]]),

  ["31-1-camp", "/activity", { "/approvals": { approvals: [mudanca] } }, [["monta", String(() => {
    estados({ architect: ["thinking", "Thinking…"], coder: ["waiting", ""], reviewer: ["idle", ""], devops: ["working", "Running the tests…"] });
    const estado = { architect: ["thinking"], coder: ["waiting"], reviewer: ["idle"], devops: ["working", "Running the tests"] };
    const cabeca = document.querySelector("main header");
    cabeca.after(cria(`<div style="margin-bottom:28px">${campo3d(680, 264, Object.entries(EQUIPE).map(([id, a]) => ({ ...a, state: estado[id][0], text: estado[id][1] })))}</div>`));
  })]]],
  ["31-2-camp-sizes", "/activity", {}, [["monta", String(() => {
    const nomes = ["Architect", "Coder", "Reviewer", "DevOps", "Nico", "Writer", "Designer", "Research", "Support", "Planner", "Data", "Release"], cores = Object.keys(CORES), acess = ["beret", "headphones", "glasses", "hardhat", "bowtie", "none", "gradcap"], est = ["idle", "working", "idle", "thinking", "idle", "waiting", "idle", "idle", "working", "idle", "error", "done"];
    const time = (n) => Array.from({ length: n }, (_, i) => ({ name: nomes[i], color: ["violet", "blue", "teal", "pink", "ice", "lime", "red"][i % 7] ?? cores[0], accessory: acess[i % 7], state: est[i] }));
    const bloco = (titulo, html) => `<div><h2 style="font-size:15px;font-weight:600;margin:0 0 12px">${titulo}</h2>${html}</div>`;
    folha("The camp, from 1 to 12 agents", "Up to 6 agents stand in one row. More than that, in two. A click opens the conversation.",
      `<div style="display:flex;flex-direction:column;gap:32px"><div style="display:flex;gap:28px">${bloco("1 agent", campo3d(640, 250, time(1)))}${bloco("6 agents", campo3d(660, 250, time(6)))}</div>${bloco("12 agents", campo3d(1328, 500, time(12)))}</div>`);
  })], ["inteira"]]],

  ["32-1-welcome", "/welcome", { ...inicio, ...semTime }, [["monta", String(() => {
    const titulo = document.querySelector("h1"), logo = titulo.parentElement.querySelector("img, svg") ?? document.querySelector("main img, main svg");
    logo.replaceWith(cria(`<div style="margin-bottom:24px">${campo3d(576, 240, [{ name: "", text: "", color: "blue", accessory: "none", state: "waiting" }]).replace(/<a data-agente.*<\/a>/, "")}</div>`));
  })]]],
  ["32-2-first-agent-arrives", "/agents/coder/new-conversation", {}, [["monta", String(() => {
    const nico = { name: "Nico", color: "ice", accessory: "bowtie" }, cabeca = document.querySelector("header:has(> svg[viewBox='0 0 1024 1024'])"), area = cabeca.parentElement;
    const links = [...document.querySelectorAll("nav a")].filter((a) => a.querySelector("svg[viewBox='0 0 1024 1024']"));
    links.forEach((a) => a.querySelector(".font-semibold").textContent !== "Coder" && (a.closest("li") ?? a).remove());
    const meu = links.find((a) => a.isConnected);
    meu.querySelector("svg").replaceWith(cria(pinguim(nico, "done", 38)));
    meu.querySelector(".font-semibold").textContent = "Nico";
    meu.querySelector(".min-w-0.flex-1.truncate").textContent = "Helps with your day";
    meu.querySelector(".text-ink-muted.shrink-0")?.remove();
    document.querySelector("textarea").placeholder = "Message Nico";
    area.innerHTML = `${campo3d(720, 290, [{ ...nico, state: "done" }]).replace(/<a data-agente.*<\/a>/, "")}<h1 style="font-size:26px;font-weight:600;margin:26px 0 0">Nico is here</h1><p style="color:#a1a1a1;margin:4px 0 28px">Your first agent is ready. Try one of these, or ask anything.</p>${sugestoes([["Plan my day", "Tell me what you have to do"], ["Look at my project", "And tell me what it does"], ["Take a note", "I keep it for next time"]])}`;
  })]]],
  ["33-make-it-yours", "/new-agent", {}, [["clica", "Coder", "main"], ["monta", String(() => {
    const painel = document.querySelector("aside[aria-label=Appearance]");
    painel.querySelector("svg").replaceWith(cria(`<div style="margin-top:-32px">${corpo3d(EQUIPE.coder, "done", 320, 1.05)}</div>`));
    painel.querySelector("fieldset").style.marginTop = "28px";
  })], ["inteira"]]],
  ["34-empty-states", "/scheduled", {}, [["monta", `() => { const gelo = ${GELO}; folha("Empty screens", "Each one says what belongs there and how to start.", '<div style="display:grid;grid-template-columns:repeat(3,1fr);gap:16px">' + [["Scheduled", vazia(EQUIPE.devops, "idle", "", "Nothing scheduled yet", "Ask an agent to run the tests every evening, or to sum up the week.", "New task")], ["Library", vazia(EQUIPE.architect, "thinking", "", "Your shelf is empty", "Reports and files that your agents make are kept here.", "Ask for a report")], ["Plugins", vazia(gelo, "waiting", "", "No apps connected", "Connect GitHub, Notion, Slack and others, and choose who can use each one.", "Connect an app")], ["Activity", vazia(EQUIPE.coder, "working", "", "The trail starts here", "What your agents do shows up here, step by step.", "Start a conversation")], ["Search", vazia(EQUIPE.reviewer, "error", "", "Nothing found", "Try fewer words, or the name of an agent.", "")]].map(([n, c]) => '<div style="background:#0e0e0e;border-radius:20px;padding-top:18px"><p style="color:#a1a1a1;font-size:13px;margin:0 20px">' + n + '</p>' + c + '</div>').join("") + '</div>'); }`], ["inteira"]]],

  ["35-1-notch", "/agents/coder/new-conversation", {}, [["monta", String(() => {
    const cel = (t, d, h) => `<div><h2 style="font-size:15px;font-weight:600;margin:0">${t}</h2><p style="color:#a1a1a1;font-size:13px;margin:2px 0 10px">${d}</p>${h}</div>`;
    folha("Around the camera", "While an agent runs, the Mac shows it next to the camera, over any app. Nothing running, nothing there.",
      `<div style="display:grid;grid-template-columns:1fr 1fr;gap:26px 28px">${cel("Thinking", "The face on the left, what it does on the right", topoDoMac(84, ilhaFechada("thinking")))}${cel("Working", "The same signs as in the conversation", topoDoMac(84, ilhaFechada("working")))}${cel("Finished", "Stays for 6 seconds, then leaves", topoDoMac(84, ilhaFechada("done")))}${cel("Several agents", "Up to 3 faces and the count", topoDoMac(84, ilhaFechada("team")))}`
      + `${cel("Needs you", "Opens by itself. It never takes the keyboard from the app you are using", topoDoMac(250, ilhaAberta("waiting", rosto3d(EQUIPE.coder, "waiting", 76))))}${cel("With the mouse over it", "Everyone who is working. A click opens the conversation", topoDoMac(250, ilhaAberta("list")))}${cel("The answer", "The first lines, when you were in another app", topoDoMac(210, ilhaAberta("answer", rosto3d(EQUIPE.coder, "done", 76))))}${cel("Screen without a camera", "The same strip, at the top center", topoDoMac(210, ilhaFechada("working"), false))}</div>`);
  })], ["inteira"]]],
];
