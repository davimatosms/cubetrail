// Exportar o contexto pelo app (V5-11), desenhado a partir do app.
// Uso: node design/telas/do-app/gerar.mjs "" ../exportar/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

const [, rota, conversa] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");

const TEXTO = `# Handoff

- Format: handoff/1
- From: CubeTrail 0.1.12
- Date: 2026-12-22

## Goal
Stop an agent that repeats the same step without progress.

## State
The limit works in guard.go. The settings screen is half done.

## Decisions
- Eight steps by default. Longer tasks ask before they go on.

## Next steps
1. Finish the field in the settings screen.`;

const ROTA = "/threads/t-coder/handoff";
const responde = (hidden_keys) => ({ ...conversa, [ROTA]: { content: TEXTO, hidden_keys } });

/** Roda na página: o servidor demora, falha ou recusa, para mostrar cada etapa da janela. */
export const SCRIPT = `
  window.servidor = (rota, resposta) => {
    const antes = window.fetch;
    window.fetch = (caminho, opcoes) => String(caminho).includes(rota) ? resposta() : antes(caminho, opcoes);
  };
  window.erro = (status, code) => () => Promise.resolve(new Response(JSON.stringify({ error: { code, message: code } }), { status }));
`;

const roda = (codigo) => ["monta", `() => { ${codigo}; }`];
const menu = roda(`document.querySelector('button[aria-label="Conversations"]').click()`);
const abre = [menu, ["clica", "Export context"]];
const escreve = [...abre, ["clica", "Write it"], ["espera", 300]];

export const CENAS = [
  ["exportar-1-menu", rota, conversa, [menu]],
  ["exportar-2-antes", rota, conversa, abre],
  ["exportar-3-escrevendo", rota, conversa, [roda(`servidor("${ROTA}", () => new Promise(() => {}))`), ...escreve]],
  ["exportar-4-leitura", rota, responde(0), escreve],
  ["exportar-5-chave-escondida", rota, responde(2), escreve],
  ["exportar-6-ja-existe", rota, responde(0), [roda(`servidor("/project/handoff", erro(409, "file_exists"))`), ...escreve, ["clica", "Save to project"], ["espera", 300]]],
  ["exportar-7-erro", rota, conversa, [roda(`servidor("${ROTA}", erro(500, "internal"))`), ...escreve]],
  ["exportar-8-estreita", rota, responde(0), escreve, [480, 720]],
  ["exportar-9-descartar", rota, responde(0), [...escreve, roda(`document.querySelector('dialog[open] button[aria-label="Close"]').click()`)]],
];
