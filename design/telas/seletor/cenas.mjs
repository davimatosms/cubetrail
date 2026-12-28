// Telas do seletor de modelo, desenhadas a partir do app.
// Uso: node design/telas/do-app/gerar.mjs "" ../seletor/
import { BASE, CENAS as DO_APP, historia, oi } from "../do-app/dados.mjs";

const [, rota, conversa] = DO_APP.find(([arquivo]) => arquivo === "26-task-3-returned");
const familia = (nome, versoes) => ({ name: nome.toLowerCase(), versions: versoes.map((v) => ({ name: `claude-${nome.toLowerCase()}-${v.replace(".", "-")}`, label: `${nome} ${v}` })) });
const modelos = { "/claude-code/models": { models: [{ name: "default" }, familia("Opus", ["5.6", "5.5", "5", "4.8"]), familia("Sonnet", ["5.6", "5"]), familia("Haiku", ["5.5"])] } };
const mensagens = Object.keys(conversa).find((chave) => chave.endsWith("/messages"));
const respostas = conversa[mensagens].messages.map((m) => (m.role === "agent" ? { ...m, model: "claude-haiku-5-5" } : m));
const automatico = { ...conversa, ...modelos, [mensagens]: { ...conversa[mensagens], messages: respostas } };
const escolhido = { ...automatico, "/agents": { agents: BASE["/agents"].agents.map((a) => (a.id === "architect" ? { ...a, provider: "claude-code", model: "claude-opus-5-5" } : a)) } };
const curta = { ...escolhido, ...historia("t-arq", oi.slice(0, 2)) };
const abre = ["clica", "Model:"];
const abreOpus = ["monta", `() => [...document.querySelectorAll("[role=menuitem]")].find((e) => e.innerText.startsWith("Opus")).click()`];
const ESTREITA = [480, 720]; // A menor janela que o app do Mac aceita.

export const CENAS = [
  ["seletor-1-automatico", rota, automatico],
  ["seletor-2-escolher-tipo", rota, automatico, [abre]],
  ["seletor-3-escolher-versao", rota, automatico, [abre, abreOpus]],
  ["seletor-4-versao-escolhida", rota, escolhido],
  ["seletor-5-janela-estreita", rota, curta, [], ESTREITA],
  ["seletor-6-estreita-versoes", rota, curta, [abre, abreOpus], ESTREITA],
];
