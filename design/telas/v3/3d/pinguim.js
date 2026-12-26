// Pinguim 3D articulado: qualquer cor e acessório do app, com os seis estados.
import * as T from "three";
import { RoundedBoxGeometry } from "three/addons/geometries/RoundedBoxGeometry.js";

const PI = Math.PI, ESFERA = new T.SphereGeometry(1, 48, 32), LARANJA = "#ff9a3d";
const suave = (a, b, x) => { const t = Math.min(1, Math.max(0, (x - a) / (b - a))); return t * t * (3 - 2 * t); };
const largura = (y) => 1 + 0.15 * suave(0.35, -0.75, y) - 0.05 * suave(0.2, 0.95, y);
const v = (...p) => new T.Vector3(...p);
export const material = (color, mais = {}) => new T.MeshPhysicalMaterial({ color, roughness: 0.5, ...mais });
export function malha(forma, mat, p = [0, 0, 0], r = [0, 0, 0], s = [1, 1, 1]) {
  const m = new T.Mesh(forma, mat);
  m.position.set(...p); m.rotation.set(...r); m.scale.set(...s); m.castShadow = m.receiveShadow = true;
  return m;
}
const capsula = (raio, altura) => new T.CapsuleGeometry(raio, altura, 10, 20);
const tubo = (pontos, raio) => new T.TubeGeometry(new T.CatmullRomCurve3(pontos.map((p) => v(...p))), 60, raio, 14);
const la = (cor) => material(cor, { roughness: 0.9, sheen: 0.7, sheenColor: new T.Color("#fff").lerp(new T.Color(cor), 0.5) });

export const CORES = {
  lime: ["#8ccf2e", "#4f8f10", "#ff7a4e"], violet: ["#8a78ff", "#5540d8", "#ffb52e"], blue: ["#3a92ff", "#1656d6", "#ff8f3f"],
  teal: ["#2cc7ab", "#0c8474", "#8a4fd0"], pink: ["#ff86b5", "#d84486", "#3dbfae"], red: ["#f2665a", "#b9322b", "#ffd05c"], ice: ["#aebfee", "#5f78b8", "#ff5a4e"],
};

/** Corpo em peça única. O rosto e a barriga são pintados ponto a ponto, com borda macia. */
function pinta(cor) {
  const L = 1024, A = 512, tela = Object.assign(document.createElement("canvas"), { width: L, height: A }), g = tela.getContext("2d"), im = g.createImageData(L, A);
  const base = new T.Color(cor).convertLinearToSRGB(), c = [base.r * 255, base.g * 255, base.b * 255], p = v();
  for (let j = 0; j < A; j++) for (let i = 0; i < L; i++) {
    const th = (j / A) * PI, ph = (i / L) * 2 * PI;
    p.set(-Math.cos(ph) * Math.sin(th), Math.cos(th), Math.sin(ph) * Math.sin(th));
    const x = Math.abs(p.x), y = p.y;
    const olhos = Math.hypot((x - 0.24) / 0.37, (y - 0.42) / 0.37), bochecha = Math.hypot(x / 0.56, (y - 0.24) / 0.29), barriga = Math.hypot(x / 0.68, (y + 0.52) / 0.55);
    const m = p.z > 0 ? 1 - suave(0.95, 1.03, Math.min(olhos, bochecha, barriga)) : 0, k = (j * L + i) * 4, topo = 1 + 0.1 * y;
    [255, 252, 246].forEach((claro, n) => (im.data[k + n] = Math.min(255, c[n] * topo) * (1 - m) + claro * m));
    im.data[k + 3] = 255;
  }
  g.putImageData(im, 0, 0);
  return Object.assign(new T.CanvasTexture(tela), { colorSpace: T.SRGBColorSpace, anisotropy: 8 });
}
const CORPO = (() => {
  const g = new T.SphereGeometry(1, 96, 64), P = g.attributes.position;
  for (let i = 0; i < P.count; i++) { const y = P.getY(i), w = largura(y); P.setXYZ(i, P.getX(i) * w, y * 1.24, P.getZ(i) * w * 0.96); }
  g.computeVertexNormals();
  return g;
})();
/** Ponto na frente do corpo, um pouco para fora. */
const frente = (x, y, fora = 0) => { const h = y / 1.24, w = largura(h); return [x, y, Math.sqrt(Math.max(0, 1 - h * h - (x / w) ** 2)) * w * 0.96 + fora]; };

