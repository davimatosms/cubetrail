// Peças do pinguim, em 3D. Cada parte aceita uma peça, e as partes se combinam.
import * as THREE from "three";
import { RoundedBoxGeometry } from "three/addons/geometries/RoundedBoxGeometry.js";
import { createAccessory, createScarf } from "@penguin/accessories";
import { createPenguin as createBase, type Penguin } from "@penguin/penguin";
import { capsule, mesh, onBodyFront, paint, smoothStep, SPHERE, tube, wool, type Triple } from "@penguin/shapes";

const { PI, sin, cos, sqrt, max, abs } = Math;
const SIDES = [-1, 1];
export type Slot = "head" | "face" | "neck" | "outfit" | "hand";
export interface Look { body: string; head: string; face: string; neck: string; outfit: string; hand: string; tints: Partial<Record<Slot, string>> }

export const SLOTS: Record<Slot, { name: string; items: Record<string, { name: string; tint?: string; isNew?: boolean }> }> = {
  head: { name: "Head", items: { none: { name: "Nothing" }, beanie: { name: "Beanie", tint: "#e5484d", isNew: true }, cap: { name: "Cap", tint: "#2f6bff", isNew: true }, trapper: { name: "Trapper hat", tint: "#8a5a3c", isNew: true }, detective: { name: "Detective hat", isNew: true }, chef: { name: "Chef hat", isNew: true }, crown: { name: "Crown", isNew: true }, beret: { name: "Beret" }, hardhat: { name: "Hard hat" }, gradcap: { name: "Graduation cap" }, visor: { name: "Visor" }, headphones: { name: "Headphones" } } },
  face: { name: "Face", items: { none: { name: "Nothing" }, glasses: { name: "Glasses" }, round: { name: "Round glasses", isNew: true }, sunglasses: { name: "Sunglasses", isNew: true }, goggles: { name: "Ski goggles", tint: "#f2f2f2", isNew: true }, monocle: { name: "Monocle", isNew: true } } },
  neck: { name: "Neck", items: { none: { name: "Nothing" }, scarf: { name: "Scarf", tint: "#ff8f3f" }, bandana: { name: "Bandana", tint: "#e5484d", isNew: true }, tie: { name: "Tie", tint: "#2f6bff", isNew: true }, badge: { name: "Badge", tint: "#2f6bff", isNew: true }, bowtie: { name: "Bow tie" } } },
  outfit: { name: "Outfit", items: { none: { name: "Nothing" }, hoodie: { name: "Hoodie", tint: "#4a5170", isNew: true }, puffer: { name: "Puffer jacket", tint: "#ff8f3f", isNew: true }, vest: { name: "Explorer vest", tint: "#a98d5b", isNew: true }, labcoat: { name: "Lab coat", isNew: true }, overalls: { name: "Overalls", tint: "#3f63b5", isNew: true }, suit: { name: "Suit", tint: "#252a44", isNew: true } } },
  hand: { name: "Hand", items: { none: { name: "Mug" }, empty: { name: "Nothing" }, magnifier: { name: "Magnifier", isNew: true }, clipboard: { name: "Clipboard", isNew: true }, brush: { name: "Paintbrush", tint: "#2f6bff", isNew: true }, wrench: { name: "Wrench", isNew: true }, megaphone: { name: "Megaphone" } } },
};
export const TINTS = ["#f2f2f2", "#252a44", "#4a5170", "#2f6bff", "#2cc7ab", "#3c9a4e", "#ffc22e", "#ff8f3f", "#e5484d", "#ff86b5", "#8a4fd0", "#8a5a3c"];

const gold = () => paint("#ffc94a", { roughness: 0.25, metalness: 0.55, clearcoat: 0.8 });
const dark = (color: string, amount = 0.25) => `#${new THREE.Color(color).lerp(new THREE.Color("#0b0d18"), amount).getHexString()}`;
const pale = (color: string, amount = 0.3) => `#${new THREE.Color(color).lerp(new THREE.Color("#fff"), amount).getHexString()}`;

// O corpo é uma esfera esticada: a mesma conta de `shapes.ts`, para a roupa encostar nele.
const widthAt = (h: number) => 1 + 0.15 * smoothStep(0.35, -0.75, h) - 0.05 * smoothStep(0.2, 0.95, h);
/** Ponto na superfície. `a` é o ângulo a partir da frente. */
function on(a: number, y: number, off = 0): Triple {
  const h = Math.max(-0.999, Math.min(0.999, y / 1.24)), w = widthAt(h) * sqrt(1 - h * h);
  return [sin(a) * (w + off), y + off * h * 0.6, cos(a) * (w * 0.96 + off)];
}
type Along = (v: number) => number;
interface Cloth { from: Along; to: Along; top: Along; bottom: Along; off: (a: number, v: number) => number; columns?: number; rows?: number }
/** Um pano que segue o corpo. As bordas encostam nele. */
function cloth({ from, to, top, bottom, off, columns = 120, rows = 40 }: Cloth): THREE.BufferGeometry {
  const points: number[] = [], faces: number[] = [];
  for (let r = 0; r <= rows; r++) for (let c = 0; c <= columns; c++) {
    const v = r / rows, a = from(v) + ((to(v) - from(v)) * c) / columns, y = top(a) + (bottom(a) - top(a)) * v;
    points.push(...on(a, y, off(a, v)));
    if (r < rows && c < columns) { const i = r * (columns + 1) + c; faces.push(i, i + columns + 1, i + 1, i + 1, i + columns + 1, i + columns + 2); }
  }
  const g = new THREE.BufferGeometry().setAttribute("position", new THREE.Float32BufferAttribute(points, 3));
  g.setIndex(faces); g.computeVertexNormals(); return g;
}
const line = (count: number, at: (v: number) => Triple) => Array.from({ length: count + 1 }, (_, i) => at(i / count));
const ring = (top: Along, off: number, radius: number, material: THREE.Material, half = PI, n = 48) => mesh(tube(line(n, (v) => on(-half + 2 * half * v, top(-half + 2 * half * v), off)), radius), material);
const twoSided = (m: THREE.MeshPhysicalMaterial) => Object.assign(m, { side: THREE.DoubleSide });

