import * as THREE from "three";
import type { Agent, AgentColor } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { createPenguin } from "./penguin";
import type { PortraitScene } from "./portrait";
import { createMountains } from "./scenery";
import { createRenderer, createStudio, createSun, disposeObjects } from "./stage";

type Look = Pick<Agent, "color" | "accessory">;

const SCENE_PX = 128;

/** Céu de cima, céu de baixo, serra e o pedaço da serra que aparece. */
const VIEWS: Record<AgentColor, { sky: string; horizon: string; rock: string; shift: number }> = {
  violet: { sky: "#e58fc6", horizon: "#f3b4d2", rock: "#8f86ff", shift: 10 },
  blue: { sky: "#7f9dff", horizon: "#a9c2ff", rock: "#6f93ff", shift: 7 },
  teal: { sky: "#7fd9b8", horizon: "#b6efd6", rock: "#7fc4c0", shift: 14 },
  pink: { sky: "#e79bd8", horizon: "#f7bfe0", rock: "#e58fd0", shift: 5 },
  lime: { sky: "#b9e07a", horizon: "#def2b0", rock: "#8fc7a0", shift: 12 },
  red: { sky: "#ffa58f", horizon: "#ffd0b8", rock: "#e08a94", shift: 8 },
  ice: { sky: "#a9bcf5", horizon: "#d6e0ff", rock: "#9fb2e8", shift: 9 },
};

interface Stage {
  renderer: THREE.WebGLRenderer;
  scene: THREE.Scene;
}

// Um só desenho 3D para todos os avatares: o navegador permite poucos abertos ao mesmo tempo.
let openedStage: Stage | undefined;
const backdrops = new Map<string, HTMLCanvasElement>();
const stills = new Map<string, HTMLCanvasElement>();

function openStage(): Stage {
  if (openedStage) return openedStage;
  const renderer = createRenderer(SCENE_PX, SCENE_PX);
  const scene = new THREE.Scene();
  scene.environment = createStudio(renderer, 1).texture;
  scene.environmentIntensity = 1.15;
  scene.add(createSun({ color: "#fff3e2", intensity: 3.1, position: [-5, 9, 9], range: 5, shadowSize: 512 }));
  renderer.domElement.addEventListener("webglcontextlost", () => (openedStage = undefined));
  openedStage = { renderer, scene };
  return openedStage;
}

/** O rosto de perto. Chapéu alto pede um pouco mais de espaço em cima. */
function createCamera({ accessory }: Look): THREE.PerspectiveCamera {
  const extra = accessory === "hardhat" || accessory === "gradcap" ? 0.12 : 0;
  const camera = new THREE.PerspectiveCamera(20, 1, 0.1, 120);
  camera.position.set(0, 2.1 + extra, 6.7 + extra * 3);
  camera.lookAt(0, 1.95 + extra, 0);
  return camera;
}

function createCanvas(size: number): HTMLCanvasElement {
  return Object.assign(document.createElement("canvas"), { width: size, height: size });
}

function getContext(canvas: HTMLCanvasElement): CanvasRenderingContext2D {
  const context = canvas.getContext("2d");
  if (!context) throw new Error("canvas is not available");
  context.imageSmoothingQuality = "high";
  return context;
}

