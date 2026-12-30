// Desenha as telas a partir da interface compilada em web/dist, com texto e formas editáveis.
// Uso: (cd web && npm run build) && node design/telas/do-app/gerar.mjs [começo do nome] [pasta de cenas]
// A pasta de cenas, como ../v3/, tem cenas.mjs (exporta CENAS e SCRIPT) e recebe os desenhos.
import { spawn } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { extname } from "node:path";
import { AGORA, BASE } from "./dados.mjs";

const PASTA = process.argv[3], AQUI = new URL(PASTA ?? ".", import.meta.url), WEB = new URL("../../web/dist/", new URL("../", import.meta.url));
const { CENAS, SCRIPT = "" } = await import(new URL(PASTA ? "cenas.mjs" : "dados.mjs", AQUI));
const JANELA = [1440, 872], BARRA = 28;
const TIPOS = { ".js": "text/javascript", ".css": "text/css", ".svg": "image/svg+xml", ".html": "text/html", ".png": "image/png", ".webp": "image/webp", ".woff2": "font/woff2" };
const espera = (ms) => new Promise((pronto) => setTimeout(pronto, ms));

const servidor = createServer((pedido, resposta) => {
  const caminho = new URL(pedido.url, "http://x").pathname, arquivo = extname(caminho) && !caminho.includes("..") ? caminho.slice(1) : "index.html";
  try {
    const corpo = readFileSync(new URL(arquivo, WEB));
    resposta.writeHead(200, { "Content-Type": TIPOS[extname(arquivo)] ?? "application/octet-stream" }).end(corpo);
  } catch {
    resposta.writeHead(404).end();
  }
});
await new Promise((pronto) => servidor.listen(0, "127.0.0.1", pronto));
const endereco = `http://127.0.0.1:${servidor.address().port}`;

const chrome = spawn("/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", ["--headless=new", "--use-angle=metal", "--enable-gpu", "--ignore-gpu-blocklist", "--remote-debugging-port=0", "--hide-scrollbars", "--force-prefers-reduced-motion", `--user-data-dir=${mkdtempSync(tmpdir() + "/telas-")}`, "about:blank"], { stdio: ["ignore", "ignore", "pipe"] });
const porta = await new Promise((pronto) => {
  let texto = "";
  chrome.stderr.on("data", (parte) => {
    texto += parte;
    const achado = texto.match(/127\.0\.0\.1:(\d+)/);
    if (achado) pronto(achado[1]);
  });
});