/** A gola desce na frente e sobe nos ombros, para cobrir a raiz das asas. */
const collar: Along = (a) => -0.02 + 0.13 * smoothStep(0.4, 1.7, abs(a));

interface Coat { material: THREE.MeshPhysicalMaterial; trim: THREE.Material; bottom?: number; gap?: Along; off?: (a: number, v: number) => number; collarRadius?: number }
/** O pano começa junto do corpo e só depois ganha volume, para a gola não abrir como uma tigela. */
const tuck = (v: number) => 0.35 + 0.65 * smoothStep(0, 0.22, v);
/** Casaco ou moletom: o pano, a gola, a barra e as bordas da frente. */
function coat({ material, trim, bottom = -0.92, gap, off: loose = () => 0.06, collarRadius = 0.045 }: Coat): THREE.Group {
  const g = new THREE.Group(), open = gap ?? (() => 0), off = (a: number, v: number) => loose(a, v) * tuck(v);
  g.add(mesh(cloth({ from: open, to: (v) => 2 * PI - open(v), top: (a) => collar(a > PI ? 2 * PI - a : a), bottom: () => bottom, off }), twoSided(material)));
  const edge = (v: number, side: number): Triple => { const a = open(v); return on(a * side, collar(a) + (bottom - collar(a)) * v, off(a, v)); };
  g.add(mesh(tube(line(48, (t) => { const a = open(0) + (2 * PI - 2 * open(0)) * t; return on(a, collar(a > PI ? 2 * PI - a : a), off(a, 0)); }), collarRadius), trim), mesh(tube(line(48, (t) => { const a = open(1) + (2 * PI - 2 * open(1)) * t; return on(a, bottom, off(a, 1)); }), 0.035), trim));
  if (gap) for (const side of SIDES) g.add(mesh(tube(line(30, (v) => edge(v, side)), 0.026), trim));
  return g;
}
function patch(a0: number, a1: number, y0: number, y1: number, off: number, material: THREE.MeshPhysicalMaterial, taper: (v: number) => number = () => 1) {
  const middle = (a0 + a1) / 2, half = (a1 - a0) / 2;
  return mesh(cloth({ from: (v) => middle - half * taper(v), to: (v) => middle + half * taper(v), top: () => y0, bottom: () => y1, off: () => off, columns: 24, rows: 16 }), twoSided(material));
}
const outline = (a0: number, a1: number, y0: number, y1: number, off: number, radius: number, m: THREE.Material) => mesh(new THREE.TubeGeometry(new THREE.CatmullRomCurve3([[a0, y0], [(a0 + a1) / 2, y0], [a1, y0], [a1, (y0 + y1) / 2], [a1, y1], [(a0 + a1) / 2, y1], [a0, y1], [a0, (y0 + y1) / 2]].map(([a, y]) => new THREE.Vector3(...on(a!, y!, off))), true, "catmullrom", 0.15), 80, radius, 8, true), m);
const button = (a: number, y: number, off: number, m: THREE.Material) => mesh(SPHERE, m, on(a, y, off), [0.1, a, 0], [0.036, 0.036, 0.018]);

