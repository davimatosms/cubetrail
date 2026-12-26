// O acampamento e os retratos, desenhados pela placa de vídeo.
import * as T from "three";
import { ImprovedNoise } from "three/addons/math/ImprovedNoise.js";
import { CORES, criaPinguim, malha, material } from "./pinguim.js";

const PI = Math.PI, N = new ImprovedNoise();
const ruido = (x, y, oitavas = 4, z = 3.7) => { let a = 0.5, s = 0, f = 1; for (let i = 0; i < oitavas; i++) { s += a * N.noise(x * f, y * f, z + i * 7); f *= 2.03; a *= 0.5; } return s; };
const CHAO = (x, z) => ruido(x * 0.16, z * 0.2) * 0.35;

function renderizador(largura, altura, nitidez) {
  const r = new T.WebGLRenderer({ antialias: true, alpha: true, preserveDrawingBuffer: true, powerPreference: "low-power" });
  r.setPixelRatio(nitidez); r.setSize(largura, altura);
  r.toneMapping = T.NeutralToneMapping; r.shadowMap.enabled = true; r.shadowMap.type = T.PCFSoftShadowMap;
  return r;
}
/** Luz de estúdio em volta: dá volume e reflexos macios. */
function ambiente(r, forca) {
  const c = new T.Scene(), painel = (cor, i, p, w, h) => { const q = new T.Mesh(new T.PlaneGeometry(w, h), new T.MeshBasicMaterial({ color: new T.Color(cor).multiplyScalar(i), side: T.DoubleSide })); q.position.set(...p); q.lookAt(0, 0, 0); c.add(q); };
  c.background = new T.Color("#39466f").multiplyScalar(forca);
  painel("#dfe8ff", 5 * forca, [-5, 7, 5], 6, 5); painel("#ffd9b0", 3 * forca, [7, 2, 4], 4, 6); painel("#8fb0ff", 4 * forca, [0, 5, -8], 10, 3);
  const g = new T.PMREMGenerator(r), t = g.fromScene(c, 0.05).texture;
  g.dispose();
  return t;
}
function luz(cor, i, p, alcance) {
  const l = new T.DirectionalLight(cor, i);
  l.position.set(...p); l.castShadow = true; l.shadow.mapSize.set(2048, 2048); l.shadow.radius = 6; l.shadow.bias = -0.0004; l.shadow.normalBias = 0.03;
  Object.assign(l.shadow.camera, { left: -alcance, right: alcance, top: alcance * 0.7, bottom: -alcance * 0.7, near: 1, far: 60 });
  return l;
}
function terreno(largura, fundo, nx, nz, altura, mat) {
  const g = new T.PlaneGeometry(largura, fundo, nx, nz); g.rotateX(-PI / 2);
  const P = g.attributes.position; for (let i = 0; i < P.count; i++) P.setY(i, altura(P.getX(i), P.getZ(i)));
  g.computeVertexNormals();
  const m = new T.Mesh(g, mat); m.receiveShadow = true;
  return m;
}
function pinheiro(h, neve, verde) {
  const g = new T.Group(); g.add(malha(new T.CylinderGeometry(0.12, 0.17, 0.7, 14), material("#5a3a28", { roughness: 0.9 }), [0, 0.3, 0]));
  for (let i = 0; i < 4; i++) { const r = 1 - i * 0.2, y = 0.95 + i * 0.6; g.add(malha(new T.ConeGeometry(r, 1.05, 22), verde, [0, y, 0]), malha(new T.ConeGeometry(r * 0.86, 0.62, 22), neve, [0, y + 0.26, 0])); }
  g.scale.setScalar(h); return g;
}
function barraca() {
  const g = new T.Group(), forma = new T.Shape(); forma.moveTo(-1.7, 0); forma.quadraticCurveTo(-0.75, 0.9, 0, 2.3); forma.quadraticCurveTo(0.75, 0.9, 1.7, 0); forma.closePath();
  const tecido = material("#f0703c", { roughness: 0.75, sheen: 0.4, side: T.DoubleSide }), porta = new T.Shape(); porta.moveTo(-0.62, 0); porta.quadraticCurveTo(-0.28, 0.8, 0, 1.5); porta.quadraticCurveTo(0.28, 0.8, 0.62, 0); porta.closePath();
  g.add(malha(new T.ExtrudeGeometry(forma, { depth: 2.6, bevelEnabled: true, bevelSize: 0.06, bevelThickness: 0.06, bevelSegments: 4, curveSegments: 24 }), tecido, [0, 0, -2.6]), malha(new T.ShapeGeometry(porta, 24), new T.MeshBasicMaterial({ color: "#ffc874" }), [0, 0.02, 0.08]));
  const l = new T.PointLight("#ffb45c", 14, 7, 1.8); l.position.set(0, 0.8, 1.1); g.add(l);
  return g;
}
function fogueira() {
  const g = new T.Group(), lenha = material("#6b4028", { roughness: 0.9 }), chamas = [];
  for (let i = 0; i < 5; i++) g.add(malha(new T.CapsuleGeometry(0.1, 0.85, 8, 14), lenha, [0, 0.16, 0], [PI / 2 - 0.25, 0, (i / 5) * PI * 2]));
  for (let i = 0; i < 8; i++) { const a = (i / 8) * PI * 2; g.add(malha(new T.DodecahedronGeometry(0.17, 1), material("#8d95ab", { roughness: 0.95 }), [Math.cos(a) * 0.72, 0.08, Math.sin(a) * 0.72])); }
  for (const [cor, r, h, i] of [["#ff5a12", 0.4, 1.3, 1], ["#ff9a1f", 0.29, 0.95, 1.05], ["#ffe48a", 0.17, 0.58, 1.1]]) { const pts = Array.from({ length: 16 }, (_, k) => new T.Vector2(Math.max(0.001, Math.sin((k / 15) ** 0.62 * PI) * r), (k / 15) * h)), c = new T.Mesh(new T.LatheGeometry(pts, 28), new T.MeshBasicMaterial({ color: new T.Color(cor).multiplyScalar(i), transparent: true, opacity: 0.92, fog: false, depthWrite: false, toneMapped: false })); c.renderOrder = i; c.position.y = 0.18; c.position.z = chamas.length * 0.1; chamas.push(c); g.add(c); }
  const l = new T.PointLight("#ff8a35", 26, 12, 1.7); l.position.set(0, 0.95, 0.4); g.add(l);
  return { g, anima(t) { chamas.forEach((c, i) => { c.scale.set(1 + Math.sin(t * 9 + i * 2) * 0.08, 1 + Math.sin(t * 7 + i) * 0.13, 1); c.rotation.z = Math.sin(t * 5 + i) * 0.05; }); l.intensity = 26 + Math.sin(t * 11) * 4 + Math.sin(t * 17.3) * 3; } };
}
function ceu() {
  const tela = Object.assign(document.createElement("canvas"), { width: 1024, height: 512 }), g = tela.getContext("2d"), d = g.createLinearGradient(0, 0, 0, 512);
  [[0, "#070b1d"], [0.45, "#142250"], [0.78, "#3a4f92"], [1, "#6f86c9"]].forEach(([p, c]) => d.addColorStop(p, c)); g.fillStyle = d; g.fillRect(0, 0, 1024, 512);
  g.globalCompositeOperation = "lighter"; g.filter = "blur(22px)";
  for (const [cor, y, a] of [["rgba(64,224,190,.34)", 190, 34], ["rgba(120,110,255,.30)", 150, 46]]) { g.strokeStyle = cor; g.lineWidth = 46; g.beginPath(); for (let x = -20; x <= 1044; x += 12) g.lineTo(x, y + Math.sin(x / 150) * a + Math.sin(x / 67) * 12); g.stroke(); }
  g.filter = "none"; for (let i = 0; i < 170; i++) { g.fillStyle = `rgba(255,255,255,${0.25 + (i % 7) / 10})`; g.beginPath(); g.arc((i * 0.618034 % 1) * 1024, (i * 0.754878 % 1) * 330, i % 9 ? 0.8 : 1.5, 0, 7); g.fill(); }
  return Object.assign(new T.CanvasTexture(tela), { colorSpace: T.SRGBColorSpace });
}