async function abreAba() {
  const alvo = await (await fetch(`http://127.0.0.1:${porta}/json/new?about:blank`, { method: "PUT" })).json();
  const canal = new WebSocket(alvo.webSocketDebuggerUrl), respostas = {};
  await new Promise((pronto) => (canal.onopen = pronto));
  canal.onmessage = ({ data }) => {
    const { id, result } = JSON.parse(data);
    respostas[id]?.(result);
  };
  let numero = 0;
  const manda = (method, params = {}) => new Promise((pronto) => {
    respostas[++numero] = pronto;
    canal.send(JSON.stringify({ id: numero, method, params }));
  });
  const js = async (expression) => {
    const { result, exceptionDetails } = await manda("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
    if (exceptionDetails) throw new Error(JSON.stringify(exceptionDetails).slice(0, 500));
    return result.value;
  };
  return { manda, js, fecha: () => void manda("Page.close") }; // a aba pode fechar antes de responder
}

/** Roda na página: relógio parado, respostas prontas e uma conexão ao vivo que não envia nada. */
function prepara(agora, dados) {
  const Relogio = Date;
  window.Date = class extends Relogio {
    constructor(...partes) {
      super(...(partes.length ? partes : [agora]));
    }
    static now() {
      return agora;
    }
  };
  Object.defineProperty(window, "devicePixelRatio", { value: 2 }); // avatares nítidos na cópia
  window.semResposta = [];
  window.fetch = async (caminho, { method = "GET" } = {}) => {
    const rota = new URL(caminho, location.origin).pathname.replace("/api", "");
    const listas = { approvals: { approvals: (dados["/approvals"]?.approvals ?? []).filter(({ thread_id }) => rota.includes(thread_id)) }, messages: { messages: [], has_more: false }, queue: { messages: [] }, subtasks: { subtasks: [] }, background: { commands: [] }, browser: { url: "" }, vision: { sees: true, model: "" } };
    const resposta = dados[rota] ?? listas[rota.split("/").at(-1)];
    if (method === "GET" && !resposta) window.semResposta.push(rota);
    return new Response(JSON.stringify(resposta ?? {}));
  };
  window.WebSocket = class {
    static OPEN = 1;
    readyState = 1;
    constructor() {
      setTimeout(() => this.onopen?.());
      // O que acontece ao vivo, depois que a tela leu os dados.
      setTimeout(() => (dados.eventos ?? []).forEach((evento) => this.onmessage?.({ data: JSON.stringify(evento) })), 500);
    }
    send() {}
    close() {}
  };
}

/** Roda na página: devolve a tela como SVG, com um grupo por parte. */
async function desenha() {
  const partes = [], porCima = [];
  let contador = 0;
  const limpa = (texto) => texto.replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);
  const nome = (texto) => `${texto.replace(/[^A-Za-z0-9]+/g, "-").replace(/^-|-$/g, "").slice(0, 36) || "item"}-${++contador}`;
  const tela = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
  const cor = (valor) => {
    tela.clearRect(0, 0, 1, 1);
    tela.fillStyle = valor;
    tela.fillRect(0, 0, 1, 1);
    const [r, g, b, a] = tela.getImageData(0, 0, 1, 1).data;
    return { hex: `#${[r, g, b].map((v) => v.toString(16).padStart(2, "0")).join("")}`, a: +(a / 255).toFixed(3) };
  };
  const n = (valor) => +valor.toFixed(2);
  const retangulo = (id, x, y, l, a, raio, estilo) => `<rect id="${nome(id)}" x="${n(x)}" y="${n(y)}" width="${n(l)}" height="${n(a)}" rx="${n(Math.min(raio, l / 2, a / 2))}" ${estilo}/>`;

  // Campos não expõem a posição do texto, então um bloco igual toma o lugar deles.
  for (const campo of document.querySelectorAll("input, textarea, select")) {
    const s = getComputedStyle(campo), caixa = campo.getBoundingClientRect(), bloco = document.createElement("div");
    if (!caixa.width || ["checkbox", "radio", "file"].includes(campo.type) || campo.closest(".sr-only") || caixa.width < 3) continue;
    for (const regra of ["font", "letterSpacing", "color", "backgroundColor", "border", "borderRadius", "padding", "margin", "position", "left", "top", "right", "flex", "gridColumn", "boxSizing", "textAlign"]) bloco.style[regra] = s[regra];
    const vazio = campo.tagName !== "SELECT" && !campo.value;
    if (vazio) bloco.style.color = getComputedStyle(campo, "::placeholder").color;
    Object.assign(bloco.style, { width: `${caixa.width}px`, height: `${caixa.height}px`, overflow: "hidden", minWidth: "0" });
    if (campo.tagName === "TEXTAREA") bloco.style.whiteSpace = "pre-wrap";
    else Object.assign(bloco.style, { whiteSpace: "nowrap", lineHeight: `${campo.clientHeight - parseFloat(s.paddingTop) - parseFloat(s.paddingBottom)}px` });
    bloco.dataset.nome = campo.getAttribute("aria-label") ?? campo.labels?.[0]?.innerText ?? campo.tagName.toLowerCase();
    bloco.textContent = campo.tagName === "SELECT" ? (campo.selectedOptions[0]?.text ?? "") : campo.value || campo.placeholder;
    campo.replaceWith(bloco);
  }
  const imagens = new Map();
  for (const imagem of document.images) {
    const dados = await new Promise((pronto) => {
      const pedido = new XMLHttpRequest();
      pedido.open("GET", imagem.src);
      pedido.responseType = "blob";
      pedido.onload = () => {
        const leitor = new FileReader();
        leitor.onload = () => pronto(leitor.result);
        leitor.readAsDataURL(pedido.response);
      };
      pedido.send();
    });
    imagens.set(imagem, dados);
  }

  function visivel(elemento) {
    let [x0, y0, x1, y1] = [0, 0, innerWidth, innerHeight];
    for (let pai = elemento; pai && pai !== document.documentElement; pai = pai.parentElement) {
      const s = getComputedStyle(pai);
      if (s.overflowX !== "visible" || s.overflowY !== "visible") {
        const b = pai.getBoundingClientRect();
        [x0, y0, x1, y1] = [Math.max(x0, b.left), Math.max(y0, b.top), Math.min(x1, b.right), Math.min(y1, b.bottom)];
      }
      if (s.position === "fixed") break;
    }
    return { x0, y0, x1, y1 };
  }

  function escreve(no, dono, saida) {
    const s = getComputedStyle(dono), limite = visivel(dono), trecho = document.createRange(), linhas = [];
    const reticencias = s.textOverflow === "ellipsis" && dono.scrollWidth > dono.clientWidth;
    const fim = limite.x1 - (reticencias ? parseFloat(s.fontSize) * 0.9 : -1);
    for (let i = 0; i < no.length; i++) {
      trecho.setStart(no, i);
      trecho.setEnd(no, i + 1);
      const c = trecho.getClientRects()[0];
      if (!c?.width || c.top >= limite.y1 - 2 || c.bottom <= limite.y0 + 2) continue;
      if (dono.dataset.nome && c.bottom > limite.y1 + 2) continue; // O SVG não corta: uma linha pela metade passaria da borda do campo.
      let linha = linhas.at(-1);
      if (!linha || Math.abs(linha.y - c.top) > 3) linhas.push((linha = { y: c.top, x: c.left, texto: "" }));
      if (c.right > fim) linha.cortada = true;
      else if (!linha.cortada) linha.texto += /\s/.test(no.data[i]) ? " " : no.data[i];
    }
    const mono = /mono|Menlo/i.test(s.fontFamily), tamanho = parseFloat(s.fontSize), { hex, a } = cor(s.color);
    for (const { x, y, texto, cortada } of linhas) {
      if (!texto.trim()) continue;
      const recuo = texto.length - texto.trimStart().length;
      const pronto = (s.textTransform === "capitalize" ? texto.replace(/\b[a-z]/g, (l) => l.toUpperCase()) : texto).trimEnd() + (cortada && reticencias ? "…" : "");
      tela.font = `${s.fontWeight} ${tamanho}px ${s.fontFamily}`;
      saida.push(`<text id="${nome(texto)}" x="${n(x + tela.measureText(" ").width * recuo)}" y="${n(y + tamanho * (mono ? 0.928 : 0.969))}" font-family="${mono ? "Menlo" : "Inter"}" font-size="${tamanho}" font-weight="${s.fontWeight}" fill="${hex}" fill-opacity="${a}"${s.textDecorationLine === "underline" ? ' text-decoration="underline"' : ""} xml:space="preserve">${limpa(pronto.trimStart())}</text>`);
    }
  }

  function borda(elemento, b, s, raio, saida) {
    const lados = ["Top", "Right", "Bottom", "Left"].map((lado) => ({ lado, w: s[`border${lado}Style`] === "none" ? 0 : parseFloat(s[`border${lado}Width`]), c: s[`border${lado}Color`], tracejada: s[`border${lado}Style`] === "dashed" }));
    const [topo] = lados;
    if (lados.every(({ w, c }) => w && w === topo.w && c === topo.c)) {
      const { hex, a } = cor(topo.c);
      if (a) saida.push(retangulo("border", b.left + topo.w / 2, b.top + topo.w / 2, b.width - topo.w, b.height - topo.w, raio - topo.w / 2, `fill="none" stroke="${hex}" stroke-opacity="${a}" stroke-width="${topo.w}"${topo.tracejada ? ' stroke-dasharray="4 4"' : ""}`));
      return;
    }
    for (const { lado, w, c } of lados) {
      const { hex, a } = cor(c);
      if (!w || !a) continue;
      const deitada = lado === "Top" || lado === "Bottom";
      const x = lado === "Right" ? b.right - w / 2 : b.left + (deitada ? 0 : w / 2), y = lado === "Bottom" ? b.bottom - w / 2 : b.top + (deitada ? w / 2 : 0);
      saida.push(`<path id="${nome("line")}" d="M${n(x)} ${n(y)}${deitada ? `H${n(b.right)}` : `V${n(b.bottom)}`}" fill="none" stroke="${hex}" stroke-opacity="${a}" stroke-width="${w}"/>`);
    }
  }

  function visita(elemento, saida, solto = false) {
    const s = getComputedStyle(elemento), b = elemento.getBoundingClientRect();
    if (s.display === "none" || s.visibility === "hidden" || s.opacity === "0" || elemento.matches(".sr-only, script, style, option")) return;
    if (elemento.parentElement?.matches("details:not([open])") && elemento.tagName !== "SUMMARY") return;
    if (!solto && (elemento.tagName === "DIALOG" || s.position === "fixed" || (s.position === "absolute" && (+s.zIndex >= 10 || elemento.matches("[role=menu]"))))) return void porCima.push(elemento);
    const limite = visivel(elemento.parentElement ?? elemento);
    if (s.display !== "contents" && !solto && b.width && b.height && (b.top >= limite.y1 || b.bottom <= limite.y0 || b.left >= limite.x1)) return;
    if (s.overflow !== "visible" && (b.width < 2 || b.height < 2)) return;
    const dentro = [], raio = (parseFloat(s.borderTopLeftRadius) || 0) * (s.borderTopLeftRadius.endsWith("%") ? b.width / 100 : 1);
    if (elemento.tagName === "DIALOG") {
      const { hex, a } = cor(getComputedStyle(elemento, "::backdrop").backgroundColor);
      dentro.push(retangulo("backdrop", 0, 0, innerWidth, innerHeight, 0, `fill="${hex}" fill-opacity="${a}"`));
    }
    if (elemento.tagName === "svg") {
      const [, , vl, va] = (elemento.getAttribute("viewBox") ?? `0 0 ${b.width} ${b.height}`).split(/\s+/).map(Number), copia = elemento.cloneNode(true), sufixo = `u${++contador}`;
      const originais = [...elemento.querySelectorAll("*")];
      [...copia.querySelectorAll("*")].forEach((peca, i) => {
        peca.removeAttribute("class");
        for (const atributo of ["fill", "stroke", "stop-color"]) if (peca.getAttribute(atributo) === "currentColor") peca.setAttribute(atributo, cor(getComputedStyle(originais[i]).color).hex);
      });
      let miolo = copia.innerHTML.replaceAll(' xmlns="http://www.w3.org/2000/svg"', "");
      [...copia.querySelectorAll("[id]")].forEach(({ id }, i) => (miolo = miolo.replaceAll(`"${id}"`, `"${sufixo}-${i}"`).replaceAll(`#${id})`, `#${sufixo}-${i})`).replaceAll(`"#${id}"`, `"#${sufixo}-${i}"`)));
      const pinta = ["fill", "stroke", "stroke-width", "stroke-linecap", "stroke-linejoin"].filter((atributo) => elemento.hasAttribute(atributo)).map((atributo) => `${atributo}="${elemento.getAttribute(atributo).replace("currentColor", cor(s.color).hex)}"`).join(" ");
      const giro = s.rotate === "none" ? 0 : parseFloat(s.rotate);
      const escala = Math.min(b.width / vl, b.height / va);
      saida.push(`<g id="${nome(vl === 1024 ? "mascot" : "icon")}" transform="translate(${n(b.left)} ${n(b.top)}) scale(${+escala.toFixed(5)})${giro ? ` rotate(${giro} ${vl / 2} ${va / 2})` : ""}" ${pinta}>${miolo}</g>`);
      return;
    }
    if (elemento.tagName === "IMG") {
      saida.push(`<image id="${nome(elemento.alt || "image")}" x="${n(b.left)}" y="${n(b.top)}" width="${n(b.width)}" height="${n(b.height)}" href="${imagens.get(elemento)}"/>`);
      return;
    }
    if (s.display !== "contents" && b.width && b.height) {
      const fundo = cor(s.backgroundColor);
      const alto = solto ? b.height : Math.min(b.bottom, limite.y1) - Math.max(b.top, limite.y0);
      if (fundo.a) dentro.push(retangulo("background", b.left, solto ? b.top : Math.max(b.top, limite.y0), b.width, alto, raio, `fill="${fundo.hex}" fill-opacity="${fundo.a}"`));
      for (const [, tinta, largura] of s.boxShadow.matchAll(/((?:rgb|oklab|oklch|color)a?\([^)]*\)) 0px 0px 0px ([\d.]+)px(?! inset)/g)) {
        const { hex, a } = cor(tinta), w = +largura;
        if (w && a) dentro.push(retangulo("ring", b.left - w / 2, b.top - w / 2, b.width + w, b.height + w, raio + w / 2, `fill="none" stroke="${hex}" stroke-opacity="${a}" stroke-width="${w}"`));
      }
      borda(elemento, b, s, raio, dentro);
    }
    if (elemento.tagName === "SUMMARY" && s.display === "list-item") dentro.push(`<path id="${nome("triangle")}" d="M${n(b.left + 1)} ${n(b.top + b.height / 2 - 4)}l7 4l-7 4Z" fill="${cor(s.color).hex}"/>`);
    if (elemento.tagName === "LI" && s.display === "list-item" && s.listStyleType === "disc") dentro.push(`<circle id="${nome("bullet")}" cx="${n(b.left - 12)}" cy="${n(b.top + parseFloat(s.lineHeight) / 2)}" r="2.5" fill="${cor(s.color).hex}"/>`);
    if (elemento.tagName === "LI" && s.display === "list-item" && s.listStyleType === "decimal") dentro.push(`<text id="${nome("number")}" x="${n(b.left - 5)}" y="${n(b.top + parseFloat(s.lineHeight) / 2 + parseFloat(s.fontSize) * 0.36)}" font-family="Inter" font-size="${n(parseFloat(s.fontSize))}" fill="${cor(s.color).hex}" text-anchor="end">${[...elemento.parentElement.children].indexOf(elemento) + 1}.</text>`);
    for (const filho of elemento.childNodes) {
      if (filho.nodeType === 1) visita(filho, dentro);
      else if (filho.nodeType === 3 && filho.data.trim()) escreve(filho, elemento, dentro);
    }
    const papel = elemento.dataset.nome ?? elemento.getAttribute("aria-label") ?? (elemento.matches("button, a, li, h1, h2, fieldset, label") ? elemento.innerText : null);
    const parte = papel ?? { NAV: "sidebar", MAIN: "content", ASIDE: "side panel", HEADER: "header", FORM: "form", SECTION: "section", DIALOG: "dialog", ARTICLE: "card" }[elemento.tagName];
    const opacidade = +s.opacity < 1 ? ` opacity="${s.opacity}"` : "";
    if (dentro.length && (opacidade || (parte && dentro.length > 1))) saida.push(`<g id="${nome(parte ?? "group")}"${opacidade}>${dentro.join("")}</g>`);
    else saida.push(...dentro);
  }
  visita(document.body, partes);
  while (porCima.length) visita(porCima.shift(), partes, true);
  return { conteudo: partes.join("\n"), fundo: cor(getComputedStyle(document.body).backgroundColor).hex, altura: innerHeight };
}