const OUTFITS: Record<string, (c: string) => { body: THREE.Group; sleeve?: THREE.Material; cuff?: THREE.Material; ribs?: boolean }> = {
  hoodie(c) {
    const knit = wool(c), trim = wool(dark(c, 0.18)), cord = paint("#f4f1ea", { roughness: 0.8 }), body = coat({ material: wool(c), trim, collarRadius: 0.075 });
    body.add(mesh(new THREE.TorusGeometry(0.62, 0.2, 24, 60, PI * 1.15), knit, [0, 0.16, -0.5], [PI / 2 - 0.35, 0, PI * 0.925 + PI * 0.0], [1.15, 0.72, 1]));
    body.add(patch(-0.46, 0.46, -0.5, -0.84, 0.1, wool(pale(c, 0.05)), (v) => 0.72 + 0.28 * smoothStep(0, 0.6, v)), mesh(tube(line(14, (v) => on(-0.33 - 0.13 * smoothStep(0, 0.6, v), -0.5 - 0.34 * v, 0.1)), 0.02), trim), mesh(tube(line(14, (v) => on(0.33 + 0.13 * smoothStep(0, 0.6, v), -0.5 - 0.34 * v, 0.1)), 0.02), trim), mesh(tube(line(10, (v) => on(-0.33 + 0.66 * v, -0.5, 0.1)), 0.02), trim));
    for (const s of SIDES) body.add(mesh(tube([on(s * 0.16, -0.06, 0.12), on(s * 0.17, -0.18, 0.1), on(s * 0.15, -0.33, 0.09)], 0.017), cord), mesh(capsule(0.024, 0.04), cord, on(s * 0.15, -0.36, 0.09)));
    return { body, sleeve: knit, cuff: trim };
  },
  puffer(c) {
    const shell = () => paint(c, { roughness: 0.34, clearcoat: 0.55, clearcoatRoughness: 0.35 }), trim = paint(dark(c), { roughness: 0.5 }), zip = paint("#e8ebf5", { roughness: 0.25, metalness: 0.5 });
    const body = coat({ material: shell(), trim, collarRadius: 0.09, off: (_, v) => 0.05 + 0.085 * sqrt(abs(sin(v * PI * 5))) });
    body.add(mesh(tube(line(30, (v) => on(0, -0.1 - 0.8 * v, 0.142)), 0.02), zip), mesh(capsule(0.022, 0.06), zip, on(0, -0.17, 0.175)));
    return { body, sleeve: shell(), cuff: trim, ribs: true };
  },
  vest(c) {
    const trim = paint(dark(c, 0.35), { roughness: 0.8 }), cotton = () => paint(c, { roughness: 0.85 });
    const body = coat({ material: cotton(), trim, bottom: -0.85, gap: (v) => 0.42 - 0.12 * sin(v * PI), collarRadius: 0.04 });
    for (const s of SIDES) for (const [y0, y1] of [[-0.26, -0.45], [-0.55, -0.8]] as const) {
      const [a0, a1] = [s * 0.72 - 0.19, s * 0.72 + 0.19];
      body.add(patch(a0, a1, y0, y1, 0.1, paint(pale(c, 0.1), { roughness: 0.85 })), outline(a0, a1, y0, y1, 0.095, 0.016, trim), patch(a0 - 0.01, a1 + 0.01, y0 + 0.02, y0 - 0.06, 0.12, paint(dark(c, 0.12), { roughness: 0.85 })), button(s * 0.72, y0 - 0.03, 0.13, gold()));
    }
    return { body };
  },
  labcoat() {
    const white = () => paint("#f3f6fd", { roughness: 0.72, sheen: 0.3 }), trim = paint("#d5dcee", { roughness: 0.7 }), body = coat({ material: white(), trim, bottom: -1.02, gap: (v) => 0.5 * (1 - smoothStep(0, 0.42, v)) + 0.07 + 0.13 * smoothStep(0.55, 1, v), collarRadius: 0.035 });
    for (const s of SIDES) {
      body.add(mesh(cloth({ from: (v) => s * (0.07 + 0.5 * (1 - v)), to: (v) => s * (0.09 + 0.5 * (1 - v) + 0.24 * sin(Math.min(1, v * 1.15 + 0.12) * PI)), top: () => -0.02, bottom: () => -0.45, off: () => 0.095, columns: 12, rows: 20 }), twoSided(paint("#ffffff", { roughness: 0.7 }))));
      body.add(outline(s * 0.66 - 0.17, s * 0.66 + 0.17, -0.62, -0.84, 0.065, 0.014, trim));
    }
    body.add(outline(0.55, 0.83, -0.3, -0.46, 0.065, 0.014, trim), mesh(capsule(0.022, 0.13), paint("#2f6bff", { roughness: 0.3 }), on(0.64, -0.28, 0.085)), mesh(capsule(0.022, 0.13), paint("#e5484d", { roughness: 0.3 }), on(0.73, -0.285, 0.085)));
    for (const y of [-0.55, -0.72]) body.add(button(0.17, y, 0.075, paint("#aab4cf")));
    return { body, sleeve: white(), cuff: trim };
  },
  overalls(c) {
    const denim = () => paint(c, { roughness: 0.9, sheen: 0.4 }), seam = paint("#f0b35a", { roughness: 0.7 }), body = new THREE.Group(), waist: Along = (a) => -0.42 + 0.06 * smoothStep(0.5, 1.6, abs(a));
    body.add(mesh(cloth({ from: () => 0, to: () => 2 * PI, top: (a) => waist(a > PI ? 2 * PI - a : a), bottom: () => -1.06, off: (_, v) => 0.055 * tuck(v) }), twoSided(denim())), ring(waist, 0.02, 0.03, denim()), ring(() => -1.06, 0.05, 0.035, denim()));
    body.add(patch(-0.46, 0.46, -0.12, -0.56, 0.07, denim(), (v) => 0.86 + 0.14 * v), outline(-0.4, 0.4, -0.13, -0.54, 0.07, 0.02, denim()), patch(-0.2, 0.2, -0.26, -0.45, 0.095, paint(pale(c, 0.12), { roughness: 0.9 })), outline(-0.2, 0.2, -0.26, -0.45, 0.09, 0.011, seam), mesh(tube(line(12, (v) => on(-0.36 + 0.72 * v, -0.17, 0.085)), 0.008), seam));
    for (const s of SIDES) body.add(mesh(tube(line(24, (v) => on(s * (0.36 + 1.9 * v), -0.16 + 0.36 * sin(Math.min(1, v * 1.25) * PI * 0.5) - 0.5 * smoothStep(0.72, 1, v), 0.03)), 0.05), denim()), mesh(SPHERE, gold(), on(s * 0.36, -0.17, 0.12), [0, s * 0.36, 0], [0.055, 0.055, 0.025]));
    return { body };
  },
  suit(c) {
    const cloth1 = () => paint(c, { roughness: 0.7, sheen: 0.5, sheenColor: new THREE.Color(pale(c, 0.4)) }), trim = paint(dark(c, 0.2), { roughness: 0.6 }), body = coat({ material: cloth1(), trim, gap: (v) => 0.44 * (1 - smoothStep(0, 0.62, v)) + 0.015 + 0.16 * smoothStep(0.72, 1, v), collarRadius: 0.035 });
    for (const s of SIDES) body.add(mesh(cloth({ from: (v) => s * (0.03 + 0.44 * (1 - smoothStep(0, 1, v))), to: (v) => s * (0.05 + 0.44 * (1 - smoothStep(0, 1, v)) + 0.25 * sin(Math.min(1, v * 1.1 + 0.15) * PI)), top: () => -0.02, bottom: () => -0.58, off: () => 0.095, columns: 12, rows: 24 }), twoSided(paint(pale(c, 0.1), { roughness: 0.4, clearcoat: 0.3 }))));
    body.add(button(0.05, -0.64, 0.085, gold()), patch(0.58, 0.82, -0.3, -0.34, 0.075, paint("#f4f6fd", { roughness: 0.8 })));
    return { body, sleeve: cloth1(), cuff: paint("#f4f6fd", { roughness: 0.8 }) };
  },
};

