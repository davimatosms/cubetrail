// Atualizar pelo app (V5-13), desenhado a partir do app.
// Uso: node design/telas/do-app/gerar.mjs "" ../atualizar/
import { CENAS as DO_APP, troca } from "../do-app/dados.mjs";

const [, rota, conversa] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");
const newer = { version: "0.1.12", url: "https://cubetrail.vercel.app/", can_install: true };
const em = (stage) => ({ ...conversa, "/version": { version: "0.1.11", newer, update: { stage, done: 9_000_000, total: 20_000_000 } } });
const trabalhando = { ...em("ready"), ...troca("/threads", "t-coder", { busy: true }) };
const abreDialogo = ["monta", `() => [...document.querySelectorAll("nav button")].find((b) => b.textContent.includes("Restart to update")).click()`];

export const CENAS = [
  ["atualizar-1-disponivel", rota, em("")],
  ["atualizar-2-baixando", rota, em("downloading")],
  ["atualizar-3-pronta", rota, em("ready")],
  ["atualizar-4-agente-trabalhando", rota, trabalhando, [abreDialogo]],
  ["atualizar-5-falhou", rota, em("failed")],
  ["atualizar-6-estreita", rota, em("downloading"), [], [480, 720]],
];
