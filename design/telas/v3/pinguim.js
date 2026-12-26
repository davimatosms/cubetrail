// Pinguim com estados: proposta do V3-01. Desenho base igual ao de web/src/shared/mascot.
// Script comum, sem import: roda na página de movimento e dentro das telas geradas.
const HOOD = "M500 196C486 160 520 128 566 134C548 150 550 172 566 192C744 214 838 360 846 540C854 736 730 850 512 850C294 850 170 736 178 540C186 350 296 204 500 196Z";
const FACE = "M512 436C462 334 330 312 236 390C130 480 120 690 190 830C260 966 400 1030 512 1030C624 1030 764 966 834 830C904 690 894 480 788 390C694 312 562 334 512 436Z";
const EYE = "M0 -88C30 -88 48 -46 48 0C48 48 30 88 0 88C-26 88 -46 64 -46 42C-46 24 -12 20 -12 4C-12 -10 -48 -14 -48 -34C-48 -64 -28 -88 0 -88Z";
const BEAK = "M-66 -8C-52 -46 52 -46 66 -8C72 16 22 54 0 54C-22 54 -72 16 -66 -8Z";
const CORES = {
  violet: { light: "#8B7BFF", dark: "#4A3BE0", hood: "#2A1F8F" },
  blue: { light: "#4DB5FF", dark: "#1C66EE", hood: "#0C2F86" },
  teal: { light: "#4FE0C0", dark: "#0E9C94", hood: "#075550" },
  lime: { light: "#C2EE62", dark: "#5E9E10", hood: "#2C4D06" },
  red: { light: "#FF8A80", dark: "#C93434", hood: "#6E1717" },
  pink: { light: "#FF9CC2", dark: "#D8488C", hood: "#7E1F4E" },
  ice: { light: "#C3D0F2", dark: "#6C7EB4", hood: "#2C3A66" },
};
const ACESSORIOS = {
  "gradcap": "<path d=\"M300 210V300C400 350 624 350 724 300V210Z\" fill=\"#17171B\" /><path d=\"M512 40L880 180L512 320L144 180Z\" fill=\"#17171B\" stroke=\"#17171B\" stroke-width=\"24\" stroke-linejoin=\"round\" /><path d=\"M820 190V350\" stroke=\"#FFC64A\" stroke-width=\"22\" stroke-linecap=\"round\" /><circle cx=\"820\" cy=\"366\" r=\"28\" fill=\"#FFC64A\" />",
  "beret": "<path d=\"M250 262C214 150 380 70 540 84C720 98 826 176 780 250C700 226 420 226 250 262Z\" fill=\"#17171B\" /><path d=\"M520 92L540 34\" stroke=\"#17171B\" stroke-width=\"34\" stroke-linecap=\"round\" />",
  "headphones": "<path d=\"M168 520C150 60 874 60 856 520\" fill=\"none\" stroke=\"#17171B\" stroke-width=\"60\" stroke-linecap=\"round\" /><rect x=\"106\" y=\"440\" width=\"120\" height=\"230\" rx=\"56\" fill=\"#17171B\" /><rect x=\"798\" y=\"440\" width=\"120\" height=\"230\" rx=\"56\" fill=\"#17171B\" />",
  "glasses": "<g fill=\"none\" stroke=\"#17171B\" stroke-width=\"34\"><circle cx=\"396\" cy=\"500\" r=\"122\" /><circle cx=\"640\" cy=\"500\" r=\"122\" /></g>",
  "bowtie": "<path d=\"M512 838L372 762V914Z M512 838L652 762V914Z\" fill=\"#4A3BE0\" /><circle cx=\"512\" cy=\"838\" r=\"42\" fill=\"#8B7BFF\" />",
  "hardhat": "<path d=\"M214 330C214 40 810 40 810 330Z\" fill=\"#FFC64A\" /><rect x=\"462\" y=\"80\" width=\"100\" height=\"250\" rx=\"40\" fill=\"#FFE09A\" /><rect x=\"150\" y=\"306\" width=\"724\" height=\"62\" rx=\"31\" fill=\"#F2A41F\" />"
};