/** Uma manga cobre a asa do ombro até perto da mão. Ela é filha da asa, então acompanha todos os gestos. */
function addSleeve(wing: THREE.Object3D, material: THREE.Material, cuff: THREE.Material, ribs?: boolean) {
  const end = 0.44, r = sqrt(1 - end * end) * 1.24, g = new THREE.SphereGeometry(1, 48, 40, 0, 2 * PI, Math.acos(end), PI - Math.acos(end)), p = g.getAttribute("position");
  for (let i = 0; i < p.count; i++) { const k = ribs ? 1.28 + 0.24 * abs(sin(p.getY(i) * 7.5)) : 1.24; p.setXYZ(i, p.getX(i) * k, p.getY(i) * 1.04, p.getZ(i) * k); }
  g.computeVertexNormals();
  wing.add(mesh(g, material), mesh(new THREE.TorusGeometry(r, 0.13, 14, 48), cuff, [0, end, 0], [PI / 2, 0, 0], [1, 1, 0.55]));
}

/** A copa de um chapéu que segue a cabeça. */
function dome(from: number, off: number, material: THREE.Material, tall = 0.22, bulge = 0.16): THREE.Mesh {
  const m = mesh(cloth({ from: () => 0, to: () => 2 * PI, top: () => 1.2399, bottom: () => from, off: (_, v) => off * (0.9 + 0.1 * v), columns: 72, rows: 24 }), twoSided(material as THREE.MeshPhysicalMaterial)), p = m.geometry.getAttribute("position");
  // A copa é mais alta e mais cheia que a cabeça.
  for (let i = 0; i < p.count; i++) { const k = (p.getY(i) - from) / (1.24 - from), full = 1 + bulge * sin(Math.min(1, max(0, k)) * PI); p.setXYZ(i, p.getX(i) * full, p.getY(i) + max(0, k) * tall, p.getZ(i) * full); }
  m.geometry.computeVertexNormals(); return m;
}
function fluff(radius: number, material: THREE.Material, position: Triple, scale: Triple = [1, 1, 1], seed = 1): THREE.Mesh {
  const g = new THREE.SphereGeometry(radius, 72, 54), p = g.getAttribute("position"), v = new THREE.Vector3();
  for (let i = 0; i < p.count; i++) { v.fromBufferAttribute(p, i); const n = v.clone().normalize(); v.multiplyScalar(1 + 0.055 * sin(n.x * 19 + seed) * sin(n.y * 17 + seed * 2) * sin(n.z * 21) + 0.035 * sin(n.x * 41) * sin(n.y * 37 + seed)); p.setXYZ(i, v.x, v.y, v.z); }
  g.computeVertexNormals(); return mesh(g, material, position, [0, 0, 0], scale);
}
function plaid(): THREE.Texture {
  const c = Object.assign(document.createElement("canvas"), { width: 128, height: 128 }), g = c.getContext("2d")!;
  g.fillStyle = "#b08a5c"; g.fillRect(0, 0, 128, 128);
  for (const [x, w, color] of [[0, 44, "#7d5a36aa"], [84, 10, "#4e3722aa"], [62, 5, "#f0dcb4aa"]] as const) { g.fillStyle = color; g.fillRect(x, 0, w, 128); g.fillRect(0, x, 128, w); }
  return Object.assign(new THREE.CanvasTexture(c), { colorSpace: THREE.SRGBColorSpace, wrapS: THREE.RepeatWrapping, wrapT: THREE.RepeatWrapping });
}
/** Estampa pela posição, para a malha sem coordenadas. */
function mapped(m: THREE.Mesh, size: number) {
  const g = m.geometry, p = g.getAttribute("position"), uv: number[] = [];
  for (let i = 0; i < p.count; i++) uv.push((Math.atan2(p.getX(i), p.getZ(i)) * 0.8) / size, p.getY(i) / size);
  g.setAttribute("uv", new THREE.Float32BufferAttribute(uv, 2)); return m;
}