const ACESSORIOS = {
  none: () => {},
  beret: (g) => { const m = la("#23243a"), b = new T.Group(); b.add(malha(ESFERA, m, [0, 0, 0], [0, 0, 0], [0.8, 0.22, 0.78]), malha(new T.TorusGeometry(0.56, 0.075, 20, 60), m, [-0.05, -0.13, 0], [PI / 2, 0, 0]), malha(capsula(0.035, 0.12), m, [0.02, 0.25, 0], [0, 0, -0.3])); b.position.set(0.08, 1.15, -0.02); b.rotation.set(-0.12, 0, -0.16); g.add(b); },
  headphones: (g) => { const m = material("#20222f", { roughness: 0.32, clearcoat: 0.8 }), arco = Array.from({ length: 31 }, (_, i) => [Math.cos((PI * i) / 30) * 1.06, 0.42 + Math.sin((PI * i) / 30) * 0.82, 0]); g.add(malha(tubo(arco, 0.068), m)); for (const l of [-1, 1]) g.add(malha(new T.CylinderGeometry(0.27, 0.27, 0.19, 48), m, [l * 1.05, 0.4, 0], [0, 0, PI / 2]), malha(new T.TorusGeometry(0.2, 0.08, 20, 48), material("#3b3e55", { roughness: 0.9 }), [l * 0.96, 0.4, 0], [0, PI / 2, 0]), malha(new T.CylinderGeometry(0.13, 0.13, 0.03, 40), material("#5cc4ff", { emissive: "#2f9bff", emissiveIntensity: 1.2 }), [l * 1.15, 0.4, 0], [0, 0, PI / 2])); },
  glasses: (g) => { const m = material("#171926", { roughness: 0.22, clearcoat: 1 }); for (const l of [-1, 1]) { const c = frente(l * 0.275, 0.5, 0.1); g.add(malha(new T.TorusGeometry(0.24, 0.036, 20, 64), m, c, [-0.14, l * 0.2, 0]), malha(tubo([[c[0] + l * 0.22, c[1], c[2] - 0.03], frente(l * 0.74, 0.54, 0.05), frente(l * 0.9, 0.55, 0.02)], 0.026), m)); } g.add(malha(capsula(0.028, 0.07), m, frente(0, 0.53, 0.07), [0, 0, PI / 2])); },
  hardhat: (g) => { const m = material("#ffc22e", { roughness: 0.3, clearcoat: 0.8 }), b = new T.Group(); b.add(malha(new T.SphereGeometry(0.8, 64, 40, 0, PI * 2, 0, PI / 2), m, [0, 0, 0], [0, 0, 0], [1, 0.86, 1]), malha(new T.CylinderGeometry(0.92, 0.94, 0.07, 72), m, [0, 0, 0.05])); for (const d of [-0.22, 0, 0.22]) b.add(malha(new T.TorusGeometry(0.72, 0.055, 16, 60, PI), m, [d, 0, 0], [0, PI / 2, 0], [1, 0.93, 1])); b.add(malha(new T.CylinderGeometry(0.16, 0.13, 0.15, 40), material("#2b2d3d"), [0, 0.28, 0.8], [PI / 2 - 0.1, 0, 0]), malha(new T.CylinderGeometry(0.12, 0.12, 0.03, 40), material("#fff6cf", { emissive: "#ffe9a0", emissiveIntensity: 2 }), [0, 0.29, 0.88], [PI / 2 - 0.1, 0, 0])); b.position.set(0, 0.98, -0.03); b.rotation.x = -0.12; g.add(b); },
  gradcap: (g) => { const m = la("#262840"), b = new T.Group(); b.add(malha(new T.CylinderGeometry(0.62, 0.7, 0.32, 48), m), malha(new RoundedBoxGeometry(1.45, 0.07, 1.45, 5, 0.03), m, [0, 0.2, 0], [0, PI / 4, 0]), malha(ESFERA, material("#ffc94a"), [0, 0.26, 0], [0, 0, 0], [0.07, 0.04, 0.07]), malha(tubo([[0, 0.26, 0], [0.5, 0.27, 0.3], [0.8, 0.2, 0.42], [0.83, -0.16, 0.44]], 0.022), material("#ffc94a")), malha(capsula(0.055, 0.14), material("#ffc94a"), [0.83, -0.24, 0.44])); b.position.set(0, 1.13, 0); b.rotation.set(-0.06, 0, -0.1); g.add(b); },
  bowtie: (g) => { const m = material("#5b40ea", { roughness: 0.55, sheen: 0.6 }), c = frente(0, -0.05, 0.1); for (const l of [-1, 1]) g.add(malha(ESFERA, m, [c[0] + l * 0.2, c[1], c[2]], [0, l * 0.3, l * 0.12], [0.19, 0.15, 0.08]), malha(ESFERA, m, [c[0] + l * 0.3, c[1], c[2] - 0.03], [0, l * 0.3, 0], [0.09, 0.19, 0.07])); g.add(malha(ESFERA, material("#8a75ff"), [c[0], c[1], c[2] + 0.05], [0, 0, 0], [0.085, 0.1, 0.08])); },
};