/** Cena viva. `equipe` é uma lista de {color, accessory, state}. */
export function acampamento(largura, altura, equipe, nitidez = Math.min(2, window.devicePixelRatio || 1)) {
  const r = renderizador(largura, altura, nitidez), c = new T.Scene(), duas = equipe.length > 6, porFila = duas ? Math.ceil(equipe.length / 2) : equipe.length;
  const degrau = (z) => (duas ? T.MathUtils.smoothstep(-z, -0.6, 3.2) * 3.5 : 0), chao = (x, z) => CHAO(x, z) + degrau(z);
  const passo = duas ? 4.2 : 3.55, larg = Math.max(15.6, passo * (porFila + 0.35)), fov = 17, aspecto = largura / altura, dist = larg / 2 / (Math.tan((fov * PI) / 360) * aspecto);
  c.environment = ambiente(r, 0.7); c.environmentIntensity = 0.95; c.fog = new T.Fog("#3f5397", dist + 4, dist + 75);
  const k = new T.PerspectiveCamera(fov, aspecto, 0.1, 200), base = duas ? 2.95 : 1.55; k.position.set(0, duas ? 6.4 : 2.7, dist); k.lookAt(0, base, 0); k.updateMatrixWorld();
  c.background = ceu(); c.add(luz("#d3dfff", 1.9, [-7, 11, 15], larg * 0.75), new T.HemisphereLight("#9db2ff", "#55649c", 1.0));
  const neve = material("#8c9fdb", { roughness: 0.86, sheen: 0.4, sheenColor: new T.Color("#bcd0ff") }), verde = material("#1f5a55", { roughness: 0.9 });
  c.add(terreno(90, 60, 200, 130, (x, z) => chao(x, z) + (z < -9 ? (z + 9) * 0.045 : 0), neve));
  const cume = (x, z, cx, cz, r, h) => Math.max(0, 1 - Math.hypot((x - cx) / r, (z - cz) / (r * 0.8))) ** 1.15 * h;
  const pico = (x, z) => { const h = Math.max(cume(x, z, -13, -40, 13, 9.6), cume(x, z, -3.5, -45, 10, 6.4), cume(x, z, 11, -41, 14, 10.8), cume(x, z, 24, -44, 12, 7.5), cume(x, z, -27, -44, 13, 8)); return h - 0.6 + Math.min(1, h / 3) * (0.9 - Math.abs(ruido(x * 0.3 + 9, z * 0.3, 5)) * 4.2); };
  const serra = terreno(100, 30, 360, 120, (x, z) => pico(x, z - 42), new T.MeshStandardMaterial({ vertexColors: true, roughness: 0.95 })), P = serra.geometry.attributes.position, K = serra.geometry.attributes.normal, tinta = new Float32Array(P.count * 3), rocha = new T.Color("#2f4180"), gelada = new T.Color("#c3d1fb"), q = new T.Color();
  for (let i = 0; i < P.count; i++) { const y = P.getY(i), f = Math.min(1, Math.max(0, (y - 2.6 + ruido(P.getX(i) * 0.5, P.getZ(i) * 0.5) * 3) / 2.2)) * Math.min(1, Math.max(0, (K.getY(i) - 0.35) * 4)); q.copy(rocha).lerp(gelada, f).toArray(tinta, i * 3); }
  serra.geometry.setAttribute("color", new T.BufferAttribute(tinta, 3)); serra.position.set(0, degrau(-9), -42); serra.receiveShadow = false; c.add(serra);
  for (const [x, z, h] of [[-12.5, -8, 1.45], [-10.2, -11, 1.15], [-7, -14, 1.2], [-3.2, -15, 1], [3.5, -14.5, 1.1], [12.6, -9, 1.5], [10.4, -13, 1.2], [15, -12, 1.4], [-15.5, -12, 1.5]]) { const p = pinheiro(h, neve, verde); p.position.set(x * (duas ? 1.25 : 1), chao(x, z) + 0.15, z); p.rotation.y = x; c.add(p); }
  const tenda = barraca(); tenda.position.set(duas ? 6.6 : 5.1, 0.05 + degrau(-9) , duas ? -9 : -4.4); tenda.rotation.y = -0.38; c.add(tenda);
  const fogo = fogueira(); fogo.g.position.set(!duas && equipe.length % 2 ? passo / 2 : 0, chao(0, duas ? -6.6 : -2.1), duas ? -6.6 : -2.1); c.add(fogo.g);
  const flocos = new Float32Array(260 * 3); for (let i = 0; i < 260; i++) flocos.set([(i * 0.618 % 1 - 0.5) * larg * 1.3, (i * 0.7548 % 1) * 9, (i * 0.5698 % 1) * 14 - 9], i * 3);
  const g = new T.BufferGeometry(); g.setAttribute("position", new T.BufferAttribute(flocos, 3)); const nevando = new T.Points(g, new T.PointsMaterial({ color: "#fff", size: 0.055, transparent: true, opacity: 0.75, depthWrite: false })); c.add(nevando);
  const time = equipe.map((a, i) => {
    const p = criaPinguim(a), atras = duas && i < porFila, coluna = duas && !atras ? i - porFila : i, n = duas ? porFila : equipe.length;
    const x = (coluna - (n - 1) / 2) * passo, z = duas ? (atras ? -4.4 : 2.6) : -Math.abs(x) * 0.05 + 0.4;
    p.raiz.position.set(x, chao(x, z) - 0.03, z); p.raiz.rotation.y = -x * 0.03; p.muda(a.state, -9); p.anima(0, Infinity); c.add(p.raiz); return p;
  });
  return {
    tela: r.domElement, time,
    desenha(t, dt) {
      fogo.anima(t); time.forEach((p) => p.anima(t, dt));
      for (let i = 0; i < 260; i++) { const q = flocos, j = i * 3; q[j + 1] = ((i * 0.7548 % 1) * 11 - t * (0.35 + (i % 5) * 0.07)) % 11; if (q[j + 1] < 0) q[j + 1] += 11; q[j] = (i * 0.618 % 1 - 0.5) * larg * 1.3 + Math.sin(t * 0.6 + i) * 0.25; }
      g.attributes.position.needsUpdate = true; r.render(c, k);
    },
    /** Onde escrever o nome de cada agente, em pontos da tela. */
    pes: () => time.map(({ raiz }) => { const p = raiz.position.clone().add(new T.Vector3(0, -0.12, 1.05)).project(k); return [((p.x + 1) / 2) * largura, ((1 - p.y) / 2) * altura]; }),
    fecha() { r.dispose(); r.forceContextLoss(); },
  };
}