const PRETO = "#17171B", LARANJA = "#FF9A4A";
let serie = 0;

const POSE = {
  idle: { cabeca: "", olhos: [0, 0] },
  thinking: { cabeca: "rotate(-6 512 620)", olhos: [24, -42] },
  working: { cabeca: "translate(0 14)", olhos: [0, 34] },
  waiting: { cabeca: "rotate(6 512 620)", olhos: [0, 0], fala: true },
  done: { cabeca: "translate(0 -22)", olhos: [0, 0], fala: true, feliz: true },
  error: { cabeca: "translate(0 26)", olhos: [0, 34], triste: true },
};

function rosto(estado, acessorio, comCapuz, cor) {
  const p = POSE[estado], [dx, dy] = p.olhos;
  const olho = (x) => p.feliz
    ? `<path d="M-58 30C-40 -46 40 -46 58 30" transform="translate(${x} 500)" fill="none" stroke="${PRETO}" stroke-width="36" stroke-linecap="round"/>`
    : `<g class="olho" style="transform-origin:${x + dx}px ${500 + dy}px"><path d="${EYE}" transform="translate(${x + dx} ${500 + dy})${p.triste ? " scale(1 0.66)" : ""}" fill="${PRETO}"/></g>`;
  return `<g class="cabeca"><g${p.cabeca ? ` transform="${p.cabeca}"` : ""}>`
    + (comCapuz ? `<path d="${HOOD}" fill="${cor.hood}"/>` : "")
    + `<path d="${FACE}" transform="translate(133 42) scale(0.74)" fill="#fff"/>`
    + (p.feliz ? `<ellipse cx="318" cy="608" rx="46" ry="28" fill="#FF9CC2"/><ellipse cx="712" cy="608" rx="46" ry="28" fill="#FF9CC2"/>` : "")
    + `<g class="olhos">${olho(406)}${olho(630)}</g>`
    + (p.triste ? `<path d="M346 420L436 384M600 384L690 420" fill="none" stroke="${PRETO}" stroke-width="26" stroke-linecap="round"/>` : "")
    + (p.fala ? `<path d="M-46 10C-34 96 34 96 46 10Z" transform="translate(518 650)" fill="#C4482B"/>` : "")
    + `<path d="${BEAK}" transform="translate(518 650)" fill="${LARANJA}"/>${comCapuz || acessorio === "glasses" ? (ACESSORIOS[acessorio] ?? "") : (ACESSORIOS[acessorio] ?? "").replaceAll(PRETO, "#434B6B")}</g></g>`;
}

const estrela = (x, y, r, cor = "#fff") => `<path class="brilho" style="transform-origin:${x}px ${y}px" d="M${x} ${y - r}C${x + r * 0.15} ${y - r * 0.15} ${x + r * 0.15} ${y - r * 0.15} ${x + r} ${y}C${x + r * 0.15} ${y + r * 0.15} ${x + r * 0.15} ${y + r * 0.15} ${x} ${y + r}C${x - r * 0.15} ${y + r * 0.15} ${x - r * 0.15} ${y + r * 0.15} ${x - r} ${y}C${x - r * 0.15} ${y - r * 0.15} ${x - r * 0.15} ${y - r * 0.15} ${x} ${y - r}Z" fill="${cor}"/>`;
const pensamento = (x, y) => `<g class="ideia"><circle cx="${x}" cy="${y}" r="26" fill="#fff"/><circle cx="${x + 62}" cy="${y - 74}" r="42" fill="#fff"/></g>`;