const HEADS: Record<string, (c: string) => THREE.Group> = {
  beanie(c) {
    const g = new THREE.Group(), band = wool(dark(c, 0.15));
    g.add(dome(0.86, 0.085, wool(c), 0.3));
    for (let i = 0; i < 60; i++) { const a = (i / 60) * 2 * PI; g.add(mesh(capsule(0.052, 0.13), band, on(a, 0.885, 0.1), [0, a, 0])); }
    g.add(fluff(0.23, wool("#fff6ea"), [0, 1.68, 0])); g.rotation.x = -0.06; g.position.z = -0.02; return g;
  },
  cap(c) {
    const g = new THREE.Group(), cotton = paint(c, { roughness: 0.8 }), edge = paint(dark(c), { roughness: 0.8 });
    g.add(dome(0.86, 0.05, paint(c, { roughness: 0.8 }), 0.14, 0.05), ring(() => 0.865, 0.05, 0.028, edge), mesh(SPHERE, edge, [0, 1.385, 0], [0, 0, 0], [0.06, 0.035, 0.06]));
    const bill = new THREE.SphereGeometry(1, 48, 24), p = bill.getAttribute("position");
    for (let i = 0; i < p.count; i++) p.setY(i, p.getY(i) * 0.055 - p.getX(i) ** 2 * 0.16);
    bill.computeVertexNormals(); g.add(mesh(bill, edge, [0, 0.9, 0.78], [0.16, 0, 0], [0.56, 1, 0.66]));
    g.add(mesh(SPHERE, paint("#fff", { roughness: 0.6 }), [0, 1.13, 0.635], [-0.72, 0, 0], [0.13, 0.13, 0.025]), mesh(new THREE.OctahedronGeometry(0.075), cotton, [0, 1.145, 0.655], [-0.72, 0, 0], [1, 1, 0.3])); return g;
  },
  trapper(c) {
    const g = new THREE.Group(), leather = () => paint(c, { roughness: 0.7, clearcoat: 0.2 }), fur = wool("#f6ead6");
    g.add(dome(0.88, 0.08, leather()));
    for (let i = 0; i < 11; i++) { const a = -0.72 + (1.44 * i) / 10; g.add(fluff(0.15, fur, on(a, 0.97, 0.17), [1, 1.1, 0.75], i)); }
    for (const s of SIDES) { g.add(mesh(SPHERE, leather(), [s * 0.9, 0.58, 0.02], [0, 0, s * 0.3], [0.13, 0.44, 0.36])); for (let i = 0; i < 9; i++) { const a = (i / 8) * PI; g.add(fluff(0.13, fur, [s * (0.9 + sin(a) * 0.12), 0.56 - sin(a) * 0.38, 0.02 + cos(a) * 0.31], [0.85, 1, 1], i + s)); } }
    return g;
  },
  detective() {
    const g = new THREE.Group(), map = plaid(), tweed = () => { const m = paint("#fff", { roughness: 0.95 }); m.map = map; return m; }, trim = paint("#6b4c2e", { roughness: 0.9 });
    g.add(mapped(dome(0.88, 0.09, tweed()), 0.34), ring(() => 0.885, 0.09, 0.03, trim));
    for (const s of SIDES) {
      const bill = new THREE.SphereGeometry(1, 48, 24), p = bill.getAttribute("position");
      for (let i = 0; i < p.count; i++) p.setY(i, p.getY(i) * 0.05 - p.getX(i) ** 2 * 0.2);
      bill.computeVertexNormals(); g.add(mesh(bill, tweed(), [0, 0.92, s * 0.66], [s * 0.26, 0, 0], [0.58, 1, 0.5]), mesh(SPHERE, mapped(mesh(SPHERE, trim), 1).material as THREE.Material, [s * 0.14, 1.52, 0], [0, 0, s * 0.35], [0.17, 0.085, 0.07]));
      g.add(mapped(mesh(new THREE.SphereGeometry(1, 40, 24), tweed(), [s * 0.52, 1.24, 0], [0, 0, s * -0.8], [0.34, 0.055, 0.32]), 0.5));
    }
    g.add(mesh(SPHERE, trim, [0, 1.52, 0.02], [0, 0, 0], [0.06, 0.07, 0.07])); return g;
  },
  chef() {
    const g = new THREE.Group(), cotton = paint("#ffffff", { roughness: 0.85, sheen: 0.4 }), puffs: [number, number, number, number][] = [[0, 1.68, 0, 0.5]];
    for (let i = 0; i < 7; i++) { const a = (i / 7) * 2 * PI; puffs.push([sin(a) * 0.4, 1.58, cos(a) * 0.4, 0.34]); }
    g.add(mesh(new THREE.CylinderGeometry(0.62, 0.66, 0.42, 64), cotton, [0, 1.16, 0]), mesh(new THREE.TorusGeometry(0.66, 0.035, 14, 64), paint("#dfe5f3", { roughness: 0.8 }), [0, 0.97, 0], [PI / 2, 0, 0]));
    for (const [x, y, z, r] of puffs) g.add(mesh(SPHERE, cotton, [x, y, z], [0, 0, 0], [r, r * 0.86, r]));
    g.position.set(0.03, -0.01, -0.02); g.rotation.z = -0.08; return g;
  },
  crown() {
    const g = new THREE.Group(), metal = twoSided(paint("#ffc53a", { roughness: 0.3, metalness: 0.15, clearcoat: 0.9 })), n = 120, points: number[] = [], faces: number[] = [];
    for (let i = 0; i <= n; i++) { const a = (i / n) * 2 * PI, peak = 0.3 + 0.27 * abs(((i / n) * 6) % 1 - 0.5) * 2; for (const [y, r] of [[0, 0.6], [peak, 0.6 + peak * 0.18]] as const) points.push(sin(a) * r, y, cos(a) * r); if (i < n) faces.push(i * 2, i * 2 + 2, i * 2 + 1, i * 2 + 1, i * 2 + 2, i * 2 + 3); }
    const geometry = new THREE.BufferGeometry().setAttribute("position", new THREE.Float32BufferAttribute(points, 3)); geometry.setIndex(faces); geometry.computeVertexNormals();
    g.add(mesh(geometry, metal), mesh(new THREE.TorusGeometry(0.61, 0.05, 16, 72), gold(), [0, 0.03, 0], [PI / 2, 0, 0]));
    for (let i = 0; i < 6; i++) { const a = (i / 6) * 2 * PI, b = a + PI / 6; g.add(mesh(SPHERE, gold(), [sin(a) * 0.705, 0.6, cos(a) * 0.705], [0, 0, 0], [0.065, 0.065, 0.065]), mesh(SPHERE, paint(["#e5484d", "#2f6bff", "#2cc7ab"][i % 3]!, { roughness: 0.08, clearcoat: 1 }), [sin(a) * 0.645, 0.2, cos(a) * 0.645], [0, a, 0], [0.065, 0.085, 0.04]), mesh(SPHERE, paint("#fff4dc", { roughness: 0.2, clearcoat: 1 }), [sin(b) * 0.63, 0.14, cos(b) * 0.63], [0, 0, 0], [0.035, 0.035, 0.03])); }
    g.position.set(0.04, 1.0, -0.02); g.rotation.set(-0.06, 0, -0.1); return g;
  },
};

