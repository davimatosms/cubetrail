import * as THREE from "three";
import type { AgentColor } from "../../domain/agent";
import { ImprovedNoise } from "three/addons/math/ImprovedNoise.js";
import { mesh, paint } from "./shapes";

const { PI, sin, cos } = Math;
const noise = new ImprovedNoise();

/** Relevo natural: soma ondas cada vez menores. */
function roughness(x: number, y: number, octaves = 4): number {
  let total = 0;
  for (let i = 0; i < octaves; i++) total += 0.5 ** (i + 1) * noise.noise(x * 2.03 ** i, y * 2.03 ** i, 3.7 + i * 7);
  return total;
}

export function findSnowHeight(x: number, z: number): number {
  return roughness(x * 0.16, z * 0.2) * 0.35;
}

export const createSnowPaint = () => paint("#8c9fdb", { roughness: 0.86, sheen: 0.4, sheenColor: new THREE.Color("#bcd0ff") });

export function createGround(findHeight: (x: number, z: number) => number, snow: THREE.Material): THREE.Mesh {
  // No fundo o chão desce, para a serra nascer atrás dele.
  const ground = new THREE.Mesh(createTerrain(90, 60, 200, 130, (x, z) => findHeight(x, z) + (z < -9 ? (z + 9) * 0.045 : 0)), snow);
  ground.receiveShadow = true;
  return ground;
}

function createTerrain(width: number, depth: number, columns: number, rows: number, findHeight: (x: number, z: number) => number): THREE.BufferGeometry {
  const geometry = new THREE.PlaneGeometry(width, depth, columns, rows);
  geometry.rotateX(-PI / 2);
  const points = geometry.getAttribute("position");
  for (let i = 0; i < points.count; i++) points.setY(i, findHeight(points.getX(i), points.getZ(i)));
  geometry.computeVertexNormals();
  return geometry;
}

const MOUNTAINS_Z = -42;
const PEAKS = [
  { x: -13, z: -40, radius: 13, height: 9.6 },
  { x: -3.5, z: -45, radius: 10, height: 6.4 },
  { x: 11, z: -41, radius: 14, height: 10.8 },
  { x: 24, z: -44, radius: 12, height: 7.5 },
  { x: -27, z: -44, radius: 13, height: 8 },
];

function findMountainHeight(x: number, z: number): number {
  const height = Math.max(...PEAKS.map((peak) => Math.max(0, 1 - Math.hypot((x - peak.x) / peak.radius, (z - peak.z) / (peak.radius * 0.8))) ** 1.15 * peak.height));
  return height - 0.6 + Math.min(1, height / 3) * (0.9 - Math.abs(roughness(x * 0.3 + 9, z * 0.3, 5)) * 4.2);
}

export function createMountains(): THREE.Mesh {
  const geometry = createTerrain(100, 30, 360, 120, (x, z) => findMountainHeight(x, z + MOUNTAINS_Z));
  const points = geometry.getAttribute("position");
  const normals = geometry.getAttribute("normal");
  const colors = new Float32Array(points.count * 3);
  const rock = new THREE.Color("#2f4180");
  const ice = new THREE.Color("#c3d1fb");
  const mixed = new THREE.Color();
  const clamp = (value: number) => Math.min(1, Math.max(0, value));
  for (let i = 0; i < points.count; i++) {
    // A neve fica no alto e onde a pedra não é íngreme.
    const altitude = clamp((points.getY(i) - 2.6 + roughness(points.getX(i) * 0.5, points.getZ(i) * 0.5) * 3) / 2.2);
    const flatness = clamp((normals.getY(i) - 0.35) * 4);
    mixed.copy(rock).lerp(ice, altitude * flatness).toArray(colors, i * 3);
  }
  geometry.setAttribute("color", new THREE.BufferAttribute(colors, 3));
  const mountains = new THREE.Mesh(geometry, new THREE.MeshStandardMaterial({ vertexColors: true, roughness: 0.95 }));
  mountains.position.z = MOUNTAINS_Z;
  return mountains;
}

export function createPine(size: number, snow: THREE.Material, green: THREE.Material): THREE.Group {
  const pine = new THREE.Group();
  pine.add(mesh(new THREE.CylinderGeometry(0.12, 0.17, 0.7, 14), paint("#5a3a28", { roughness: 0.9 }), [0, 0.3, 0]));
  for (let i = 0; i < 4; i++) {
    const radius = 1 - i * 0.2;
    const y = 0.95 + i * 0.6;
    pine.add(mesh(new THREE.ConeGeometry(radius, 1.05, 22), green, [0, y, 0]), mesh(new THREE.ConeGeometry(radius * 0.86, 0.62, 22), snow, [0, y + 0.26, 0]));
  }
  pine.scale.setScalar(size);
  return pine;
}

