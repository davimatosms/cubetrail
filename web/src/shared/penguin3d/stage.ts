import * as THREE from "three";
import type { Triple } from "./shapes";

/** Uma cena pronta para entrar na página. Os tempos são em segundos. */
export interface Scene3D {
  canvas: HTMLCanvasElement;
  /** `elapsed` infinito vai direto para a pose final. */
  draw: (time: number, elapsed: number) => void;
  /** Sem ninguém em ação, a cena é desenhada na metade das vezes, para poupar a bateria. */
  isResting?: () => boolean;
  /** Enquanto a câmera anda, a cena é desenhada em todo quadro, para não tremer. */
  isMoving?: () => boolean;
  dispose: () => void;
}

export function createRenderer(width: number, height: number): THREE.WebGLRenderer {
  const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true, powerPreference: "low-power" });
  renderer.setPixelRatio(Math.min(2, window.devicePixelRatio));
  renderer.setSize(width, height);
  renderer.toneMapping = THREE.NeutralToneMapping;
  renderer.shadowMap.enabled = true;
  renderer.shadowMap.type = THREE.PCFSoftShadowMap;
  return renderer;
}

interface SunOptions {
  color: string;
  intensity: number;
  position: Triple;
  /** Até onde, para cada lado, as sombras aparecem. */
  range: number;
  shadowSize: number;
}

export function createSun({ color, intensity, position, range, shadowSize }: SunOptions): THREE.DirectionalLight {
  const sun = new THREE.DirectionalLight(color, intensity);
  sun.position.set(...position);
  sun.castShadow = true;
  sun.shadow.mapSize.set(shadowSize, shadowSize);
  sun.shadow.radius = 6;
  sun.shadow.bias = -0.0004;
  sun.shadow.normalBias = 0.03;
  Object.assign(sun.shadow.camera, { left: -range, right: range, top: range * 0.7, bottom: -range * 0.7, near: 1, far: 60 });
  return sun;
}

/** Painéis de luz em volta: dão volume e reflexos macios. */
export function createStudio(renderer: THREE.WebGLRenderer, strength: number): THREE.WebGLRenderTarget {
  const studio = new THREE.Scene();
  studio.background = new THREE.Color("#39466f").multiplyScalar(strength);
  const addPanel = (color: string, intensity: number, position: Triple, width: number, height: number) => {
    const material = new THREE.MeshBasicMaterial({ color: new THREE.Color(color).multiplyScalar(intensity * strength), side: THREE.DoubleSide });
    const panel = new THREE.Mesh(new THREE.PlaneGeometry(width, height), material);
    panel.position.set(...position);
    panel.lookAt(0, 0, 0);
    studio.add(panel);
  };
  addPanel("#dfe8ff", 5, [-5, 7, 5], 6, 5);
  addPanel("#ffd9b0", 3, [7, 2, 4], 4, 6);
  addPanel("#8fb0ff", 4, [0, 5, -8], 10, 3);
  const generator = new THREE.PMREMGenerator(renderer);
  const target = generator.fromScene(studio, 0.05);
  generator.dispose();
  disposeObjects(studio);
  return target;
}

export function disposeStage(renderer: THREE.WebGLRenderer, scene: THREE.Scene, sun: THREE.DirectionalLight, studio: THREE.WebGLRenderTarget) {
  disposeObjects(scene);
  if (scene.background instanceof THREE.Texture) scene.background.dispose();
  sun.dispose();
  studio.dispose();
  renderer.dispose();
  // O navegador só permite alguns desenhos 3D abertos ao mesmo tempo.
  renderer.forceContextLoss();
}

export function disposeObjects(root: THREE.Object3D) {
  root.traverse((object) => {
    if (!(object instanceof THREE.Mesh || object instanceof THREE.Points)) return;
    const { geometry, material } = object as THREE.Mesh<THREE.BufferGeometry, THREE.Material>;
    geometry.dispose();
    if (material instanceof THREE.MeshPhysicalMaterial) material.map?.dispose();
    material.dispose();
  });
}
