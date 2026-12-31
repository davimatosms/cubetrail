// Mockups de desfazer mudanças nos arquivos: o app real com as peças propostas por cima.
// Uso: node design/telas/do-app/gerar.mjs "" ../desfazer/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

/** Peças comuns às telas. Roda dentro da página. */
function ajudantes() {
  const icone = (d, t = 15) => `<svg width="${t}" height="${t}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex:none">${d}</svg>`;
  const VOLTA = '<path d="M9 14 4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11"/>', CERTO = '<path d="M20 6 9 17l-5-5"/>';
  const botao = (texto, tipo) => `<span class="${tipo} font-semibold" style="display:inline-flex;align-items:center;height:40px;padding:0 20px;border-radius:20px">${texto}</span>`;
  const passos = () => [...document.querySelectorAll("summary")].findLast((e) => /steps?/.test(e.textContent)).parentElement;
  window.linha = (feito) => {
    const lista = passos();
    lista.insertAdjacentHTML("afterend", feito
      ? `<div class="text-detail text-ink-muted" style="display:flex;align-items:center;gap:6px;margin-left:16px">${icone(CERTO)}2 files are back to how they were · 1 kept</div>`
      : `<div class="text-detail text-ink-muted" style="display:flex;align-items:center;gap:12px;margin-left:16px"><span>3 files changed</span><span class="bg-control text-ink font-medium" style="display:inline-flex;align-items:center;gap:6px;height:28px;padding:0 12px;border-radius:14px">${icone(VOLTA, 14)}Undo</span></div>`);
    lista.parentElement.scrollIntoView({ block: "end" });
  };
  window.janela = () => {
    const arquivo = (nome, efeito, cor = "text-ink-muted") => `<div class="border-t border-line" style="padding:12px 0"><b class="font-medium" style="display:block">${nome}</b><span class="text-detail ${cor}">${efeito}</span></div>`;
    document.body.insertAdjacentHTML("beforeend", `<div style="position:fixed;inset:0;z-index:90;background:#000a;display:grid;place-items:center"><div class="bg-card border border-line" style="width:480px;padding:24px;border-radius:24px"><h2 class="text-section font-semibold">Undo the changes of this answer?</h2><p class="text-ink-muted" style="margin:6px 0 16px">The files go back to how they were before it.</p>${arquivo("internal/loop/guard.go", "Goes back to the previous text")}${arquivo("internal/loop/guard_test.go", "New file, will be deleted")}${arquivo("README.md", "Changed again after this answer. It stays as it is", "text-attention")}<p class="border-t border-line text-detail text-ink-muted" style="padding-top:12px">What commands changed does not go back.</p><div style="display:flex;justify-content:flex-end;gap:12px;margin-top:20px">${botao("Cancel", "bg-control")}${botao("Undo 2 files", "bg-ink text-canvas")}</div></div></div>`);
  };
}
export const SCRIPT = `(${ajudantes})();`;

const [, rota, dados] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");
const [caminho] = Object.keys(dados).filter((chave) => chave.endsWith("/messages"));
const falas = dados[caminho].messages;
const resposta = { ...falas.findLast(({ role }) => role === "agent"), id: "fim", position: 99, tool_calls: undefined, content: "Done. The loop now stops at the step limit, and there is a test for it. I also added a line to the README." };
const parada = {
  ...dados,
  "/approvals": { approvals: [] },
  [caminho]: { ...dados[caminho], messages: [...falas, resposta] },
  "/threads": { threads: [{ id: "t-coder", agent_id: "coder", title: "Step limit of the agents", created_at: falas[0].created_at, updated_at: falas[0].created_at, busy: false, todos: null, preview: "", preview_role: "agent" }] },
};
const monta = (codigo) => ["monta", `() => { ${codigo} }`];

export const CENAS = [
  ["undo-1-answer", rota, parada, [monta("linha()")]],
  ["undo-2-confirm", rota, parada, [monta("linha()"), monta("janela()")]],
  ["undo-3-done", rota, parada, [monta("linha(true)")]],
];