function createTentShape(halfWidth: number, bend: number, middle: number, top: number): THREE.Shape {
  const shape = new THREE.Shape();
  shape.moveTo(-halfWidth, 0);
  shape.quadraticCurveTo(-bend, middle, 0, top);
  shape.quadraticCurveTo(bend, middle, halfWidth, 0);
  shape.closePath();
  return shape;
}

export function createTent(): THREE.Group {
  const tent = new THREE.Group();
  const fabric = paint("#f0703c", { roughness: 0.75, sheen: 0.4, side: THREE.DoubleSide });
  const walls = new THREE.ExtrudeGeometry(createTentShape(1.7, 0.75, 0.9, 2.3), { depth: 2.6, bevelEnabled: true, bevelSize: 0.06, bevelThickness: 0.06, bevelSegments: 4, curveSegments: 24 });
  const door = new THREE.ShapeGeometry(createTentShape(0.62, 0.28, 0.8, 1.5), 24);
  const lamp = new THREE.PointLight("#ffb45c", 14, 7, 1.8);
  lamp.position.set(0, 0.8, 1.1);
  tent.add(mesh(walls, fabric, [0, 0, -2.6]), mesh(door, new THREE.MeshBasicMaterial({ color: "#ffc874" }), [0, 0.02, 0.08]), lamp);
  return tent;
}

const FLAMES = [
  { color: "#ff5a12", radius: 0.4, height: 1.3, glow: 1 },
  { color: "#ff9a1f", radius: 0.29, height: 0.95, glow: 1.05 },
  { color: "#ffe48a", radius: 0.17, height: 0.58, glow: 1.1 },
];

export function createCampfire() {
  const root = new THREE.Group();
  const wood = paint("#6b4028", { roughness: 0.9 });
  const stone = paint("#8d95ab", { roughness: 0.95 });
  for (let i = 0; i < 5; i++) root.add(mesh(new THREE.CapsuleGeometry(0.1, 0.85, 8, 14), wood, [0, 0.16, 0], [PI / 2 - 0.25, 0, (i / 5) * PI * 2]));
  for (let i = 0; i < 8; i++) {
    const angle = (i / 8) * PI * 2;
    root.add(mesh(new THREE.DodecahedronGeometry(0.17, 1), stone, [cos(angle) * 0.72, 0.08, sin(angle) * 0.72]));
  }
  const flames = FLAMES.map(({ color, radius, height, glow }, i) => {
    const outline = Array.from({ length: 16 }, (_, k) => new THREE.Vector2(Math.max(0.001, sin((k / 15) ** 0.62 * PI) * radius), (k / 15) * height));
    const material = new THREE.MeshBasicMaterial({ color: new THREE.Color(color).multiplyScalar(glow), transparent: true, opacity: 0.92, fog: false, depthWrite: false, toneMapped: false });
    const flame = new THREE.Mesh(new THREE.LatheGeometry(outline, 28), material);
    flame.renderOrder = i + 1;
    flame.position.set(0, 0.18, i * 0.1);
    return flame;
  });
  const light = new THREE.PointLight("#ff8a35", 26, 12, 1.7);
  light.position.set(0, 0.95, 0.4);
  root.add(...flames, light);
  return {
    root,
    animate(time: number) {
      flames.forEach((flame, i) => {
        flame.scale.set(1 + sin(time * 9 + i * 2) * 0.08, 1 + sin(time * 7 + i) * 0.13, 1);
        flame.rotation.z = sin(time * 5 + i) * 0.05;
      });
      light.intensity = 26 + sin(time * 11) * 4 + sin(time * 17.3) * 3;
    },
  };
}

/** Espalha sem repetir e sempre igual, para o céu não mudar a cada visita. */
const scatter = (i: number, seed: number) => (i * seed) % 1;

const FLAKES = 260;
const SNOWFALL_HEIGHT = 11;

export function createSnowfall(width: number) {
  const places = new THREE.BufferAttribute(new Float32Array(FLAKES * 3), 3);
  const geometry = new THREE.BufferGeometry().setAttribute("position", places);
  const root = new THREE.Points(geometry, new THREE.PointsMaterial({ color: "#fff", size: 0.055, transparent: true, opacity: 0.75, depthWrite: false }));
  // Os flocos mudam de lugar a cada quadro, e o contorno calculado uma vez os esconderia.
  root.frustumCulled = false;
  return {
    root,
    animate(time: number) {
      for (let i = 0; i < FLAKES; i++) {
        const fallen = scatter(i, 0.7548) * SNOWFALL_HEIGHT - time * (0.35 + (i % 5) * 0.07);
        places.setXYZ(i, (scatter(i, 0.618) - 0.5) * width + sin(time * 0.6 + i) * 0.25, THREE.MathUtils.euclideanModulo(fallen, SNOWFALL_HEIGHT), scatter(i, 0.5698) * 14 - 9);
      }
      places.needsUpdate = true;
    },
  };
}

