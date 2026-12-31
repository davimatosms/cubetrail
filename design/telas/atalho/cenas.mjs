// Mockups do atalho global: um campo por cima de qualquer app do Mac.
// Uso: node design/telas/do-app/gerar.mjs "" ../atalho/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

/** Peças comuns às telas. Roda dentro da página. */
function ajudantes() {
  const icone = (d, t = 18) => `<svg width="${t}" height="${t}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="flex:none">${d}</svg>`;
  const MIC = '<path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><path d="M12 19v3"/>', SOBE = '<path d="m5 12 7-7 7 7"/><path d="M12 19V5"/>', BAIXO = '<path d="m6 9 6 6 6-6"/>', CERTO = '<path d="M20 6 9 17l-5-5"/>';
  const tecla = (t) => `<span class="bg-control text-ink-muted" style="display:inline-block;padding:1px 7px;border-radius:6px;font-size:12px">${t}</span>`;
  // Um editor qualquer, sem marca, só para mostrar que o campo fica por cima.
  const mesa = () => `<div style="position:fixed;inset:0;background:#22304f"></div><div style="position:fixed;left:90px;top:60px;right:90px;bottom:50px;border-radius:14px;background:#1b1e26"><div style="display:flex;gap:8px;padding:16px">${["#ff5f57", "#febc2e", "#28c840"].map((c) => `<i style="width:12px;height:12px;border-radius:12px;background:${c}"></i>`).join("")}</div><div style="display:grid;gap:15px;padding:14px 28px">${[38, 52, 30, 0, 44, 61, 57, 34, 0, 48, 40, 66, 28, 0, 52, 36, 45].map((l, i) => `<i style="display:block;height:9px;border-radius:5px;margin-left:${(i % 4) * 22}px;width:${l}%;background:#2f3543"></i>`).join("")}</div></div>`;
  window.abre = (tipo) => {
    // Copia o rosto agora: o app libera a imagem quando a tela é trocada.
    const rostoVivo = document.querySelector(".agent-avatar img, .agent-avatar canvas"), copia = document.createElement("canvas");
    copia.width = copia.height = 192;
    copia.getContext("2d").drawImage(rostoVivo, 0, 0, 192, 192);
    const foto = copia.toDataURL(), fundo = rostoVivo.closest(".agent-avatar").style.background;
    const rosto = (t) => `<img src="${foto}" width="${t}" height="${t}" style="width:${t}px;height:${t}px;border-radius:50%;flex:none;background:${fundo}">`;
    const quem = `<span class="bg-control" style="display:inline-flex;align-items:center;gap:8px;height:34px;padding:0 12px 0 5px;border-radius:17px">${rosto(24)}<b class="font-medium">Architect</b><span class="text-ink-muted" style="display:flex">${icone(BAIXO, 15)}</span></span>`;
    const pedido = "Check why the login test fails and suggest a fix";
    const dentro = tipo === "enviado"
      ? `<div style="display:flex;align-items:center;gap:14px;padding:18px 20px">${rosto(40)}<div style="flex:1;min-width:0"><b class="font-semibold" style="display:flex;align-items:center;gap:7px">${icone(CERTO, 16)}Sent to Architect</b><span class="text-detail text-ink-muted">You get a notice when it needs you or finishes</span></div><span class="bg-control font-semibold" style="padding:9px 18px;border-radius:20px">Open conversation</span></div>`
      : `<div class="${tipo ? "" : "text-ink-muted"}" style="padding:20px 22px 14px;font-size:18px;min-height:64px">${tipo ? pedido : "Ask your agents"}</div><div style="display:flex;align-items:center;gap:12px;padding:0 14px 14px">${quem}<span class="text-detail text-ink-muted">in my-app</span><span style="flex:1"></span><span class="text-ink-muted" style="display:grid;place-items:center;width:38px;height:38px">${icone(MIC)}</span><span class="bg-ink text-canvas" style="display:grid;place-items:center;width:38px;height:38px;border-radius:50%;${tipo ? "" : "opacity:.5"}">${icone(SOBE)}</span></div>`;
    document.body.innerHTML = `${mesa()}<div style="position:fixed;left:50%;top:250px;width:640px;margin-left:-320px"><div class="bg-panel border border-line text-ink" style="border-radius:24px;box-shadow:0 30px 80px #000a">${dentro}</div>${tipo === "enviado" ? "" : `<div class="text-detail" style="display:flex;justify-content:center;gap:18px;margin-top:14px;color:#c3c9dc"><span>${tecla("↩")} Send</span><span>${tecla("esc")} Close</span></div>`}</div>`;
  };
  window.ajuste = () => {
    const titulo = [...document.querySelectorAll("h2")].find((e) => /notifications/i.test(e.textContent)), secao = titulo.closest("section") ?? titulo.parentElement;
    const nova = secao.cloneNode(false);
    nova.innerHTML = `${titulo.outerHTML.replace(/Notifications/i, "Shortcut")}<div class="bg-card border border-line" style="margin-top:12px;border-radius:18px;padding:0 20px"><div style="display:flex;align-items:center;gap:16px;padding:16px 0"><div style="flex:1"><b class="font-medium" style="display:block">Ask from any app</b><span class="text-detail text-ink-muted">Opens a field over what you are doing</span></div><i style="width:44px;height:26px;border-radius:13px;background:var(--color-success);display:block;position:relative"><i style="position:absolute;right:3px;top:3px;width:20px;height:20px;border-radius:50%;background:#111"></i></i></div><div class="border-t border-line" style="display:flex;align-items:center;gap:16px;padding:16px 0"><div style="flex:1"><b class="font-medium" style="display:block">Keys</b><span class="text-detail text-ink-muted">Click Change and press the new keys</span></div><span style="display:flex;gap:6px">${["⌥", "⇧", "Space"].map((t) => `<span class="bg-control" style="padding:6px 12px;border-radius:9px">${t}</span>`).join("")}</span><span class="bg-control font-semibold" style="padding:9px 18px;border-radius:20px">Change</span></div></div>`;
    secao.before(nova);
    nova.scrollIntoView({ block: "center" });
  };
}
export const SCRIPT = `(${ajudantes})();`;

const [, rota, dados] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");
const [, ajustes, comAjustes] = DO_APP.find(([, caminho]) => caminho === "/settings");
const monta = (codigo) => ["monta", `() => { ${codigo} }`];

export const CENAS = [
  ["shortcut-1-field", rota, dados, [monta("abre()")]],
  ["shortcut-2-written", rota, dados, [monta("abre('escrito')")]],
  ["shortcut-3-sent", rota, dados, [monta("abre('enviado')")]],
  ["shortcut-4-settings", ajustes, comAjustes, [monta("ajuste()")]],
];