/** A serra é pesada e não se mexe: vira uma imagem por cor. */
function findBackdrop({ renderer, scene: { environment, environmentIntensity } }: Stage, look: Look, camera: THREE.Camera): HTMLCanvasElement {
  const key = `${look.color}-${camera.position.y}`;
  const known = backdrops.get(key);
  if (known) return known;
  const { sky, horizon, rock, shift } = VIEWS[look.color];
  const gradientCanvas = createCanvas(256);
  const context = getContext(gradientCanvas);
  const gradient = context.createLinearGradient(0, 0, 0, 256);
  gradient.addColorStop(0, sky);
  gradient.addColorStop(1, horizon);
  context.fillStyle = gradient;
  context.fillRect(0, 0, 256, 256);
  const background = new THREE.CanvasTexture(gradientCanvas);
  background.colorSpace = THREE.SRGBColorSpace;

  const mountains = createMountains();
  mountains.position.x += shift;
  mountains.position.y -= 1.5;
  mountains.scale.y = 1.15;
  const material = mountains.material as THREE.MeshStandardMaterial;
  material.color.set(rock).multiplyScalar(1.5);
  material.emissive.set(rock);
  material.emissiveIntensity = 0.25;

  const scene = Object.assign(new THREE.Scene(), { environment, environmentIntensity, background, fog: new THREE.Fog(horizon, 12, 92) });
  const sun = createSun({ color: "#fff3e2", intensity: 3.1, position: [-5, 9, 9], range: 5, shadowSize: 512 });
  scene.add(mountains, sun);
  renderer.render(scene, camera);
  const image = createCanvas(renderer.domElement.width);
  getContext(image).drawImage(renderer.domElement, 0, 0);
  disposeObjects(scene);
  background.dispose();
  sun.dispose();
  backdrops.set(key, image);
  return image;
}

function paint(canvas: HTMLCanvasElement, look: Look, penguin: THREE.Object3D) {
  const stage = openStage();
  const camera = createCamera(look);
  const backdrop = findBackdrop(stage, look, camera);
  stage.scene.add(penguin);
  stage.renderer.render(stage.scene, camera);
  stage.scene.remove(penguin);
  const context = getContext(canvas);
  context.drawImage(backdrop, 0, 0, canvas.width, canvas.height);
  context.drawImage(stage.renderer.domElement, 0, 0, canvas.width, canvas.height);
}

function findStill(look: Look, state: AgentState): HTMLCanvasElement {
  const key = `${look.color}-${look.accessory}-${state}`;
  const known = stills.get(key);
  if (known) return known;
  const penguin = createPenguin(look, state, true);
  penguin.animate(0, Infinity);
  const image = createCanvas(SCENE_PX * 2);
  paint(image, look, penguin.root);
  disposeObjects(penguin.root);
  stills.set(key, image);
  return image;
}

/** O rosto do pinguim sobre a serra. Calmo, só os olhos se mexem. Cabe a quem usa recortar em círculo. */
export function createAvatar(look: Look, state: AgentState, size: number, isCalm: boolean): PortraitScene {
  const canvas = createCanvas(Math.round(size * Math.min(2, window.devicePixelRatio)));
  canvas.style.cssText = "display:block;width:100%;height:100%";
  let penguin = createPenguin(look, state, isCalm);
  return {
    canvas,
    isResting: () => isCalm,
    setState: (next) => penguin.setState(next),
    setAgent(next, nextState) {
      disposeObjects(penguin.root);
      look = next;
      penguin = createPenguin(next, nextState, isCalm);
    },
    lookAt: (gaze) => penguin.lookAt(gaze),
    draw(time, elapsed) {
      const hasChanged = penguin.animate(time, elapsed);
      if (hasChanged || !Number.isFinite(elapsed)) paint(canvas, look, penguin.root);
    },
    dispose: () => disposeObjects(penguin.root),
  };
}

/** Um avatar que não se mexe. Os iguais dividem a mesma imagem. */
export function createStillAvatar(look: Look, state: AgentState, size: number): PortraitScene {
  const canvas = createCanvas(Math.round(size * Math.min(2, window.devicePixelRatio)));
  canvas.style.cssText = "display:block;width:100%;height:100%";
  return {
    canvas,
    setState: (next) => (state = next),
    setAgent: (next, nextState) => ([look, state] = [next, nextState]),
    lookAt: () => {},
    draw: () => getContext(canvas).drawImage(findStill(look, state), 0, 0, canvas.width, canvas.height),
    dispose: () => {},
  };
}
