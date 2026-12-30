// Retrato em close do pinguim do app, para o avatar redondo. Usa o mesmo desenho 3D da Activity.
import * as THREE from "../../../web/node_modules/three/build/three.module.js";
import type { AgentAccessory, AgentColor } from "../../../web/src/domain/agent";
import type { AgentState } from "../../../web/src/domain/agentState";
import { createPenguin } from "../../../web/src/shared/penguin3d/penguin";
import { createMountains } from "../../../web/src/shared/penguin3d/scenery";
import { createRenderer, createStudio, createSun } from "../../../web/src/shared/penguin3d/stage";

const LADO = 480;
/** Céu em cima, céu embaixo e serra, no tom de cada cor. */
const FUNDO: Record<AgentColor, [string, string, string]> = {
  violet: ["#e58fc6", "#f3b4d2", "#8f86ff"],
  blue: ["#7f9dff", "#a9c2ff", "#6f93ff"],
  teal: ["#7fd9b8", "#b6efd6", "#7fc4c0"],
  pink: ["#e79bd8", "#f7bfe0", "#e58fd0"],
  lime: ["#b9e07a", "#def2b0", "#8fc7a0"],
  red: ["#ffa58f", "#ffd0b8", "#e08a94"],
  ice: ["#a9bcf5", "#d6e0ff", "#9fb2e8"],
};
const renderer = createRenderer(LADO, LADO);
renderer.setPixelRatio(1);
const estudio = createStudio(renderer, 1);

function monta(color: AgentColor, accessory: AgentAccessory, state: AgentState) {
  const cena = new THREE.Scene();
  cena.environment = estudio.texture;
  cena.environmentIntensity = 1.15;
  const [alto, baixo, tom] = FUNDO[color];
  const tela = Object.assign(document.createElement("canvas"), { width: 4, height: 256 }), g = tela.getContext("2d")!;
  const d = g.createLinearGradient(0, 0, 0, 256); d.addColorStop(0, alto); d.addColorStop(1, baixo); g.fillStyle = d; g.fillRect(0, 0, 4, 256);
  cena.background = Object.assign(new THREE.CanvasTexture(tela), { colorSpace: THREE.SRGBColorSpace });
  const serra = createMountains();
  const m = serra.material as THREE.MeshPhysicalMaterial;
  m.color.set(tom).multiplyScalar(1.5); m.emissive?.set(tom); m.emissiveIntensity = 0.25;
  serra.position.x += { violet: 10, blue: 7, teal: 14, pink: 5, lime: 12, red: 8, ice: 9 }[color];
  serra.position.y -= 1.5;
  serra.scale.y = 1.15;
  cena.fog = new THREE.Fog(baixo, 12, 92); // afasta a serra, para o pinguim não se misturar com ela
  const pinguim = createPenguin({ color, accessory }, state);
  cena.add(createSun({ color: "#fff3e2", intensity: 3.1, position: [-5, 9, 9], range: 5, shadowSize: 1024 }), serra, pinguim.root);
  const camera = new THREE.PerspectiveCamera(20, 1, 0.1, 120);
  const alta = accessory === "hardhat" || accessory === "gradcap" ? 0.12 : 0;
  camera.position.set(0, 2.1 + alta, 6.7 + alta * 3); camera.lookAt(0, 1.95 + alta, 0);
  return { cena, camera, pinguim };
}

/** olhar: direção dos olhos; tempo: instante em segundos; pisca: olhos fechados. */
export function retrato(color: AgentColor, accessory: AgentAccessory, state: AgentState, tempo = 1.2, olhar?: [number, number], pisca = false): string {
  const sorte = Math.random; Math.random = () => 0; // sem fase ao acaso: a mesma foto sempre
  const { cena, camera, pinguim } = monta(color, accessory, state);
  Math.random = sorte;
  if (olhar) pinguim.lookAt({ x: olhar[0], y: olhar[1] });
  pinguim.animate(tempo, Infinity);
  if (pisca) pinguim.animate(4.3, 0.0001);
  renderer.render(cena, camera);
  return redondo(renderer.domElement, LADO / 2).toDataURL("image/png");
}

function redondo(origem: HTMLCanvasElement, lado: number): HTMLCanvasElement {
  const saida = Object.assign(document.createElement("canvas"), { width: lado, height: lado }), g = saida.getContext("2d")!;
  g.imageSmoothingQuality = "high";
  g.beginPath(); g.arc(lado / 2, lado / 2, lado / 2 - 0.5, 0, Math.PI * 2); g.clip();
  g.drawImage(origem, 0, 0, lado, lado);
  return saida;
}

/** Prévia do movimento: a lista em tamanho grande, com cada estado por alguns segundos. */
const FILA: [string, AgentColor, AgentAccessory, AgentState[]][] = [
  ["Architect", "violet", "beret", ["idle", "thinking", "done"]],
  ["Coder", "blue", "headphones", ["idle", "working", "waiting"]],
  ["Reviewer", "teal", "glasses", ["thinking", "idle", "error"]],
  ["DevOps", "pink", "hardhat", ["waiting", "working", "done"]],
];
const NOME: Record<AgentState, string> = { idle: "Resting", thinking: "Thinking…", working: "Working…", waiting: "Waiting for you", done: "Done", error: "Could not finish" };
let elenco: ReturnType<typeof monta>[] | undefined;
const quadroTela = Object.assign(document.createElement("canvas"), { width: 1280, height: 440 });
export function quadro(t: number, fps: number): string {
  elenco ??= FILA.map(([, c, a, e]) => monta(c, a, e[0]!));
  const g = quadroTela.getContext("2d")!;
  g.fillStyle = "#000"; g.fillRect(0, 0, 1280, 440); g.textAlign = "center";
  FILA.forEach(([nome, , , estados], i) => {
    const { cena, camera, pinguim } = elenco![i]!, e = estados[Math.min(2, Math.floor(t / 3))]!;
    pinguim.setState(e); pinguim.animate(t, t === 0 ? Infinity : 1 / fps);
    renderer.render(cena, camera);
    const x = 40 + i * 310;
    g.drawImage(redondo(renderer.domElement, 270), x, 40);
    g.fillStyle = "#fff"; g.font = "600 24px Inter, -apple-system, sans-serif"; g.fillText(nome, x + 135, 355);
    g.fillStyle = "#a0a0a0"; g.font = "20px Inter, -apple-system, sans-serif"; g.fillText(NOME[e], x + 135, 388);
  });
  return quadroTela.toDataURL("image/jpeg", 0.95);
}
Object.assign(window, { retrato, quadro });
