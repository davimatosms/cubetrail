// Mockups de mais de um projeto: o app real com as peças propostas por cima.
// Uso: node design/telas/do-app/gerar.mjs "" ../projetos/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

/** Peças comuns às telas. Roda dentro da página. */
function ajudantes() {
  const icone = (d, t = 18) => `<svg width="${t}" height="${t}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex:none">${d}</svg>`;
  const PASTA = '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>';
  const SETAS = '<path d="m7 15 5 5 5-5"/><path d="m7 9 5-5 5 5"/>', CERTO = '<path d="M20 6 9 17l-5-5"/>', MAIS = '<path d="M5 12h14M12 5v14"/>';
  const AVISO = '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4M12 17h.01"/>';
  const pasta = `<span class="bg-control" style="width:34px;height:34px;border-radius:10px;display:grid;place-items:center;flex:none">${icone(PASTA, 17)}</span>`;
  const nomes = (nome, detalhe, cor = "text-ink-muted") => `<span style="flex:1;min-width:0;text-align:left"><b class="font-semibold" style="display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${nome}</b><span class="text-detail ${cor}" style="display:block;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${detalhe}</span></span>`;
  const botao = (texto, tipo = "bg-control") => `<span class="${tipo} font-semibold" style="display:inline-flex;align-items:center;height:38px;padding:0 18px;border-radius:19px;white-space:nowrap">${texto}</span>`;
  window.trocador = (nome, detalhe, { avisa = false, aberto = false, cor } = {}) => {
    const lado = document.querySelector('nav[aria-label="Main"]');
    lado.insertAdjacentHTML("afterbegin", `<div style="position:relative;margin-bottom:14px"><div class="${aberto ? "bg-selected" : "bg-card"}" style="display:flex;align-items:center;gap:10px;padding:9px 10px;border-radius:14px">${pasta}${nomes(nome, detalhe, cor)}${avisa ? '<i class="bg-attention" style="width:8px;height:8px;border-radius:8px"></i>' : ""}<span class="text-ink-muted">${icone(SETAS, 16)}</span></div></div>`);
  };
  window.menu = () => {
    const linha = (nome, detalhe, { atual, cor, ponto } = {}) => `<div class="${atual ? "bg-selected" : ""}" style="display:flex;align-items:center;gap:10px;padding:9px 10px;border-radius:12px">${pasta}${nomes(nome, detalhe, cor)}${atual ? icone(CERTO, 17) : ponto ? `<i class="${ponto}" style="width:8px;height:8px;border-radius:8px;margin-right:4px"></i>` : ""}</div>`;
    document.querySelector('nav[aria-label="Main"]').firstElementChild.insertAdjacentHTML("beforeend", `<div class="bg-card border border-line" style="position:absolute;z-index:50;top:calc(100% + 8px);left:0;width:320px;padding:6px;border-radius:18px;box-shadow:0 24px 60px #000c">${linha("my-app", "~/projects/my-app", { atual: true })}${linha("landing", "1 waiting for you", { cor: "text-attention", ponto: "bg-attention" })}${linha("notes", "Reviewer is working")}${linha("old-api", "Folder not found")}<div class="border-t border-line" style="margin:6px 4px"></div><div style="display:flex;align-items:center;gap:10px;padding:10px"><span style="width:34px;display:grid;place-items:center">${icone(MAIS)}</span><span class="font-medium">Add project</span></div></div>`);
  };
  window.regra = () => {
    const alvo = [...document.querySelectorAll("button")].find((b) => /always allow/i.test(b.textContent));
    const no = [...alvo.childNodes].find((n) => n.nodeType === Node.TEXT_NODE && n.textContent.trim()) ?? alvo;
    no.textContent = "Always allow in my-app";
    const nota = [...document.querySelectorAll("p")].find((p) => p.textContent.startsWith("Always allow covers"));
    nota.textContent = "Always allow covers only this command, for this agent, in my-app. You can undo it in Settings.";
  };
  window.sumiu = () => {
    const campo = document.querySelector("textarea").closest("form") ?? document.querySelector("textarea").parentElement.parentElement;
    campo.insertAdjacentHTML("beforebegin", `<div class="bg-card border border-line" style="display:flex;align-items:center;gap:14px;padding:14px 16px;border-radius:18px;margin:0 16px 12px"><span class="text-attention">${icone(AVISO, 20)}</span><span style="flex:1"><b class="font-semibold" style="display:block">The folder old-api was moved or deleted</b><span class="text-detail text-ink-muted">Your conversations are safe. Find the folder to keep working.</span></span>${botao("Find folder", "bg-ink text-canvas")}</div>`);
    campo.style.opacity = "0.45";
  };
  window.ajustes = () => {
    const titulo = [...document.querySelectorAll("h2")].find((e) => e.innerText === "Project");
    titulo.textContent = "Projects";
    const cartao = titulo.nextElementSibling ?? titulo.parentElement.nextElementSibling;
    const linha = (nome, detalhe, acoes, borda = true) => `<div class="${borda ? "border-t border-line" : ""}" style="display:flex;align-items:center;gap:14px;padding:16px 0">${pasta}${nomes(nome, detalhe)}${acoes}</div>`;
    cartao.innerHTML = linha("my-app", "~/projects/my-app · on branch main", botao("Remove"), false) + linha("landing", "~/projects/landing · on branch redesign", botao("Remove")) + linha("notes", "~/Documents/notes · No Git", botao("Remove")) + linha("old-api", "Folder not found", `<span style="display:flex;gap:8px">${botao("Find folder")}${botao("Remove")}</span>`) + `<div class="border-t border-line" style="padding:16px 0;display:flex;align-items:center;justify-content:space-between;gap:16px"><span class="text-detail text-ink-muted">Removing a project never deletes files. Its conversations come back if you add it again.</span>${botao("Add project", "bg-ink text-canvas")}</div>`;
    const memoria = [...document.querySelectorAll("h2")].find((e) => e.innerText === "Shared memory");
    memoria.textContent = "Shared memory of my-app";
    titulo.scrollIntoView({ block: "center" });
  };
}
export const SCRIPT = `(${ajudantes})();`;

const monta = (codigo) => ["monta", `() => { ${codigo} }`];
const cena = (nome, deOnde, ...codigos) => {
  const [, rota, dados = {}, acoes = []] = DO_APP.find(([arquivo]) => arquivo === deOnde);
  return [nome, rota, dados, [...acoes.filter(([acao]) => acao !== "inteira"), ...codigos.map(monta)]];
};
export const CENAS = [
  cena("projects-1-sidebar", "01-conversation", 'trocador("my-app", "on branch main", { avisa: true })'),
  cena("projects-2-menu", "01-conversation", 'trocador("my-app", "on branch main", { aberto: true })', "menu()"),
  cena("projects-3-always-allow", "11-permission-rules-1-allow", 'trocador("my-app", "on branch main")', "regra()"),
  cena("projects-5-settings", "06-settings", 'trocador("my-app", "on branch main")', "ajustes()"),
];
// A pasta sumida precisa de uma conversa parada: usa a primeira cena, sem o pedido de aprovação.
const [, rota, dados] = CENAS[0];
CENAS.splice(3, 0, ["projects-4-folder-missing", rota, { ...dados, "/approvals": { approvals: [] } }, [monta('trocador("old-api", "Folder not found", { cor: "text-attention" })'), monta("sumiu()")]]);