function lensPair(radius: number, thickness: number, frame: THREE.Material, lens: THREE.Material, scale: Triple = [1, 1, 1]) {
  const g = new THREE.Group();
  for (const s of SIDES) {
    const c = onBodyFront(s * 0.275, 0.5, 0.115), arm: Triple[] = [[c[0] + s * radius * scale[0] * 0.95, c[1] + 0.02, c[2] - 0.04], onBodyFront(s * 0.76, 0.54, 0.05), onBodyFront(s * 0.9, 0.55, 0.02)];
    g.add(mesh(new THREE.TorusGeometry(radius, thickness, 20, 64), frame, c, [-0.16, s * 0.2, 0], scale), mesh(SPHERE, lens, c, [-0.16, s * 0.2, 0], [radius * scale[0], radius * scale[1], 0.035]), mesh(tube(arm, thickness * 0.8), frame));
  }
  g.add(mesh(capsule(thickness * 0.85, 0.07), frame, onBodyFront(0, 0.53, 0.09), [0, 0, PI / 2])); return g;
}
const FACES: Record<string, (c: string) => THREE.Group> = {
  round: () => lensPair(0.235, 0.024, gold(), paint("#bfe3ff", { transparent: true, opacity: 0.16, roughness: 0.05, clearcoat: 1, depthWrite: false })),
  sunglasses: () => lensPair(0.235, 0.034, paint("#14161f", { roughness: 0.2, clearcoat: 1 }), paint("#12141f", { roughness: 0.06, clearcoat: 1 }), [1.08, 0.88, 1]),
  goggles(c) {
    const g = new THREE.Group(), lens = twoSided(paint("#ff8a3c", { roughness: 0.05, clearcoat: 1, metalness: 0.35, emissive: "#b0307a", emissiveIntensity: 0.35 })), oval = (k: number) => ({ from: (v: number) => -k * sqrt(max(0, 1 - (2 * v - 1) ** 4)), to: (v: number) => k * sqrt(max(0, 1 - (2 * v - 1) ** 4)) });
    g.add(mesh(cloth({ ...oval(0.72), top: () => 0.73, bottom: () => 0.27 + 0.11, off: (a, v) => 0.17 - 0.05 * (a / 0.72) ** 2 - 0.05 * (2 * v - 1) ** 4, columns: 60, rows: 30 }), lens));
    const rim = Array.from({ length: 60 }, (_, i) => { const t = (i / 60) * 2 * PI, e = (k: number) => Math.sign(k) * sqrt(abs(k)); return new THREE.Vector3(...on(e(cos(t)) * 0.74, 0.555 + e(sin(t)) * 0.19, 0.1)); });
    g.add(mesh(new THREE.TubeGeometry(new THREE.CatmullRomCurve3(rim, true), 160, 0.05, 14, true), paint(c, { roughness: 0.45 })));
    g.add(mesh(cloth({ from: () => 0.74, to: () => 2 * PI - 0.74, top: () => 0.65, bottom: () => 0.46, off: () => 0.04, rows: 6 }), twoSided(wool("#2b2d3d")))); return g;
  },
  monocle() {
    const g = new THREE.Group(), c = onBodyFront(0.275, 0.5, 0.12), metal = gold();
    g.add(mesh(new THREE.TorusGeometry(0.235, 0.032, 20, 64), metal, c, [-0.16, 0.2, 0]), mesh(SPHERE, paint("#cfeaff", { transparent: true, opacity: 0.22, roughness: 0.05, clearcoat: 1, depthWrite: false }), c, [-0.16, 0.2, 0], [0.23, 0.23, 0.03]));
    g.add(mesh(tube([[c[0] + 0.22, c[1] - 0.08, c[2] - 0.03], onBodyFront(0.6, 0.22, 0.09), onBodyFront(0.58, -0.02, 0.1), onBodyFront(0.44, -0.16, 0.13)], 0.013), metal)); return g;
  },
};