function cachecol(cor) {
  const m = la(cor), g = new T.Group(), anel = malha(new T.TorusGeometry(1, 0.1, 20, 90), m, [0, -0.1, 0], [PI / 2 + 0.1, 0, 0], [1.045, 1, 1.9]);
  g.add(anel, malha(ESFERA, m, [0.42, -0.2, 0.98], [0, 0.35, 0], [0.17, 0.19, 0.12]));
  for (const [x, r, l] of [[0.36, 0.12, 0.3], [0.52, -0.16, 0.24]]) g.add(malha(capsula(0.1, l), m, [x, -0.46, 0.99], [0.05, 0.35, r], [1.05, 1, 0.5]));
  return g;
}
function notebook() {
  const g = new T.Group(), m = material("#d4daea", { roughness: 0.3, metalness: 0.3 });
  g.add(malha(new RoundedBoxGeometry(1.15, 0.05, 0.74, 6, 0.025), m), malha(new RoundedBoxGeometry(1.15, 0.76, 0.045, 6, 0.022), m, [0, 0.38, 0.4], [0.16, 0, 0]), malha(new T.OctahedronGeometry(0.1), material("#5cc4ff", { emissive: "#2f9bff", emissiveIntensity: 1 }), [0, 0.4, 0.435], [0.16, 0.78, 0], [1, 1, 0.2]));
  g.position.set(0, -0.66, 1.3);
  return g;
}
function caneca() {
  const g = new T.Group(), m = material("#fff4e2", { roughness: 0.35, clearcoat: 0.6 });
  g.add(malha(new T.CylinderGeometry(0.2, 0.18, 0.36, 40), m), malha(new T.TorusGeometry(0.11, 0.035, 14, 36), m, [0.22, 0, 0]), malha(new T.CylinderGeometry(0.17, 0.17, 0.02, 36), material("#6b3a1c", { roughness: 0.3 }), [0, 0.175, 0]));
  g.position.set(0, -0.36, 1.32);
  return g;
}