/** O ícone do agente, dentro do bloco de gelo. */
function pinguim({ color, accessory }, estado = "idle", tamanho = 76) {
  const cor = CORES[color], id = `gelo${++serie}`;
  return `<svg class="pinguim ${estado}" width="${tamanho}" height="${tamanho}" viewBox="0 0 1024 1024" aria-hidden="true" style="flex-shrink:0;display:block">`
    + `<defs><linearGradient id="${id}" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="${cor.light}"/><stop offset="1" stop-color="${cor.dark}"/></linearGradient></defs>`
    + `<rect width="1024" height="1024" rx="320" fill="url(#${id})"/><rect x="26" y="26" width="972" height="972" rx="296" fill="none" stroke="#fff" stroke-opacity="0.55" stroke-width="44"/>`
    + rosto(estado, accessory, true, cor)
    + (estado === "waiting" ? `<path class="asa" style="transform-origin:800px 900px" d="M716 930C742 850 760 730 812 660C856 600 940 622 940 706C940 800 900 880 846 950C806 984 716 990 716 930Z" fill="${cor.hood}"/>` : "")
    + (estado === "thinking" ? pensamento(812, 262) : "")
    + (estado === "done" ? estrela(168, 236, 84) + estrela(858, 300, 104) : "")
    + `</svg>`;
}

/** Corpo inteiro, para o acampamento, o primeiro uso e as telas vazias. */
function corpo({ color, accessory }, estado = "idle", altura = 120, objeto = estado === "working" ? "laptop" : "") {
  const cor = CORES[color], id = `corpo${++serie}`;
  const asa = (lado, erguida) => {
    const espelho = lado === "e" ? "" : ` transform="translate(1024 0) scale(-1 1)"`;
    const forma = erguida
      ? "M196 720C120 700 34 560 26 470C24 410 84 396 124 446C168 506 214 590 232 664Z"
      : "M176 590C90 670 52 820 78 916C96 968 160 950 186 880C210 810 226 720 226 640Z";
    return `<g class="${erguida ? "asa" : "asa-parada"}" style="transform-origin:${lado === "e" ? 214 : 810}px 700px"><path d="${forma}"${espelho} fill="${cor.hood}"/></g>`;
  };
  const objetos = {
    laptop: `<rect x="290" y="846" width="444" height="272" rx="34" fill="#D9E0F5"/><rect x="250" y="1096" width="524" height="36" rx="18" fill="#AEBBDD"/><circle cx="512" cy="980" r="34" fill="${cor.dark}"/>`,
    mapa: `<path d="M296 880L440 840L584 880L728 840V1070L584 1110L440 1070L296 1110Z" fill="#FFE7B8"/><path d="M440 840V1070M584 880V1110" stroke="#AEBBDD" stroke-width="12"/><path d="M340 1040C400 950 470 1060 540 970C600 900 640 960 690 900" fill="none" stroke="${cor.dark}" stroke-width="18" stroke-linecap="round" stroke-dasharray="30 28"/>`,
    lupa: `<circle cx="600" cy="930" r="96" fill="#CFE3FF" fill-opacity="0.75" stroke="#2B3350" stroke-width="34"/><path d="M536 1004L430 1110" stroke="#2B3350" stroke-width="46" stroke-linecap="round"/>`,
    relogio: `<circle cx="512" cy="960" r="140" fill="#F4F6FD" stroke="${cor.hood}" stroke-width="34"/><path d="M512 880V964L570 1000" fill="none" stroke="${PRETO}" stroke-width="24" stroke-linecap="round" stroke-linejoin="round"/>`,
    pasta: `<path d="M286 880C286 852 304 836 330 836H452L500 884H700C726 884 740 900 740 926V1080C740 1106 726 1120 700 1120H326C300 1120 286 1106 286 1080Z" fill="#8FB4FF"/><path d="M286 950H740V1080C740 1106 726 1120 700 1120H326C300 1120 286 1106 286 1080Z" fill="#C6D9FF"/>`,
    tomada: `<path d="M420 880H604V984C604 1040 560 1070 512 1070C464 1070 420 1040 420 984Z" fill="#4C8DFF"/><path d="M462 880V810M562 880V810" stroke="#2B3350" stroke-width="34" stroke-linecap="round"/><path d="M512 1070V1130" stroke="#4C8DFF" stroke-width="34" stroke-linecap="round"/>`,
  };
  return `<svg class="pinguim corpo ${estado}" width="${(altura * 1024) / 1240}" height="${altura}" viewBox="0 0 1024 1240" aria-hidden="true" style="flex-shrink:0;display:block;overflow:visible">`
    + `<defs><linearGradient id="${id}" x1="0.2" y1="0" x2="0.8" y2="1"><stop offset="0" stop-color="${cor.light}"/><stop offset="1" stop-color="${cor.dark}"/></linearGradient></defs>`
    + `<ellipse cx="512" cy="1190" rx="360" ry="40" fill="#000" fill-opacity="0.35"/>`
    + `<g class="corpo-inteiro"><ellipse cx="376" cy="1156" rx="118" ry="46" fill="${LARANJA}"/><ellipse cx="648" cy="1156" rx="118" ry="46" fill="${LARANJA}"/>`
    + `<path d="M512 196C750 196 880 390 890 660C900 980 760 1130 512 1130C264 1130 124 980 134 660C144 390 274 196 512 196Z" fill="url(#${id})"/>`
    + `<ellipse cx="512" cy="896" rx="264" ry="214" fill="#fff" fill-opacity="0.94"/>`
    + rosto(estado, accessory, false, cor)
    + asa("e", estado === "done") + asa("d", estado === "waiting" || estado === "done")
    + (objetos[objeto] ? `<g class="objeto">${objetos[objeto]}</g>` : "")
    + `</g>` + (estado === "thinking" ? pensamento(880, 250) : "") + (estado === "done" ? estrela(60, 260, 84) + estrela(960, 200, 104) : "") + `</svg>`;
}