const ACOES = {
  clica: (texto, onde = "body") => `(() => { const alvo = [...document.querySelectorAll("${onde} button, ${onde} a, ${onde} summary")].find((e) => (e.getAttribute("aria-label") ?? e.innerText).trim().startsWith(${JSON.stringify(texto)})); if (!alvo) throw Error("não achei ${texto}"); alvo.focus(); alvo.click(); })()`,
  menu: (agente) => `(() => { const alvo = [...document.querySelectorAll("nav button, nav summary")].find((e) => (e.getAttribute("aria-label") ?? "").includes(${JSON.stringify(agente)})); if (!alvo) throw Error("sem menu"); alvo.focus(); alvo.click(); })()`,
};

/** Os avatares são pequenos e redondos: usa o próprio desenho, recortado em círculo. */
const AVATARES = `Promise.all([...document.querySelectorAll(".agent-avatar canvas")].map(async (c) => {
  const lado = c.width, r = Object.assign(document.createElement("canvas"), { width: lado, height: lado }), g = r.getContext("2d");
  g.arc(lado / 2, lado / 2, lado / 2, 0, 7); g.clip(); g.drawImage(c, 0, 0);
  const foto = Object.assign(new Image(), { alt: "avatar", src: r.toDataURL("image/png") });
  await foto.decode(); foto.style.cssText = c.style.cssText; c.replaceWith(foto);
}))`;

