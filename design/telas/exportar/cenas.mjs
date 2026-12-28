// Exportar o contexto pelo app (V5-11), desenhado a partir do app.
// Uso: node design/telas/do-app/gerar.mjs "" ../exportar/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

const [, rota, conversa] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");

const TEXTO = `# Handoff

- Format: handoff/1
- From: CubeTrail 0.1.11
- Date: 2026-12-22

## Goal
Stop an agent that repeats the same step without progress.

## State
The limit works in guard.go. The settings screen is half done.

## Decisions
- Eight steps by default. Longer tasks ask before they go on.

## Next steps
1. Finish the field in the settings screen.`;

/** Roda na página: peças com as mesmas classes do app. */
export const SCRIPT = `
  const TEXTO = ${JSON.stringify(TEXTO)};
  const BOTAO = "h-10 shrink-0 rounded-full whitespace-nowrap px-5 font-semibold ";
  const CHEIO = BOTAO + "bg-ink text-ink-inverse", CINZA = BOTAO + "bg-control text-ink";
  const item = (texto) => [...document.querySelectorAll("[role=menuitem]")].find((e) => e.innerText.trim() === texto);
  window.abreMenu = () => document.querySelector('button[aria-label="Conversations"]').click();
  window.poeItem = () => {
    const rename = item("Rename this conversation"), novo = rename.cloneNode(true);
    novo.lastChild.data = " Export context";
    novo.querySelector("svg").innerHTML = '<path d="M12 3v12"/><path d="m17 8-5-5-5 5"/><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/>';
    rename.after(novo);
  };
  window.abreJanela = () => item("Rename this conversation").click();
  window.janela = (titulo, corpo) => {
    const dialogo = document.querySelector("dialog[open]");
    dialogo.querySelector("h2").textContent = titulo;
    dialogo.lastElementChild.innerHTML = corpo;
    const campo = dialogo.querySelector("textarea");
    if (campo) campo.value = TEXTO;
    document.activeElement?.blur();
  };
  const botoes = (...lista) => '<div class="flex flex-wrap justify-end gap-2">' + lista.map(([texto, classe]) => '<button type="button" class="' + classe + '">' + texto + "</button>").join("") + "</div>";
  const frase = (texto) => '<p class="text-ink-muted">' + texto + "</p>";
  const aviso = (texto, cor = "") => '<div class="rounded-card border border-line bg-card px-4 py-3 ' + cor + '">' + texto + "</div>";
  const campo = '<div><label class="font-medium">HANDOFF.md</label><textarea class="mt-2 field-sizing-content max-h-96 min-h-28 w-full resize-y rounded-field border border-line bg-card px-4 py-3 leading-6 outline-none"></textarea></div>';
  const salvar = botoes(["Download", CINZA], ["Save to project", CHEIO]);
  const leia = frase("Read it before you save. Remove anything private.");
  window.telas = {
    inicio: () => janela("Export context", frase("Creates a HANDOFF.md with the goal, decisions and next steps, so another app can continue this work.") + frase("It leaves out permissions, accounts and models. Writing it uses one request to your AI.") + botoes(["Cancel", CINZA], ["Write it", CHEIO])),
    escrevendo: () => janela("Export context", '<p role="status" class="text-ink-muted">Writing HANDOFF.md…</p>' + botoes(["Cancel", CINZA])),
    leitura: () => janela("Export context", leia + campo + salvar),
    chave: () => janela("Export context", aviso("2 possible keys were hidden. Others may remain, so read the text.") + campo + salvar),
    existe: () => janela("Replace HANDOFF.md?", frase("The project already has this file. Its current text will be lost.") + botoes(["Back", CINZA], ["Replace", BOTAO + "bg-danger text-ink-inverse"])),
    erro: () => janela("Export context", aviso("Could not write the text. Nothing was saved.", "text-danger") + botoes(["Cancel", CINZA], ["Try again", CHEIO])),
  };
`;

const roda = (codigo) => ["monta", `() => { ${codigo}; }`];
const tela = (nome) => [roda("abreMenu()"), roda("abreJanela()"), roda(`telas.${nome}()`)];

export const CENAS = [
  ["exportar-1-menu", rota, conversa, [roda("abreMenu()"), roda("poeItem()")]],
  ["exportar-2-antes", rota, conversa, tela("inicio")],
  ["exportar-3-escrevendo", rota, conversa, tela("escrevendo")],
  ["exportar-4-leitura", rota, conversa, tela("leitura")],
  ["exportar-5-chave-escondida", rota, conversa, tela("chave")],
  ["exportar-6-ja-existe", rota, conversa, tela("existe")],
  ["exportar-7-erro", rota, conversa, tela("erro")],
  ["exportar-8-estreita", rota, conversa, tela("leitura"), [480, 720]],
];