const NECKS: Record<string, (c: string, outfit: string) => THREE.Group> = {
  scarf: (c) => createScarf(c),
  bandana(c) {
    const g = new THREE.Group(), fabric = () => paint(c, { roughness: 0.85, sheen: 0.4 }), low: Along = (a) => -0.05 + 0.12 * smoothStep(0.5, 1.4, abs(a));
    g.add(ring(low, 0.1, 0.07, fabric()), mesh(cloth({ from: (v) => -0.72 * (1 - v) ** 0.85, to: (v) => 0.72 * (1 - v) ** 0.85, top: () => -0.03, bottom: () => -0.55, off: (_, v) => 0.14 + 0.02 * sin(v * 9), columns: 40, rows: 30 }), twoSided(fabric())));
    for (const [a, y] of [[-0.3, -0.13], [0, -0.13], [0.3, -0.13], [-0.15, -0.26], [0.15, -0.26], [0, -0.39]] as const) g.add(mesh(SPHERE, paint("#fff"), on(a, y, 0.155), [0.1, a, 0], [0.032, 0.032, 0.012])); return g;
  },
  tie(c, outfit) {
    const g = new THREE.Group(), dressed = outfit !== "none", off = outfit === "puffer" ? 0.17 : dressed ? 0.125 : 0.07, silk = () => paint(c, { roughness: 0.4, sheen: 0.6 });
    g.add(mesh(SPHERE, silk(), on(0, -0.1, off + 0.02), [0.1, 0, 0], [0.105, 0.085, 0.06]), patch(-0.17, 0.17, -0.15, -0.74, off, silk(), (v) => (v < 0.82 ? 0.42 + 0.58 * (v / 0.82) : max(0.02, (1 - v) / 0.18))));
    if (!dressed) for (const s of SIDES) g.add(patch(s * 0.24 - 0.15, s * 0.24 + 0.15, -0.0, -0.15, 0.06, paint("#fff", { roughness: 0.8 }), (v) => 1 - 0.45 * v)); return g;
  },
  badge(c) {
    const g = new THREE.Group(), ribbon = paint(c, { roughness: 0.7 }), card = new THREE.Group();
    for (const s of SIDES) g.add(mesh(tube([on(s * 1.3, 0.22, 0.09), on(s * 0.75, 0.02, 0.1), on(s * 0.3, -0.2, 0.11), on(s * 0.03, -0.36, 0.12)], 0.028), ribbon));
    card.add(mesh(new RoundedBoxGeometry(0.34, 0.42, 0.03, 5, 0.014), paint("#fff", { roughness: 0.3, clearcoat: 0.6 })), mesh(new RoundedBoxGeometry(0.34, 0.1, 0.034, 5, 0.014), ribbon, [0, 0.16, 0.002]), mesh(SPHERE, paint("#9fb4e8"), [0, 0.0, 0.016], [0, 0, 0], [0.078, 0.078, 0.012]), mesh(capsule(0.011, 0.15), paint("#5f6b8c"), [0, -0.12, 0.018], [0, 0, PI / 2]), mesh(capsule(0.009, 0.09), paint("#aab4cf"), [0, -0.16, 0.018], [0, 0, PI / 2]), mesh(new THREE.TorusGeometry(0.03, 0.01, 10, 24), paint("#cfd6e6", { metalness: 0.6, roughness: 0.3 }), [0, 0.235, 0]));
    const [x, y, z] = on(0, -0.6, 0.12); card.position.set(x, y, z); card.rotation.x = 0.1; g.add(card); return g;
  },
};

