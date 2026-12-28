// Telas da permissão total por agente, desenhadas a partir do app.
// Uso: node design/telas/do-app/gerar.mjs "" ../permissao-total/
import { BASE, CENAS as DO_APP } from "../do-app/dados.mjs";

const cena = (nome) => DO_APP.find(([arquivo]) => arquivo === nome);
const [, rotaConversa, dadosConversa] = cena("01-conversation");
const [, rotaAcoes, , passosAcoes] = cena("05-action-log");
const detalhes = ["clica", "Coder", "main"], liga = ["clica", "Full access", "main"];
const agentes = BASE["/agents"].agents.map((a) => (a.id === "coder" ? { ...a, full_access: true } : a));
const acoes = BASE["/actions"].actions.map((a) => (a.decision === "permission" ? { ...a, decision: "full_access" } : a));

export const CENAS = [
  ["permissao-total-1-desligada", "/new-agent", {}, [detalhes, ["inteira"]]],
  ["permissao-total-2-confirmar", "/new-agent", {}, [detalhes, liga]],
  ["permissao-total-3-ligada", "/new-agent", {}, [detalhes, liga, ["clica", "Give full access"], ["inteira"]]],
  ["permissao-total-4-conversa", rotaConversa, { ...dadosConversa, "/approvals": { approvals: [] }, "/agents": { agents: agentes } }],
  ["permissao-total-5-registro", rotaAcoes, { "/actions": { ...BASE["/actions"], actions: acoes } }, passosAcoes],
];