/** O que o agente está fazendo, junto ao pinguim da conversa. */
const TRABALHOS = {
  read: `<path d="M18 14H38L48 24V50H18Z" fill="none"/><path d="M38 14V24H48M25 33H41M25 41H37"/>`,
  write: `<path d="M17 47L20 36L41 15L49 23L28 44Z"/><path d="M36 20L44 28"/>`,
  run: `<path d="M17 22L28 32L17 42M33 44H48"/>`,
  web: `<circle cx="32" cy="32" r="17"/><path d="M15 32H49M32 15C22 25 22 39 32 49C42 39 42 25 32 15"/>`,
};
const trabalho = (tipo, tamanho = 32) => `<svg class="trabalho" width="${tamanho}" height="${tamanho}" viewBox="0 0 64 64" aria-hidden="true" style="display:block"><circle cx="32" cy="32" r="30" fill="#F2F2F2" stroke="#0E0E0E" stroke-width="4"/><g fill="none" stroke="#17171B" stroke-width="4" stroke-linecap="round" stroke-linejoin="round">${TRABALHOS[tipo]}</g></svg>`;

const EQUIPE = {
  architect: { name: "Architect", color: "violet", accessory: "beret" },
  coder: { name: "Coder", color: "blue", accessory: "headphones" },
  reviewer: { name: "Reviewer", color: "teal", accessory: "glasses" },
  devops: { name: "DevOps", color: "pink", accessory: "hardhat" },
};