const HANDS: Record<string, (c: string) => THREE.Group> = {
  magnifier() {
    const g = new THREE.Group(), metal = paint("#dfe5f3", { roughness: 0.2, metalness: 0.5 });
    g.add(mesh(capsule(0.06, 0.34), paint("#6b3a1c", { roughness: 0.4, clearcoat: 0.6 }), [0, 0, 0]), mesh(new THREE.CylinderGeometry(0.045, 0.045, 0.12, 24), metal, [0, 0.28, 0]), mesh(new THREE.TorusGeometry(0.3, 0.045, 18, 60), metal, [0, 0.63, 0]), mesh(SPHERE, paint("#bfe3ff", { transparent: true, opacity: 0.35, roughness: 0.03, clearcoat: 1, depthWrite: false }), [0, 0.63, 0], [0, 0, 0], [0.29, 0.29, 0.05])); g.rotation.z = -0.28; return g;
  },
  clipboard() {
    const g = new THREE.Group(), ink = paint("#8d97b3");
    g.add(mesh(new RoundedBoxGeometry(0.62, 0.8, 0.045, 5, 0.02), paint("#a9713f", { roughness: 0.6 })), mesh(new RoundedBoxGeometry(0.52, 0.66, 0.02, 4, 0.008), paint("#fff"), [0, -0.03, 0.03]), mesh(new RoundedBoxGeometry(0.24, 0.1, 0.06, 5, 0.025), paint("#cfd6e6", { metalness: 0.6, roughness: 0.3 }), [0, 0.37, 0.03]));
    [0.18, 0.04, -0.1, -0.24].forEach((y, i) => g.add(mesh(new RoundedBoxGeometry(0.07, 0.07, 0.015, 3, 0.01), paint(i < 2 ? "#3c9a4e" : "#d8deec"), [-0.18, y, 0.042]), mesh(capsule(0.014, i % 2 ? 0.16 : 0.22), ink, [i % 2 ? 0.02 : 0.05, y, 0.042], [0, 0, PI / 2])));
    g.position.y = 0.16; g.rotation.set(-0.12, -0.15, -0.1); return g;
  },
  brush(c) {
    const g = new THREE.Group(), bristle = new THREE.LatheGeometry([[0.075, 0], [0.115, 0.1], [0.1, 0.22], [0.035, 0.36], [0, 0.39]].map(([x, y]) => new THREE.Vector2(x, y)), 32);
    g.add(mesh(capsule(0.045, 0.62), paint("#e3a45c", { roughness: 0.45, clearcoat: 0.5 }), [0, 0.06, 0]), mesh(new THREE.CylinderGeometry(0.08, 0.06, 0.16, 28), paint("#cfd6e6", { metalness: 0.7, roughness: 0.25 }), [0, 0.48, 0]), mesh(bristle, paint(c, { roughness: 0.35, clearcoat: 0.6 }), [0, 0.55, 0])); g.rotation.z = -0.3; return g;
  },
  wrench() {
    const g = new THREE.Group(), steel = paint("#c6cfdf", { roughness: 0.24, metalness: 0.55 }), shape = new THREE.Shape();
    shape.absarc(0, 0, 0.24, PI / 2 + 0.55, PI / 2 - 0.55 + 2 * PI, false); shape.lineTo(0.11, 0.02); shape.lineTo(0, -0.07); shape.lineTo(-0.11, 0.02);
    g.add(mesh(new THREE.ExtrudeGeometry(shape, { depth: 0.07, bevelEnabled: true, bevelSize: 0.02, bevelThickness: 0.02, bevelSegments: 4, curveSegments: 40 }), steel, [0, 0.62, -0.035]), mesh(new RoundedBoxGeometry(0.13, 0.72, 0.09, 5, 0.035), steel, [0, 0.12, 0]), mesh(new RoundedBoxGeometry(0.16, 0.36, 0.12, 5, 0.05), paint("#e5484d", { roughness: 0.5 }), [0, -0.06, 0])); g.rotation.z = -0.24; return g;
  },
  megaphone() { const g = createAccessory("megaphone"), m = new THREE.Group(); g.position.set(0.1, 0.12, 0.05); g.rotation.set(0.35, 0, -1.0); g.scale.setScalar(0.8); m.add(g); return m; },
};

const OLD_HEAD = ["beret", "hardhat", "gradcap", "visor", "headphones"];
/** Um chapéu alto pede mais espaço no retrato. */
export const headroom = (look: Look) => ({ chef: 0.34, crown: 0.16, beanie: 0.16, gradcap: 0.12, hardhat: 0.12, detective: 0.08 })[look.head] ?? 0;

export function createPenguin(look: Look, state: Parameters<typeof createBase>[1], isCalm = false): Penguin {
  const base = createBase({ color: look.body, accessory: "none", holds: look.hand === "none" ? undefined : look.hand } as never, state, isCalm), body = base.root.children[0]!, tint = (slot: Slot) => look.tints[slot] ?? SLOTS[slot].items[look[slot]]?.tint ?? "#fff";
  const wings = body.children.filter(({ name }) => name === "wing"), busy = body.children.filter(({ name }) => name === "laptop" || name === "cloud");
  if (look.head !== "none") body.add(OLD_HEAD.includes(look.head) ? createAccessory(look.head as never) : HEADS[look.head]!(tint("head")));
  if (look.face !== "none") body.add(look.face === "glasses" ? createAccessory("glasses") : FACES[look.face]!(tint("face")));
  if (look.neck !== "none") { const neck = look.neck === "bowtie" ? createAccessory("bowtie") : NECKS[look.neck]!(tint("neck"), look.outfit); if (look.outfit !== "none" && ["scarf", "bowtie"].includes(look.neck)) neck.scale.set(1.04, 1, 1.07); body.add(neck); }
  if (look.outfit !== "none") { const { body: coatBody, sleeve, cuff, ribs } = OUTFITS[look.outfit]!(tint("outfit")); body.add(coatBody); if (sleeve && cuff) for (const wing of wings) addSleeve(wing, sleeve, cuff, ribs); }
  if (look.hand === "none" || look.hand === "empty") return base;
  const held = HANDS[look.hand]!(tint("hand")), holder = new THREE.Group(), right = wings[1]!; holder.add(held); body.add(holder);
  return { ...base, animate(time, elapsed) {
    const changed = base.animate(time, elapsed), tip = new THREE.Vector3(0, 0.93, 0).applyMatrix4(right.matrix.compose(right.position, right.quaternion, right.scale));
    holder.position.copy(tip).add(new THREE.Vector3(0.02, 0, 0.13)); holder.visible = !busy.some(({ visible }) => visible); return changed;
  } };
}
