// O aviso de versão nova: como está no app e a proposta, que ainda não existe no código.
// Uso: node design/telas/do-app/gerar.mjs "" ../versao/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

const [, rota, conversa] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");
const comAviso = { ...conversa, "/version": { version: "0.1.10", newer: { version: "0.1.11", url: "https://cubetrail.vercel.app/" } } };
const ESTREITA = [480, 720];

// Azul é a cor de novidade. Laranja fica só para o que espera pela pessoa.
const proposta = ["monta", `() => {
  const link = [...document.querySelectorAll("a")].find((a) => a.textContent.includes("Get version"));
  const icone = link.querySelector("svg"), texto = link.querySelector("span"), estreita = innerWidth < 768;
  icone.style.color = "var(--color-news)";
  link.style.cssText = "height:auto;margin-bottom:8px;padding:10px 12px;border:1px solid var(--color-line);background:var(--color-card);position:relative";
  if (estreita) {
    const ponto = document.createElement("span");
    ponto.style.cssText = "position:absolute;top:6px;right:12px;width:8px;height:8px;border-radius:99px;background:var(--color-news)";
    link.append(ponto);
    return;
  }
  texto.innerHTML = '<span style="display:block">New version</span><span class="text-label text-ink-muted" style="display:block;font-weight:400">Download 0.1.11</span>';
  texto.style.flex = "1";
  const ponto = document.createElement("span");
  ponto.style.cssText = "width:8px;height:8px;border-radius:99px;background:var(--color-news)";
  link.append(ponto);
}`];

export const CENAS = [
  ["versao-1-hoje", rota, comAviso],
  ["versao-2-proposta", rota, comAviso, [proposta]],
  ["versao-3-proposta-estreita", rota, comAviso, [proposta], ESTREITA],
];
