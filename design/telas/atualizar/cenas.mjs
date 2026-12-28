// Atualizar pelo app (V5-13): proposta, que ainda não existe no código.
// Uso: node design/telas/do-app/gerar.mjs "" ../atualizar/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

const [, rota, conversa] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");
const comAviso = { ...conversa, "/version": { version: "0.1.11", newer: { version: "0.1.12", url: "https://cubetrail.vercel.app/" } } };
const ESTREITA = [480, 720];

/** Roda na página: muda o cartão que já existe na barra lateral. */
const cartao = (estado) => ["monta", `() => {
  const { titulo, detalhe, progresso, cor, semPonto } = ${JSON.stringify(estado)};
  const link = [...document.querySelectorAll("nav a")].find((a) => a.textContent.includes("New version"));
  const [icone, texto, ponto] = link.children;
  texto.children[0].textContent = titulo;
  texto.children[1].textContent = detalhe;
  if (cor) icone.style.color = texto.children[1].style.color = cor;
  if (semPonto) ponto.remove();
  if (progresso === undefined) return;
  const trilho = document.createElement("span"), feito = document.createElement("span");
  trilho.style.cssText = "display:block;height:4px;margin-top:8px;border-radius:99px;background:var(--color-control)";
  feito.style.cssText = "display:block;height:4px;border-radius:99px;background:var(--color-news);width:" + progresso + "%";
  trilho.append(feito);
  if (innerWidth < 768) {
    trilho.style.cssText += ";position:absolute;left:10px;right:10px;bottom:5px;margin:0";
    link.append(trilho);
  } else texto.append(trilho);
}`];

/** Roda na página: o diálogo de confirmação do app, com os mesmos estilos. */
const dialogo = ["monta", `() => {
  const caixa = document.createElement("dialog");
  caixa.setAttribute("aria-label", "Restart CubeTrail");
  caixa.style.cssText = "margin:auto;width:512px;padding:24px;border-radius:24px;border:1px solid var(--color-line);background:var(--color-card);color:var(--color-ink)";
  const botao = (texto, fundo, cor) => '<button style="height:40px;padding:0 20px;border-radius:99px;font-weight:600;white-space:nowrap;background:' + fundo + ';color:' + cor + '">' + texto + '</button>';
  caixa.innerHTML = '<h2 class="text-section font-semibold">Coder is still working</h2>'
    + '<p class="text-ink-muted" style="margin:16px 0 24px">Restarting now stops the current task. CubeTrail can wait and restart when no agent is working.</p>'
    + '<div style="display:flex;justify-content:flex-end;gap:12px">' + botao("Cancel", "var(--color-control)", "var(--color-ink)") + botao("Restart now", "var(--color-control)", "var(--color-ink)") + botao("Restart when done", "var(--color-ink)", "var(--color-ink-inverse)") + '</div>';
  document.body.append(caixa);
  caixa.showModal();
}`];

const PRONTA = { titulo: "Restart to update", detalhe: "0.1.12 is ready" };
const BAIXANDO = { titulo: "Downloading 0.1.12", detalhe: "9 of 20 MB", progresso: 45, semPonto: true };

export const CENAS = [
  ["atualizar-1-disponivel", rota, comAviso, [cartao({ titulo: "New version", detalhe: "Update to 0.1.12" })]],
  ["atualizar-2-baixando", rota, comAviso, [cartao(BAIXANDO)]],
  ["atualizar-3-pronta", rota, comAviso, [cartao(PRONTA)]],
  ["atualizar-4-agente-trabalhando", rota, comAviso, [cartao(PRONTA), dialogo]],
  ["atualizar-5-falhou", rota, comAviso, [cartao({ titulo: "Update failed", detalhe: "Download from the site", cor: "var(--color-danger)", semPonto: true })]],
  ["atualizar-6-estreita", rota, comAviso, [cartao(BAIXANDO)], ESTREITA],
];
