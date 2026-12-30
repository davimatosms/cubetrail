// As três pranchas que explicam o avatar. Uso: node design/telas/avatar/pranchas.mjs (depois de fotografa.mjs)
import { readFileSync, writeFileSync } from "node:fs";
const img = (nome, x, y, l) => `<image id="${nome}" x="${x}" y="${y}" width="${l}" height="${l}" href="data:image/png;base64,${readFileSync(new URL(`fotos/${nome}.png`, import.meta.url)).toString("base64")}"/>`;
const texto = (t, x, y, tam = 18, peso = 400, cor = "#A0A0A0", meio = false) => `<text id="${t.replace(/[^A-Za-z0-9]+/g, "-").slice(0, 30)}" x="${x}" y="${y}" font-family="Inter" font-size="${tam}" font-weight="${peso}" fill="${cor}"${meio ? ' text-anchor="middle"' : ""}>${t}</text>`;
const grava = (nome, alto, partes) => writeFileSync(new URL(`${nome}.svg`, import.meta.url), `<svg xmlns="http://www.w3.org/2000/svg" width="1440" height="${alto}" viewBox="0 0 1440 ${alto}"><rect id="background" width="1440" height="${alto}" fill="#000000"/>${partes.flat(9).join("\n")}</svg>\n`);
const TIME = [["architect", "Architect"], ["coder", "Coder"], ["reviewer", "Reviewer"], ["devops", "DevOps"]];
const titulo = (t, s) => [texto(t, 80, 100, 34, 700, "#FFFFFF"), texto(s, 80, 138)];

// 1: hoje e proposta, com o desenho plano tirado do próprio app
const plano = JSON.parse(readFileSync(new URL("plano.json", import.meta.url)));
const antigo = (quem, x, y, l) => `<g id="today-${quem}" transform="translate(${x} ${y}) scale(${l / 1024})">${plano[quem].replaceAll('id="', `id="${quem}${x}-`).replaceAll("url(#", `url(#${quem}${x}-`)}</g>`;
grava("avatar-1-today-and-new", 900, [
  titulo("Agent avatars", "The same 3D penguin of Activity, up close, in a circle. Any color and accessory works."),
  [["Today", 210, antigo], ["New", 520, (q, x, y, l) => img(`${q}-idle`, x, y, l)]].map(([nome, y, faz]) => [
    texto(nome, 80, y + 95, 24, 600, "#FFFFFF"),
    TIME.map(([q, n], i) => [faz(q, 260 + i * 210, y, 160), texto(n, 340 + i * 210, y + 196, 18, 600, "#FFFFFF", true)]),
    TIME.map(([q], i) => faz(q, 1140 + (i % 2) * 70, y + 10 + (i >> 1) * 70, 38)), texto("Sidebar size", 1194, y + 196, 16, 400, "#A0A0A0", true),
  ]),
]);

// 2: estados
const ESTADOS = [["idle", "Resting"], ["thinking", "Thinking"], ["working", "Working"], ["waiting", "Waiting for you"], ["done", "Done"], ["error", "Could not finish"]];
grava("avatar-2-states", 1140, [
  titulo("Avatar states", "The face shows what the agent is doing. The state is always written next to it too."),
  ESTADOS.map(([, n], c) => texto(n, 315 + c * 200, 205, 18, 600, "#FFFFFF", true)),
  TIME.map(([q, n], l) => [texto(n, 80, 320 + l * 210, 20, 600, "#FFFFFF"), ESTADOS.map(([e], c) => img(`${q}-${e}`, 235 + c * 200, 235 + l * 210, 160))]),
]);

// 3: movimento, tamanhos e cores
const PASSOS = [["idle", "Looks at you"], ["esquerda", "Looks around"], ["direita", "Follows the pointer"], ["pisca", "Blinks"], ["idle", "Rests"]];
const TAM = [22, 28, 38, 44, 64, 96];
grava("avatar-3-motion-and-sizes", 1080, [
  titulo("Motion, sizes and colors", "In lists it only blinks and looks around. With Reduce motion on, it stays still."),
  PASSOS.map(([e, n], i) => [img(`coder-${e}`, 80 + i * 250, 200, 180), texto(n, 170 + i * 250, 418, 18, 400, "#A0A0A0", true)]),
  texto("Sizes in the app", 80, 520, 22, 600, "#FFFFFF"),
  TAM.map((t, i) => { const x = 110 + i * 130; return [img("reviewer-idle", x - t / 2, 610 - t / 2, t), texto(`${t} px`, x, 700, 16, 400, "#A0A0A0", true)]; }),
  texto("Other colors and accessories", 80, 800, 22, 600, "#FFFFFF"),
  ["personal-idle", "outro-lime", "outro-red"].map((n, i) => img(n, 80 + i * 200, 840, 160)),
]);
