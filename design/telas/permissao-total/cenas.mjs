// Mockups da permissão total por agente: o app real com as peças propostas por cima.
// Uso: node design/telas/do-app/gerar.mjs "" ../permissao-total/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

/** Peças comuns às telas. Roda dentro da página. */
function ajudantes() {
  const livre = ["Reading and changing project files", "Terminal commands in the project", "Connected apps, including sending and changing things", "Web pages and searches"];
  const pergunta = ["Commands that delete files or need an administrator", "Pushing to GitHub", "Changes outside the project", "Files with passwords or keys", "Clicking and typing in the browser", "New schedules"];
  const coluna = (titulo, itens) => `<div style="flex:1 1 0;min-width:0"><h3 class="text-detail font-medium text-ink">${titulo}</h3><ul class="text-detail text-ink-muted" style="margin-top:6px;display:flex;flex-direction:column;gap:6px">${itens.map((item) => `<li>${item}</li>`).join("")}</ul></div>`;
  window.listas = () => `<div style="display:flex;gap:24px">${coluna("No longer asks", livre)}${coluna("Still asks you", pergunta)}</div>`;
  window.aviso = `<p class="text-detail text-attention">A page or a file can try to trick the agent, and you only find out afterwards. Turn it on only for work you can undo.</p>`;
  window.permissoes = (ligada) => {
    const secao = document.querySelector('section[aria-label="Permissions"]') ?? [...document.querySelectorAll("h2")].find((e) => e.innerText === "Permissions").parentElement;
    const cartao = secao.querySelector("h2").nextElementSibling;
    if (ligada) cartao.innerHTML = "";
    const linha = document.createElement("div");
    linha.style.cssText = "display:flex;align-items:center;justify-content:space-between;gap:16px;padding:12px 0";
    linha.innerHTML = `<div><p>Full access</p><p class="text-detail text-ink-muted">${ligada ? "Works without asking you, except for the riskiest actions" : "Let this agent work without asking you each time"}</p></div><button type="button" role="switch" aria-label="Full access" aria-checked="${ligada}" class="relative h-6.5 w-11 shrink-0 rounded-full ${ligada ? "bg-success" : "bg-line"}"><span class="absolute top-0.75 size-5 rounded-full ${ligada ? "left-5.25 bg-ink-inverse" : "left-0.75 bg-ink-muted"}"></span></button>`;
    cartao.prepend(linha);
    if (!ligada) return;
    cartao.insertAdjacentHTML("beforeend", `<div style="padding:14px 0 16px">${listas()}</div>`);
    secao.querySelectorAll(":scope > p").forEach((e) => e.remove());
    secao.insertAdjacentHTML("beforeend", `<div style="margin-top:8px">${aviso}</div>`);
  };
  window.confirma = () => {
    const botao = "h-10 shrink-0 rounded-full whitespace-nowrap px-5 font-semibold";
    const janela = document.createElement("dialog");
    janela.className = "m-auto border border-line bg-panel text-ink backdrop:bg-black/70 rounded-large p-6";
    janela.style.width = "32rem";
    janela.innerHTML = `<h2 class="text-section font-semibold">Give this agent full access?</h2><div style="margin-top:16px;display:flex;flex-direction:column;gap:16px"><p class="text-ink-muted">It will work without asking you each time. Rules that never allow something still apply.</p>${listas()}${aviso}<div style="display:flex;justify-content:flex-end;gap:12px"><button class="${botao} bg-control text-ink">Cancel</button><button class="${botao} bg-ink text-ink-inverse">Give full access</button></div></div>`;
    document.body.append(janela);
    janela.showModal();
    document.activeElement?.blur();
  };
}
export const SCRIPT = `(${ajudantes})();`;

const cena = (nome) => DO_APP.find(([arquivo]) => arquivo === nome);
const [, rotaConversa, dadosConversa] = cena("01-conversation");
const [, rotaAcoes, dadosAcoes, passosAcoes] = cena("05-action-log");
const detalhes = ["clica", "Coder", "main"];

export const CENAS = [
  ["permissao-total-1-desligada", "/new-agent", {}, [detalhes, ["monta", "() => permissoes(false)"], ["inteira"]]],
  ["permissao-total-2-confirmar", "/new-agent", {}, [detalhes, ["monta", "() => { permissoes(false); confirma(); }"]]],
  ["permissao-total-3-ligada", "/new-agent", {}, [detalhes, ["monta", "() => permissoes(true)"], ["inteira"]]],
  ["permissao-total-4-conversa", rotaConversa, { ...dadosConversa, "/approvals": { approvals: [] } }, [["monta", String(() => {
    document.querySelector("main h1").parentElement.insertAdjacentHTML("beforeend", `<a class="text-detail text-attention" style="margin-top:4px">Full access is on</a>`);
  })]]],
  ["permissao-total-5-registro", rotaAcoes, dadosAcoes, [...passosAcoes, ["monta", String(() => {
    const textos = document.createTreeWalker(document.querySelector("main"), NodeFilter.SHOW_TEXT);
    let trocados = 0;
    while (textos.nextNode()) if (textos.currentNode.data.includes("Allowed by the agent's permissions")) {
      textos.currentNode.data = textos.currentNode.data.replace("Allowed by the agent's permissions", "Allowed by full access");
      trocados++;
    }
    if (!trocados) throw Error("nenhuma decisão trocada");
  })]]],
];
