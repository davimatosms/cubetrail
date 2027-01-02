import * as THREE from "three";
import type { Appearance } from "../../domain/agent";
import { buildAppearanceKey, type LookPart } from "../../domain/look";
import type { AgentState } from "../../domain/agentState";
import { createPenguin } from "./penguin";
import { findHeadroom } from "./pieces";
import type { PortraitScene } from "./portrait";
import { COLOR_VIEWS, createColorSky, createMountains, tintMountains } from "./scenery";
import { createRenderer, createStudio, createSun, disposeObjects } from "./stage";


const SCENE_PX = 128;
const MAX_STILLS = 160;

/** O avatar, o corpo inteiro ou uma parte de perto, sem fundo. */
export type PictureView = LookPart | "avatar" | "whole";

/** Altura, distância e quanto da altura do chapéu a câmera acompanha. */
const CAMERAS: Record<PictureView, [height: number, distance: number, roomRatio: number]> = {
  avatar: [1.95, 6.7, 1],
  whole: [1.5, 10.6, 0.55],
  head: [2.25, 7.4, 0.55],
  face: [1.85, 5.6, 0],
  neck: [1.15, 6.8, 0],
  outfit: [1, 8.4, 0],
  hand: [1.15, 8.4, 0],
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

/** Chapéu alto pede um pouco mais de espaço em cima. */
function createCamera({ accessory, look }: Appearance, view: PictureView): THREE.PerspectiveCamera {
  const [height, distance, roomRatio] = CAMERAS[view];
  const extra = findHeadroom(look?.head ?? accessory) * roomRatio;
  const side = view === "hand" ? 0.34 : 0;
  const camera = new THREE.PerspectiveCamera(20, 1, 0.1, 120);
  camera.position.set(side * 2.2, height + 0.15 + extra, distance + extra * 3);
  camera.lookAt(side, height + extra, 0);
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
function findBackdrop(view: PictureView, { renderer, scene: { environment, environmentIntensity } }: Stage, look: Appearance, camera: THREE.Camera): HTMLCanvasElement {
  const key = `${look.color}-${view}-${camera.position.y}`;
  const known = backdrops.get(key);
  if (known) return known;
  const { sky, horizon, rock, shift } = COLOR_VIEWS[look.color];
  const background = createColorSky(sky, horizon);
  const mountains = createMountains();
  mountains.position.x += shift;
  mountains.position.y -= view === "whole" ? 2.4 : 1.5;
  mountains.scale.y = 1.15;
  tintMountains(mountains, rock);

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

function paint(canvas: HTMLCanvasElement, look: Appearance, penguin: THREE.Object3D, view: PictureView = "avatar") {
  const stage = openStage();
  const camera = createCamera(look, view);
  const backdrop = view === "avatar" || view === "whole" ? findBackdrop(view, stage, look, camera) : undefined;
  stage.scene.add(penguin);
  stage.renderer.render(stage.scene, camera);
  stage.scene.remove(penguin);
  const context = getContext(canvas);
  if (backdrop) context.drawImage(backdrop, 0, 0, canvas.width, canvas.height);
  context.drawImage(stage.renderer.domElement, 0, 0, canvas.width, canvas.height);
}

export function findStill(look: Appearance, state: AgentState, view: PictureView = "avatar"): HTMLCanvasElement {
  const key = `${buildAppearanceKey(look)}-${state}-${view}`;
  const known = stills.get(key);
  if (known) return known;
  const penguin = createPenguin(look, state, true);
  penguin.animate(0, Infinity);
  const image = createCanvas(SCENE_PX * 2);
  paint(image, look, penguin.root, view);
  disposeObjects(penguin.root);
  // Montar aparências cria muitas imagens: as mais antigas dão lugar às novas.
  for (const oldest of stills.keys()) {
    if (stills.size < MAX_STILLS) break;
    stills.delete(oldest);
  }
  stills.set(key, image);
  return image;
}

/** O rosto do pinguim sobre a serra. Calmo, só os olhos se mexem. Cabe a quem usa recortar em círculo. */
export function createAvatar(look: Appearance, state: AgentState, size: number, isCalm: boolean): PortraitScene {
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
export function createStillAvatar(look: Appearance, state: AgentState, size: number): PortraitScene {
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
