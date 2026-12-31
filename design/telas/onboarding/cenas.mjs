// Mockups do onboarding em três telas: o app real com as peças propostas por cima.
// Uso: node design/telas/do-app/gerar.mjs "" ../onboarding/
import { BASE, CENAS as DO_APP, inicio, semTime } from "../do-app/dados.mjs";

/** Peças comuns às telas. Roda dentro da página. */
function ajudantes() {
  const troca = (elemento, texto) => (elemento.textContent = texto);
  window.pontos = (atual) => {
    const lista = document.querySelector('ol[aria-label="Steps"]');
    lista.lastElementChild.remove();
    [...lista.children].forEach((ponto, i) => (ponto.className = `h-2 rounded-full ${i === atual ? "w-7 bg-ink" : "w-2 bg-line"}`));
  };
  const titulo = (nome, texto) => {
    const h1 = document.querySelector("h1");
    troca(h1, nome);
    troca(h1.nextElementSibling, texto);
  };
  window.boasVindas = (temPasta) => {
    pontos(0);
    titulo("Welcome to CubeTrail", "A team of AI agents that works on your project with you.");
    const cartao = [...document.querySelectorAll("main div")].find((d) => d.className.includes("rounded-panel border border-line bg-card px-5"));
    const pasta = cartao.querySelector("svg").parentElement.outerHTML;
    const botao = (texto, tipo) => `<span class="${tipo}" style="display:inline-flex;align-items:center;height:40px;padding:0 20px;border-radius:20px;font-weight:600;white-space:nowrap">${texto}</span>`;
    cartao.innerHTML = `<div style="display:flex;align-items:center;gap:16px;padding:16px 0">${pasta}<div style="flex:1;min-width:0"><p class="font-medium">${temPasta ? "my-app" : "Choose your project folder"}</p><p class="text-detail text-ink-muted" style="margin-top:2px">${temPasta ? "~/projects/my-app · Git, on branch main" : "Agents only work inside it."}</p></div>${temPasta ? botao("Change", "bg-bubble") : botao("Choose folder", "bg-ink text-canvas")}</div>`;
    const continuar = [...document.querySelectorAll("main button")].at(-1);
    if (!temPasta) continuar.style.opacity = "0.45";
    cartao.insertAdjacentHTML("afterend", `<p class="text-detail text-ink-muted" style="margin-top:14px;text-align:center;text-decoration:underline;text-underline-offset:3px">Type the path instead</p>`);
  };
  window.ia = (aberta) => {
    pontos(1);
    titulo("Connect your AI", "Use the plan you already pay for. One is enough to start.");
    const guia = document.querySelector("h1").parentElement.previousElementSibling;
    guia.style.position = "relative";
    guia.insertAdjacentHTML("afterbegin", '<svg width="190" height="26" viewBox="0 0 190 26" style="position:absolute;bottom:10px;left:calc(50% - 95px)"><ellipse cx="95" cy="13" rx="95" ry="13" fill="#1d2140"/></svg>');
    guia.lastElementChild.style.position = "relative";
    const lista = document.querySelector("main .flex.flex-col.gap-3");
    const [, , chaves, locais] = lista.children;
    const seta = `<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="${aberta ? "m6 15 6-6 6 6" : "m6 9 6 6 6-6"}"/></svg>`;
    chaves.insertAdjacentHTML("beforebegin", `<div class="text-ink-muted" style="display:flex;justify-content:center;align-items:center;gap:6px;padding:10px 0"><span>Other options</span>${seta}</div>`);
    if (!aberta) [chaves, locais].forEach((linha) => linha.remove());
  };
  window.equipe = (marcados) => {
    pontos(2);
    titulo("Meet your team", "Keep who you want. You can change names, looks and instructions later.");
    document.querySelector("h1").parentElement.previousElementSibling.remove();
    const grade = document.querySelector("main .grid");
    grade.lastElementChild.remove();
    grade.append(grade.firstElementChild); // o agente pessoal fica por último
    grade.style.cssText = "grid-template-columns:repeat(5,1fr);gap:14px";
    [...grade.children].forEach((cartao, i) => {
      const sim = marcados.includes(i);
      cartao.style.cssText = `position:relative;padding:28px 14px 22px;border-color:${sim ? "var(--color-ink)" : "var(--color-line)"}`;
      if (!sim) [...cartao.children].forEach((filho) => (filho.style.opacity = "0.5"));
      cartao.insertAdjacentHTML("beforeend", `<span style="position:absolute;top:12px;right:12px;width:22px;height:22px;border-radius:11px;display:flex;align-items:center;justify-content:center" class="${sim ? "bg-ink text-canvas" : "border border-line"}">${sim ? '<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>' : ""}</span>`);
    });
    const botoes = [...document.querySelectorAll("main button")];
    troca(botoes.at(-1), marcados.length === 1 ? "Start with 1 agent" : `Start with ${marcados.length} agents`);
  };
  window.chegada = () => {
    const h1 = document.querySelector("h1");
    troca(h1, "Your team is here");
    troca(h1.nextElementSibling, "Start with the Architect. It splits the work and calls the others.");
    const pedidos = [["Explain this project", "What it does and how it is organized"], ["Find three improvements", "Small ones, with the reason for each"], ["Show me where to start", "The files that matter most"]];
    document.querySelectorAll('ul[aria-label="Suggestions"] button').forEach((botao, i) => {
      troca(botao.children[0], pedidos[i][0]);
      troca(botao.children[1], pedidos[i][1]);
    });
    document.querySelector('ul[aria-label="Suggestions"]').insertAdjacentHTML("afterend", '<p class="text-detail text-ink-muted" style="margin-top:16px">These only read your project. Nothing changes.</p>');
  };
}
export const SCRIPT = `(${ajudantes})();`;

const dados = { ...inicio, ...semTime }, continuar = ["clica", "Continue"];
const monta = (codigo) => ["monta", `() => { ${codigo} }`];
const [, , chegada, acoes = []] = DO_APP.find(([arquivo]) => arquivo === "01-new-conversation");
export const CENAS = [
  ["onboarding-1-welcome", "/welcome", dados, [monta("boasVindas(false)")]],
  ["onboarding-1-welcome-folder", "/welcome", dados, [monta("boasVindas(true)")]],
  ["onboarding-2-ai", "/welcome", dados, [continuar, monta("ia(false)")]],
  ["onboarding-2-ai-other", "/welcome", dados, [continuar, monta("ia(true)")]],
  ["onboarding-3-team", "/welcome", dados, [continuar, continuar, monta("equipe([0, 1, 2, 3])")]],
  ["onboarding-3-team-fewer", "/welcome", dados, [continuar, continuar, monta("equipe([0, 1])")]],
  ["onboarding-4-first-conversation", "/agents/architect/new-conversation", { ...chegada, "/agents": { agents: BASE["/agents"].agents.filter(({ id }) => ["architect", "coder", "reviewer", "devops"].includes(id)) }, "/threads": { threads: [] } }, [...acoes, monta(`{ history.replaceState({ usr: { isFirstAgent: true }, key: "a", idx: 0 }, ""); dispatchEvent(new PopStateEvent("popstate", { state: history.state })); }`), ["espera", 3500], monta("chegada()")]],
];