/** Troca cada desenho 3D por uma foto dele, com o fundo e as sombras que o CSS põe em volta. */
async function copia3d(manda, js) {
  await js(AVATARES);
  const total = await js(`(() => { window.quadros = [...document.querySelectorAll("canvas")].map((c) => c.closest(".overflow-hidden.bg-linear-to-b") ?? c); return quadros.length; })()`);
  for (let i = 0; i < total; i++) {
    const clip = await js(`(() => { const q = quadros[${i}], b = q.getBoundingClientRect(); q.querySelectorAll("ul").forEach((e) => (e.style.visibility = "hidden")); return { x: b.left, y: b.top, width: b.width, height: b.height, scale: 2 }; })()`);
    const { data } = await manda("Page.captureScreenshot", { format: "png", clip });
    await js(`(async () => {
      const q = quadros[${i}], foto = new Image();
      foto.alt = "penguin"; foto.src = "data:image/png;base64,${data}"; await foto.decode();
      if (q.tagName === "CANVAS") { foto.style.cssText = "display:block;width:${clip.width}px;height:${clip.height}px"; q.replaceWith(foto); return; }
      foto.style.cssText = "position:absolute;inset:0;width:100%;height:100%";
      q.prepend(foto); q.querySelectorAll("ul").forEach((e) => (e.style.visibility = ""));
    })()`);
  }
}

