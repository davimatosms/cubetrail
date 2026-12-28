// O aviso de versão nova, desenhado a partir do app.
// Uso: node design/telas/do-app/gerar.mjs "" ../versao/
import { CENAS as DO_APP } from "../do-app/dados.mjs";

const [, rota, conversa] = DO_APP.find(([arquivo]) => arquivo === "01-conversation");
const comAviso = { ...conversa, "/version": { version: "0.1.10", newer: { version: "0.1.11", url: "https://cubetrail.vercel.app/", can_install: false }, update: { stage: "", done: 0, total: 0 } } };
const ESTREITA = [480, 720];

export const CENAS = [
  ["versao-2-aviso", rota, comAviso],
  ["versao-3-aviso-estreita", rota, comAviso, [], ESTREITA],
];
