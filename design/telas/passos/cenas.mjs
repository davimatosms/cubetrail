// Mockups da lista de passos com o agente parado: o app real com as peças propostas por cima.
// Uso: node design/telas/do-app/gerar.mjs "" ../passos/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

/** Peças comuns às telas. Roda dentro da página. */
function ajudantes() {
  window.parada = (feitos, total) => {
    const lista = document.querySelector('section[aria-label="Steps"]');
    const botao = lista.querySelector("button");
    const texto = [...botao.childNodes].filter((no) => no.nodeType === Node.TEXT_NODE);
    texto.forEach((no) => no.remove());
    botao.append(`Stopped with ${feitos} of ${total} steps done`);
    // O passo que estava em andamento volta a parecer um passo por fazer.
    const vazio = [...lista.querySelectorAll("li")].at(-1).querySelector("svg");
    for (const passo of lista.querySelectorAll("li:not(.text-ink-muted)")) {
      passo.classList.add("text-ink-muted");
      passo.querySelector("svg").replaceWith(vazio.cloneNode(true));
    }
    const linha = document.createElement("div");
    linha.style.cssText = "display:flex;align-items:center";
    botao.replaceWith(linha);
    botao.style.flex = "1";
    linha.append(botao);
    linha.insertAdjacentHTML("beforeend", `<span class="text-ink-muted" style="padding:4px 8px"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg></span>`);
  };
}
export const SCRIPT = `(${ajudantes})();`;

const [, rota, dados] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");
const [caminhoDasFalas] = Object.keys(dados).filter((caminho) => caminho.endsWith("/messages"));
const PASSOS = [
  { text: "Read the main loop", status: "done" },
  { text: "Add the limit to guard.go", status: "done" },
  { text: "Write a test for the limit", status: "in_progress" },
  { text: "Run all the tests", status: "pending" },
];
const falas = dados[caminhoDasFalas].messages;
const resposta = { ...falas.findLast(({ role }) => role === "agent"), id: "fim", position: 99, tool_calls: undefined, content: "The limit is in guard.go. I did not write the test yet." };
const conversa = (ocupado) => ({
  ...dados,
  "/approvals": { approvals: [] },
  [caminhoDasFalas]: { ...dados[caminhoDasFalas], messages: ocupado ? falas.slice(0, -1) : [...falas.slice(0, -1), resposta] },
  "/threads": { threads: [{ id: "t-coder", agent_id: "coder", title: "Step limit of the agents", created_at: falas[0].created_at, updated_at: falas[0].created_at, busy: ocupado, todos: PASSOS, preview: "", preview_role: "agent" }] },
});

export const CENAS = [
  ["passos-1-trabalhando", rota, conversa(true)],
  ["passos-2-parado", rota, conversa(false), [["monta", "() => parada(2, 4)"]]],
  ["passos-3-dispensada", rota, conversa(false), [["monta", `() => document.querySelector('section[aria-label="Steps"]').remove()`]]],
];
