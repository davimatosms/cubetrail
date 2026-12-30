// Ditado por voz (V5-21): proposta desenhada sobre a tela do app, antes do código.
// Uso: node design/telas/do-app/gerar.mjs "" ../ditado/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

const [, rota, conversa] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");
const FALADO = "Check why the login test fails on Safari and tell me what you find before you change anything";

/** Roda na página: põe o microfone e a linha de estado no campo da mensagem. */
export const SCRIPT = `
  window.ditado = ({ ouvindo = false, aviso = "", botao = "", idiomas = false }) => {
    const icone = (miolo, lado = 18) => '<svg width="' + lado + '" height="' + lado + '" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">' + miolo + '</svg>';
    const MIC = '<path d="M12 19v3"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><rect x="9" y="2" width="6" height="13" rx="3"/>';
    const ONDAS = '<path d="M4 10v4"/><path d="M8 6v12"/><path d="M12 3v18"/><path d="M16 8v8"/><path d="M20 10v4"/>';
    const form = document.querySelector("textarea").closest("form"), barra = document.querySelector("textarea").parentElement;
    const mic = document.createElement("button");
    mic.type = "button";
    mic.setAttribute("aria-label", ouvindo ? "Stop dictation" : "Dictate");
    mic.className = "grid size-9 shrink-0 place-items-center rounded-full " + (ouvindo ? "bg-control text-ink" : "text-ink-muted");
    if (ouvindo) mic.style.boxShadow = "rgb(242, 242, 242) 0px 0px 0px 1.5px";
    mic.innerHTML = icone(ouvindo ? ONDAS : MIC);
    barra.insertBefore(mic, barra.querySelector("button[type=submit]"));
    if (!ouvindo && !aviso) return;

    const linha = document.createElement("div");
    linha.setAttribute("aria-label", "Dictation");
    linha.className = "flex items-center gap-2 text-detail";
    linha.style.cssText = "padding:0 4px 10px;min-height:28px";
    linha.innerHTML = aviso
      ? '<span class="size-2 shrink-0 rounded-full bg-attention"></span><span>' + aviso + '</span>' + (botao ? '<button type="button" class="shrink-0 rounded-full border border-line" style="padding:4px 12px;margin-left:4px">' + botao + '</button>' : "")
      : '<span>Listening in</span><span style="position:relative"><button type="button" class="flex items-center gap-1 rounded-full bg-control" style="padding:4px 10px">English ' + icone('<path d="m6 9 6 6 6-6"/>', 14) + '</button></span><span class="text-ink-muted" style="margin-left:auto">Audio stays on this Mac</span>';
    form.insertBefore(linha, barra);
    if (!idiomas) return;
    const lista = document.createElement("div");
    lista.setAttribute("role", "menu");
    lista.className = "absolute z-20 rounded-card border border-line bg-card p-1.5";
    lista.style.cssText = "bottom:100%;left:0;margin-bottom:8px;width:220px";
    lista.innerHTML = ["English", "Portuguese (Brazil)"].map((nome, i) => '<button type="button" class="flex w-full items-center rounded-card" style="padding:8px 12px;justify-content:space-between;' + (i ? "" : "background:#2b2b2b") + '"><span>' + nome + '</span>' + (i ? "" : icone('<path d="M20 6 9 17l-5-5"/>', 16)) + '</button>').join("");
    linha.querySelector("button").parentElement.append(lista);
  };
`;

const mostra = (opcoes) => ["monta", `() => ditado(${JSON.stringify(opcoes)})`];
const fala = ["escreve", "textarea", FALADO];
const ESTREITA = [480, 720]; // A menor janela que o app do Mac aceita.

export const CENAS = [
  ["ditado-1-parado", rota, conversa, [mostra({})]],
  ["ditado-2-ouvindo", rota, conversa, [mostra({ ouvindo: true })]],
  ["ditado-3-texto-ao-vivo", rota, conversa, [fala, mostra({ ouvindo: true })]],
  ["ditado-4-idioma", rota, conversa, [fala, mostra({ ouvindo: true, idiomas: true })]],
  ["ditado-5-sem-permissao", rota, conversa, [mostra({ aviso: "CubeTrail can't use the microphone.", botao: "Open System Settings" })]],
  ["ditado-6-sem-microfone", rota, conversa, [mostra({ aviso: "No microphone found. Connect one and try again." })]],
  ["ditado-7-idioma-indisponivel", rota, conversa, [mostra({ aviso: "This Mac can't recognize Portuguese offline, so dictation stays off.", botao: "Use English" })]],
  ["ditado-8-estreita", rota, conversa, [fala, mostra({ ouvindo: true })], ESTREITA],
  ["ditado-9-estreita-sem-permissao", rota, conversa, [mostra({ aviso: "CubeTrail can't use the microphone.", botao: "Open System Settings" })], ESTREITA],
];