/** Paisagem noturna: escura para não brigar com o preto do app. */
function paisagem(largura, altura, chao = altura * 0.66) {
  const id = `noite${++serie}`, L = largura, A = altura, c = chao;
  const pontos = Array.from({ length: Math.round(L / 26) }, (_, i) => `<circle cx="${(24 + ((i * 0.618034) % 1) * (L - 48)).toFixed(1)}" cy="${(10 + ((i * 0.754878 + 0.3) % 1) * c * 0.62).toFixed(1)}" r="${i % 4 ? 0.8 : 1.4}" fill="#fff" fill-opacity="${i % 3 ? 0.35 : 0.7}"/>`).join("");
  return `<svg width="${L}" height="${A}" viewBox="0 0 ${L} ${A}" aria-hidden="true" style="display:block"><defs>`
    + `<linearGradient id="${id}" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#090C18"/><stop offset="1" stop-color="#1B2547"/></linearGradient>`
    + `<linearGradient id="${id}n" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#6E7FB6"/><stop offset="1" stop-color="#36436F"/></linearGradient></defs>`
    + `<rect width="${L}" height="${A}" rx="20" fill="url(#${id})"/>${pontos}`
    + `<path d="M0 ${c + 6}L${L * 0.1} ${c * 0.66}L${L * 0.17} ${c * 0.8}L${L * 0.3} ${c * 0.36}L${L * 0.4} ${c * 0.7}L${L * 0.48} ${c * 0.56}L${L * 0.62} ${c * 0.86}L${L * 0.78} ${c * 0.3}L${L * 0.9} ${c * 0.72}L${L} ${c * 0.54}V${c + 6}Z" fill="#2A3763"/>`
    + `<path d="M${L * 0.3} ${c * 0.36}L${L * 0.335} ${c * 0.48}L${L * 0.305} ${c * 0.54}L${L * 0.28} ${c * 0.48}L${L * 0.262} ${c * 0.49}ZM${L * 0.78} ${c * 0.3}L${L * 0.815} ${c * 0.42}L${L * 0.785} ${c * 0.5}L${L * 0.76} ${c * 0.43}L${L * 0.735} ${c * 0.46}Z" fill="#93A3D2"/>`
    + `<path d="M0 ${c + 4}C${L * 0.2} ${c - 12} ${L * 0.36} ${c + 10} ${L * 0.55} ${c}S${L * 0.86} ${c - 8} ${L} ${c + 4}V${A - 20}Q${L} ${A} ${L - 20} ${A}H20Q0 ${A} 0 ${A - 20}Z" fill="url(#${id}n)"/></svg>`;
}

const TEXTO_DO_ESTADO = { idle: "Resting", thinking: "Thinking…", working: "Working…", waiting: "Needs you", done: "Just finished", error: "Had a problem" };

/** Até 6 em uma fila; mais do que isso, em duas. */
function acampamento(largura, altura, agentes) {
  const duas = agentes.length > 6, porFila = duas ? Math.ceil(agentes.length / 2) : agentes.length;
  const item = (a, i) => {
    const atras = duas && i < porFila, coluna = atras ? i : i - (duas ? porFila : 0), faixa = largura / (porFila + (duas ? 0.5 : 0.2));
    const h = duas ? 84 : 122, x = faixa * (coluna + 0.5 + (duas ? (atras ? 0.5 : 0) : 0.1)), pe = atras ? altura - 176 : altura - 48;
    const urgente = a.state === "waiting";
    return `<a data-agente style="position:absolute;left:${x - faixa / 2}px;width:${faixa}px;top:${pe - h}px;display:flex;flex-direction:column;align-items:center;text-align:center">${corpo(a, a.state, h)}`
      + `<span style="margin-top:2px;font-size:${duas ? 12 : 13}px;line-height:16px;font-weight:600;color:#fff">${a.name}</span><span style="font-size:${duas ? 11 : 12}px;line-height:15px;padding:0 6px;border-radius:8px;${urgente ? `background:${LARANJA};color:#17171B;font-weight:600` : "color:#E4E9F8"}">${a.text ?? TEXTO_DO_ESTADO[a.state]}</span></a>`;
  };
  return `<section aria-label="Camp" style="position:relative;width:${largura}px;height:${altura}px">${paisagem(largura, altura, duas ? altura * 0.42 : altura * 0.58)}${agentes.map(item).join("")}</section>`;
}