const SKY_STOPS: [number, string][] = [[0, "#070b1d"], [0.45, "#142250"], [0.78, "#3a4f92"], [1, "#6f86c9"]];
const AURORAS = [
  { color: "rgba(64,224,190,.34)", y: 190, swing: 34 },
  { color: "rgba(120,110,255,.30)", y: 150, swing: 46 },
];

export function createSky(): THREE.Texture {
  const width = 1024;
  const height = 512;
  const canvas = Object.assign(document.createElement("canvas"), { width, height });
  const context = canvas.getContext("2d");
  if (!context) throw new Error("canvas is not available");
  const night = context.createLinearGradient(0, 0, 0, height);
  for (const [stop, color] of SKY_STOPS) night.addColorStop(stop, color);
  context.fillStyle = night;
  context.fillRect(0, 0, width, height);
  context.globalCompositeOperation = "lighter";
  context.filter = "blur(22px)";
  context.lineWidth = 46;
  for (const { color, y, swing } of AURORAS) {
    context.strokeStyle = color;
    context.beginPath();
    for (let x = -20; x <= width + 20; x += 12) context.lineTo(x, y + sin(x / 150) * swing + sin(x / 67) * 12);
    context.stroke();
  }
  context.filter = "none";
  for (let i = 0; i < 170; i++) {
    context.fillStyle = `rgba(255,255,255,${0.25 + (i % 7) / 10})`;
    context.beginPath();
    context.arc(scatter(i, 0.618034) * width, scatter(i, 0.754878) * 330, i % 9 ? 0.8 : 1.5, 0, 7);
    context.fill();
  }
  return Object.assign(new THREE.CanvasTexture(canvas), { colorSpace: THREE.SRGBColorSpace });
}

/** Céu de cima, céu de baixo, serra e o pedaço da serra que aparece, para cada cor de agente. */
export const COLOR_VIEWS: Record<AgentColor, { sky: string; horizon: string; rock: string; shift: number }> = {
  violet: { sky: "#e58fc6", horizon: "#f3b4d2", rock: "#8f86ff", shift: 10 },
  blue: { sky: "#7f9dff", horizon: "#a9c2ff", rock: "#6f93ff", shift: 7 },
  teal: { sky: "#7fd9b8", horizon: "#b6efd6", rock: "#7fc4c0", shift: 14 },
  pink: { sky: "#e79bd8", horizon: "#f7bfe0", rock: "#e58fd0", shift: 5 },
  lime: { sky: "#b9e07a", horizon: "#def2b0", rock: "#8fc7a0", shift: 12 },
  red: { sky: "#ffa58f", horizon: "#ffd0b8", rock: "#e08a94", shift: 8 },
  ice: { sky: "#a9bcf5", horizon: "#d6e0ff", rock: "#9fb2e8", shift: 9 },
  classic: { sky: "#8fa6d8", horizon: "#cfdcf6", rock: "#8ba0d0", shift: 7 },
  orange: { sky: "#ffb37a", horizon: "#ffdcb8", rock: "#e8a184", shift: 11 },
  gold: { sky: "#f7cf7a", horizon: "#fdebbd", rock: "#dcb98a", shift: 6 },
  mint: { sky: "#9fe3d8", horizon: "#d5f6ec", rock: "#8fcfd0", shift: 13 },
  blush: { sky: "#f3b6c8", horizon: "#fddfe6", rock: "#d9a2c0", shift: 8 },
};

/** Acima de `horizonAt`, o céu vai de uma cor à outra. */
export function createColorSky(top: string, horizon: string, horizonAt = 1): THREE.Texture {
  const canvas = Object.assign(document.createElement("canvas"), { width: 4, height: 512 });
  const context = canvas.getContext("2d");
  if (!context) throw new Error("canvas is not available");
  const gradient = context.createLinearGradient(0, 0, 0, 512);
  gradient.addColorStop(0, top);
  gradient.addColorStop(horizonAt, horizon);
  context.fillStyle = gradient;
  context.fillRect(0, 0, 4, 512);
  return Object.assign(new THREE.CanvasTexture(canvas), { colorSpace: THREE.SRGBColorSpace });
}

export function tintMountains(mountains: THREE.Mesh, rock: string) {
  const material = mountains.material as THREE.MeshStandardMaterial;
  material.color.set(rock).multiplyScalar(1.5);
  material.emissive.set(rock);
  material.emissiveIntensity = 0.25;
}