/** Um pinguim sozinho, com fundo transparente ou no bloco de gelo do ícone. */
export function retrato(largura, altura, nitidez = 2) {
  const r = renderizador(largura, altura, nitidez), env = ambiente(r, 1);
  return {
    tela: r.domElement,
    monta(agente, estado, { busto = false } = {}) {
      const c = new T.Scene(), p = criaPinguim(agente, { comCachecol: !busto && agente.accessory !== "bowtie" }); c.environment = env; c.environmentIntensity = 0.95;
      c.add(luz("#fff3e2", 2.4, [-5, 9, 9], 5), p.raiz);
      if (!busto) { const s = new T.Mesh(new T.PlaneGeometry(20, 20), new T.ShadowMaterial({ opacity: 0.4 })); s.rotation.x = -PI / 2; s.receiveShadow = true; c.add(s); }
      const k = new T.PerspectiveCamera(busto ? 20 : 20, largura / altura, 0.1, 60); k.position.set(0, busto ? 2.05 : 2.3, busto ? 7.4 : 13.2); k.lookAt(0, busto ? 1.72 : 1.62, 0);
      p.muda(estado, -9); p.anima(0, Infinity);
      return { desenha(t, dt) { p.anima(t, dt); r.render(c, k); }, muda: p.muda, pinguim: p };
    },
    fecha() { r.dispose(); r.forceContextLoss(); },
  };
}
export const gelo = (cor) => `linear-gradient(135deg, ${CORES[cor][0]}, ${CORES[cor][1]})`;