async function gera([arquivo, caminho, mudancas = {}, acoes = [], [LARGURA, ALTURA] = JANELA]) {
  const { manda, js, fecha } = await abreAba();
  const tamanho = (height) => manda("Emulation.setDeviceMetricsOverride", { width: LARGURA, height, deviceScaleFactor: 1, mobile: false });
  await tamanho(ALTURA);
  await manda("Page.enable");
  await manda("Page.addScriptToEvaluateOnNewDocument", { source: `(${prepara})(${AGORA}, ${JSON.stringify({ ...BASE, ...mudancas })});\n${SCRIPT}` });
  await manda("Page.navigate", { url: endereco + caminho });
  await espera(2200);
  for (const [acao, ...valores] of acoes) {
    if (acao === "escreve") {
      await js(`(() => { const campo = document.querySelector(${JSON.stringify(valores[0])}); campo.focus(); campo.select(); })()`);
      await manda("Input.insertText", { text: valores[1] });
    } else if (acao === "passa") {
      const [x, y] = await js(`(() => { const b = [...document.querySelectorAll("nav a")].find((e) => e.innerText.trim() === ${JSON.stringify(valores[0])}).getBoundingClientRect(); return [b.left + 40, b.top + b.height / 2]; })()`);
      await manda("Input.dispatchMouseEvent", { type: "mouseMoved", x, y });
    } else if (acao === "inteira") {
      await tamanho(ALTURA + (await js(`Math.max(0, ...[...document.querySelectorAll("*")].filter((e) => /auto|scroll/.test(getComputedStyle(e).overflowY) && e.tagName !== "TEXTAREA").map((e) => e.scrollHeight - e.clientHeight))`)));
    } else if (acao === "espera") await espera(valores[0]);
    else if (acao === "monta") await js(`(${valores[0]})()`);
    else await js(ACOES[acao](...valores));
    await espera(700);
  }
  const foto = await manda("Page.captureScreenshot", { format: "png" });
  await copia3d(manda, js);
  const semResposta = await js("window.semResposta");
  const { conteudo, fundo, altura } = await js(`(${desenha})()`);
  const total = altura + BARRA;
  const janela = `<g id="Mac-window"><circle id="close" cx="20" cy="14" r="6" fill="#FF5F57"/><circle id="minimize" cx="40" cy="14" r="6" fill="#FEBC2E"/><circle id="zoom" cx="60" cy="14" r="6" fill="#28C840"/><text id="title" x="${LARGURA / 2}" y="18.5" font-family="Inter" font-size="13" font-weight="600" fill="#DDDDDD" text-anchor="middle">CubeTrail</text></g>`;
  writeFileSync(new URL(`${arquivo}.svg`, AQUI), `<svg xmlns="http://www.w3.org/2000/svg" width="${LARGURA}" height="${total}" viewBox="0 0 ${LARGURA} ${total}"><rect id="window" width="${LARGURA}" height="${total}" fill="${fundo}"/>${janela}<g id="App" transform="translate(0 ${BARRA})">${conteudo}</g></svg>\n`);
  mkdirSync(new URL("real/", AQUI), { recursive: true });
  writeFileSync(new URL(`real/${arquivo}.png`, AQUI), Buffer.from(foto.data, "base64"));
  console.log(arquivo, total, semResposta.length ? `sem resposta: ${semResposta.join(" ")}` : "");
  await fecha();
}

const filtro = process.argv[2] ?? "";
const fila = CENAS.filter(([arquivo]) => arquivo.startsWith(filtro));
await Promise.all(Array.from({ length: 4 }, async () => {
  while (fila.length) {
    const cena = fila.shift();
    await gera(cena).catch((erro) => console.log("FALHOU", cena[0], erro.message.slice(0, 300)));
  }
}));
chrome.kill();
servidor.close();
process.exit();