// Mãos em relação ao corpo, do lado direito do pinguim. O outro lado é espelhado.
const SOLTA = [1.2, -0.52, 0.18];
export const POSES = {
  idle: { maos: [[0.24, -0.4, 1.24], [0.24, -0.4, 1.24]], olhar: [0, 0], bico: 0.4, objeto: "caneca" },
  thinking: { maos: [SOLTA, [0.26, 0.02, 1.2]], olhar: [0.9, 1.2], bico: 0, tomba: 0.09, ideia: 1 },
  working: { maos: [[0.5, -0.58, 1.2], [0.5, -0.58, 1.2]], olhar: [0, -1], bico: 0.35, inclina: 0.07, objeto: "notebook" },
  waiting: { maos: [SOLTA, [1.42, 1.05, 0.4]], olhar: [0, 0.1], bico: 0.85, tomba: -0.09, inclina: 0.06 },
  done: { maos: [[1.36, 1.12, 0.25], [1.36, 1.12, 0.25]], olhar: [0, 0], bico: 1, feliz: 1 },
  error: { maos: [[1.08, -0.72, 0.42], [1.08, -0.72, 0.42]], olhar: [0, -1.1], bico: 0, inclina: 0.13, triste: 1 },
};

export function criaPinguim({ color, accessory }, { comCachecol = accessory !== "bowtie" } = {}) {
  const [claro, escuro, lenco] = CORES[color], raiz = new T.Group(), corpo = new T.Group(), rosto = new T.Group();
  const pele = new T.MeshPhysicalMaterial({ map: pinta(claro), roughness: 0.52, sheen: 0.7, sheenRoughness: 0.45, sheenColor: new T.Color("#dfe8ff"), emissive: "#ffffff", emissiveIntensity: 0.1 });
  pele.emissiveMap = pele.map;
  const asa = material(escuro, { roughness: 0.55, sheen: 0.5, sheenColor: new T.Color(claro) }), preto = material("#0b0d18", { roughness: 0.08, clearcoat: 1 }), brilho = new T.MeshBasicMaterial({ color: "#fff" }), bicoMat = material(LARANJA, { roughness: 0.38, clearcoat: 0.4 });
  raiz.add(corpo); corpo.position.y = 1.275; corpo.add(malha(CORPO, pele), rosto);

  const olhos = [-1, 1].map((l) => {
    const g = new T.Group(), aberto = new T.Group(), feliz = malha(new T.TorusGeometry(0.115, 0.028, 12, 30, PI), preto, [0, -0.05, 0.04]);
    aberto.add(malha(ESFERA, preto, [0, 0, 0], [0, 0, 0], [0.118, 0.17, 0.06]), malha(ESFERA, brilho, [0.04, 0.065, 0.052], [0, 0, 0], [0.038, 0.047, 0.014]), malha(ESFERA, brilho, [-0.038, -0.07, 0.05], [0, 0, 0], [0.018, 0.021, 0.009]));
    g.add(aberto, feliz); g.rotation.set(-0.25, l * 0.3, 0); rosto.add(g);
    return { l, g, aberto, feliz };
  });
  const bochecha = material("#ff9db5", { roughness: 0.85, transparent: true, opacity: 0.8 });
  const sobr = [-1, 1].map((l) => { const s = malha(capsula(0.034, 0.17), asa, frente(l * 0.29, 0.77, 0.03), [-0.45, l * 0.3, PI / 2 - l * 0.42]); rosto.add(malha(ESFERA, bochecha, frente(l * 0.5, 0.25, -0.01), [-0.1, l * 0.62, 0], [0.105, 0.064, 0.014]), s); return s; });
  const m = frente(0, 0.335, 0.05), boca = malha(ESFERA, material("#7a1f33"), [m[0], m[1] - 0.06, m[2] - 0.05]), baixo = malha(ESFERA, material("#f07f26", { roughness: 0.4 }), [m[0], m[1] - 0.06, m[2] - 0.035]);
  rosto.add(malha(ESFERA, bicoMat, m, [0.12, 0, 0], [0.155, 0.078, 0.175]), boca, baixo);

  const asas = [-1, 1].map((l) => { const a = malha(ESFERA, asa); corpo.add(a); return { l, a, mao: v(l * SOLTA[0], SOLTA[1], SOLTA[2]) }; });
  const pes = [-1, 1].map((l) => { const p = new T.Group(); for (const d of [-1, 0, 1]) p.add(malha(ESFERA, bicoMat, [d * 0.12, 0, -Math.abs(d) * 0.05], [0, d * 0.25, 0], [0.1, 0.075, 0.27])); p.position.set(l * 0.4, 0.075, 0.6); raiz.add(p); return p; });
  ACESSORIOS[accessory](corpo);
  if (comCachecol) corpo.add(cachecol(lenco));
  const objetos = { notebook: notebook(), caneca: caneca() }; corpo.add(...Object.values(objetos));
  const ideia = new T.Group(), nuvem = material("#fff", { roughness: 0.9, emissive: "#8fa6ff", emissiveIntensity: 0.25 });
  ideia.add(malha(ESFERA, nuvem, [0.92, 1.2, 0.2], [0, 0, 0], [0.08, 0.08, 0.08]), malha(ESFERA, nuvem, [1.08, 1.42, 0.2], [0, 0, 0], [0.13, 0.13, 0.13]));
  for (const [x, y, r] of [[1.2, 1.75, 0.22], [1.44, 1.82, 0.26], [1.67, 1.73, 0.2], [1.42, 1.65, 0.21]]) ideia.add(malha(ESFERA, nuvem, [x, y, 0.2], [0, 0, 0], [r, r * 0.85, r * 0.8]));
  corpo.add(ideia);
  const estrelas = [[-1.35, 1.5, 0.12], [1.4, 1.75, 0.15], [-0.75, 1.95, 0.09], [0.8, 2.1, 0.08]].map(([x, y, r]) => { const e = malha(new T.OctahedronGeometry(1), new T.MeshBasicMaterial({ color: "#ffe08a" }), [x, y, 0.3], [0, 0, 0], [r, r * 1.5, r * 0.5]); e.castShadow = false; e.userData.r = r; corpo.add(e); return e; });

  let estado = "idle", desde = 0;
  const fase = Math.random() * 6, n = { olhar: [0, 0], bico: 0, tomba: 0, inclina: 0, feliz: 0, triste: 0, ideia: 0, notebook: 0, caneca: 0 };
  /** Avança até o instante t, em segundos. `dt` infinito pula direto para a pose. */
  function anima(t, dt) {
    const p = POSES[estado], k = 1 - Math.exp(-dt * 9), vai = (chave, alvo) => (n[chave] += (alvo - n[chave]) * k), s = t - desde, f = t + fase;
    vai("bico", p.bico ?? 0); vai("tomba", p.tomba ?? 0); vai("inclina", p.inclina ?? 0); vai("feliz", p.feliz ?? 0); vai("triste", p.triste ?? 0); vai("ideia", p.ideia ?? 0);
    vai("notebook", p.objeto === "notebook" ? 1 : 0); vai("caneca", p.objeto === "caneca" ? 1 : 0);
    let [ox, oy] = p.olhar, salto = 0, giro = 0;
    if (estado === "thinking") ox *= Math.sin(f * 0.9) > -0.2 ? 1 : -0.8;
    if (estado === "working") ox = Math.sin(f * 2.2) * 0.7;
    if (estado === "idle") ox = Math.abs(Math.sin(f * 0.23)) > 0.92 ? 1 : 0;
    if (estado === "done" && s < 1.5) salto = Math.abs(Math.sin((s / 0.5) * PI)) * 0.55 * (1 - s / 1.7);
    if (estado === "error" && s < 0.8) giro = Math.sin(s * 24) * 0.16 * (1 - s / 0.8);
    n.olhar[0] += (ox - n.olhar[0]) * k; n.olhar[1] += (oy - n.olhar[1]) * k;
    const respira = Math.sin(f * 1.9) * 0.012, achata = salto > 0 ? salto * 0.05 : 0;
    corpo.position.y = 1.275 + salto - n.triste * 0.06; corpo.scale.set(1 - respira * 0.5 - achata, 1 + respira + achata, 1 - respira * 0.5 - achata);
    corpo.rotation.set(n.inclina, giro, n.tomba + (estado === "waiting" ? Math.sin(f * 1.6) * 0.035 : 0) + (estado === "working" ? Math.sin(f * 2.6) * 0.012 : 0));
    pes.forEach((q) => (q.position.y = 0.075 + salto * 0.92));
    const pisca = f % 4.3 < 0.14 ? 0.08 : 1;
    for (const { l, g, aberto, feliz } of olhos) {
      g.position.set(...frente(l * 0.27 + n.olhar[0] * 0.055, 0.5 + n.olhar[1] * 0.05, 0.012));
      aberto.scale.y = Math.max(0.05, pisca * (1 - n.feliz) * (1 - n.triste * 0.22)); aberto.visible = n.feliz < 0.5; feliz.visible = !aberto.visible;
    }
    sobr.forEach((q) => { q.visible = n.triste > 0.05; q.scale.setScalar(Math.max(0.01, n.triste)); });
    boca.scale.set(0.1, 0.03 + n.bico * 0.085, 0.1); boca.position.y = m[1] - 0.05 - n.bico * 0.045;
    baixo.position.y = m[1] - 0.06 - n.bico * 0.12; baixo.rotation.x = 0.25 + n.bico * 0.35; baixo.scale.set(0.108, 0.042, 0.135);
    asas.forEach(({ l, a, mao }, i) => {
      const alvo = v(...p.maos[i]); alvo.x *= l;
      if (estado === "waiting" && l > 0) { const o = Math.sin(f * 7) * 0.28 * (Math.sin(f * 1.5) > -0.35 ? 1 : 0.12); alvo.x += o; alvo.y -= Math.abs(o) * 0.25; }
      if (estado === "working") alvo.y += Math.max(0, Math.sin(f * 13 + (l > 0 ? PI : 0))) * 0.09;
      if (estado === "done") alvo.y += Math.sin(f * 9) * 0.07;
      if (estado === "idle") { const gole = suave(0.93, 0.99, Math.sin(f * 0.55)); alvo.y += gole * 0.36; }
      mao.lerp(alvo, k);
      const ombro = v(l * 0.88, 0.2, 0.08), d = mao.clone().sub(ombro), c = d.length();
      a.position.copy(ombro).addScaledVector(d, 0.5); a.scale.set(0.15, c / 2 + 0.1, 0.225); a.quaternion.setFromUnitVectors(v(0, 1, 0), d.normalize());
    });
    for (const nome of ["notebook", "caneca"]) { objetos[nome].visible = n[nome] > 0.05; objetos[nome].scale.setScalar(Math.max(0.01, n[nome])); }
    objetos.caneca.position.y = (asas[0].mao.y + asas[1].mao.y) / 2 + 0.06;
    ideia.visible = n.ideia > 0.05; ideia.scale.setScalar(Math.max(0.01, n.ideia)); ideia.position.y = Math.sin(f * 1.4) * 0.05;
    estrelas.forEach((e, i) => { const q = n.feliz * (0.75 + 0.35 * Math.sin(f * 5 + i * 1.7)); e.visible = n.feliz > 0.1; e.scale.set(e.userData.r * q, e.userData.r * 1.5 * q, e.userData.r * 0.5 * q); e.rotation.y = f * 1.5; });
  }
  return { raiz, anima, muda(novo, t = 0) { if (novo !== estado) { estado = novo; desde = t; } }, get estado() { return estado; } };
}
