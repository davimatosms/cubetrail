import "@fontsource-variable/inter";
import "./estilo.css";
import { createStillAvatar } from "@/shared/penguin3d/avatar";
import { criaCena } from "./cena";
import { GENTE, GUIA } from "./gente";
const T = document.getElementById("tela")!, N = document.getElementById("passos")!;
const fotos = Object.fromEntries(GENTE.map((g) => { const a = createStillAvatar(g, "idle", 224); a.draw(0, Infinity); const u = a.canvas.toDataURL(); a.dispose(); return [g.id, u]; }));
const cena = criaCena(GUIA);
let passo = 1, pasta = false, outras = false; const eles = new Set(["architect", "coder", "reviewer", "devops"]);
const certo = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>';
const linha = (b: string, s: string, botao = "") => `<div class="linha"><div><b>${b}</b><small>${s}</small></div>${botao}</div>`;
const TELAS: Record<number, () => string> = {
  1: () => `<section class="coluna"><h1>Welcome to CubeTrail</h1><p class="sub">A team of AI agents that works on your project with you.</p><div class="vidro">${pasta ? linha("my-app", "~/projects/my-app · on branch main", '<button class="pilula" data-faz="pasta">Change</button>') : linha("Choose your project folder", "Agents only work inside it.", '<button class="pilula clara" data-faz="pasta">Choose folder</button>')}</div><div class="acoes"><button class="grande" data-faz="2" ${pasta ? "" : "disabled"}>Continue</button><button class="volta" style="font-weight:500">Type the path</button></div><p class="nota">They ask for your approval before changing files or running commands.</p></section>`,
  2: () => `<section class="coluna"><h1>Connect your AI</h1><p class="sub">Use the plan you already pay for. One is enough to start.</p><div class="vidro">${linha("Claude Code", "<i></i>Connected, uses your Claude Pro plan")}${linha("ChatGPT", "Use your ChatGPT plan", '<button class="pilula">Sign in</button>')}${outras ? linha("API keys", "Billed by usage by each company", '<button class="pilula">Add</button>') + linha("Local models", "Run on your own computer with Ollama", '<button class="pilula">Set up</button>') : ""}</div><button class="elo" data-faz="outras" aria-expanded="${outras}">${outras ? "Fewer options" : "Other options"}</button><div class="acoes" style="margin-top:14px"><button class="grande" data-faz="3">Continue</button><button class="volta" data-faz="1">Back</button></div></section>`,
  3: () => `<section class="equipe"><h1>Meet your team</h1><p class="sub">Keep who you want. You can change names, looks and instructions later.</p><div class="cartas">${GENTE.map((g) => `<button class="carta" data-quem="${g.id}" aria-pressed="${eles.has(g.id)}"><img src="${fotos[g.id]}" alt=""><b>${g.nome}</b><span>${g.faz}</span><i class="marca">${certo}</i></button>`).join("")}</div><div class="acoes" style="margin-top:40px"><button class="volta" data-faz="2">Back</button><button class="grande" id="comeca" data-faz="4"></button></div></section>`,
  4: () => { const q = GENTE.filter((g) => eles.has(g.id)); return `<section class="app"><aside class="lado"><p>Agents</p>${q.map((g) => `<div class="agente"><img src="${fotos[g.id]}" alt=""><div><b>${g.nome}</b><small>${g.faz}</small></div></div>`).join("")}</aside><div class="painel"><h1>Your team is here</h1><p class="sub">${q[0].id === "architect" && q.length > 1 ? "Start with the Architect. It splits the work and calls the others." : `Start with the ${q[0].nome}.`}</p><div class="pedidos">${[["Explain this project", "What it does and how it is organized"], ["Find three improvements", "Small ones, with the reason for each"], ["Show me where to start", "The files that matter most"]].map(([b, s]) => `<button class="pedido" data-pede="${b}"><b>${b}</b><span>${s}</span></button>`).join("")}</div><p class="nota">These only read your project. Nothing changes.</p><div class="campo"><span>Message ${q[0].nome}</span><i>↑</i></div></div></section>`; },
};
const conta = () => { const b = document.getElementById("comeca") as HTMLButtonElement | null; if (b) { b.textContent = `Start with ${eles.size} agent${eles.size === 1 ? "" : "s"}`; b.disabled = !eles.size; } };
function mostra(anima = true) {
  document.body.dataset.passo = String(passo); T.innerHTML = TELAS[passo]();
  const s = T.firstElementChild!; if (anima) { s.classList.add("entra"); [...s.children].forEach((c, i) => (c as HTMLElement).style.setProperty("--i", String(i))); }
  N.innerHTML = [1, 2, 3].map((i) => `<i class="${i <= passo ? "sim" : ""}"></i>`).join(""); conta();
}
T.addEventListener("click", (e) => {
  const b = (e.target as HTMLElement).closest("button"); if (!b) return;
  const { faz, quem, pede } = b.dataset;
  if (quem) { eles.has(quem) ? eles.delete(quem) : eles.add(quem); b.setAttribute("aria-pressed", String(eles.has(quem))); return conta(); }
  if (pede) { const c = T.querySelector<HTMLElement>(".campo")!; c.dataset.cheio = ""; c.firstElementChild!.textContent = pede; return; }
  if (faz === "pasta") { pasta = true; return mostra(false); }
  if (faz === "outras") { outras = !outras; return mostra(false); }
  if (faz) { passo = +faz; cena.vai(passo); if (passo === 4) cena.chegam(GENTE.filter((g) => eles.has(g.id))); mostra(); }
});
mostra();
