import * as THREE from "three";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { createPenguin } from "./penguin";
import type { Triple } from "./shapes";

export interface Portrait {
  canvas: HTMLCanvasElement;
  draw: (time: number, elapsed: number) => void;
  dispose: () => void;
}

/** Um pinguim de corpo inteiro sobre fundo transparente. */
export function createPortrait(agent: Pick<Agent, "color" | "accessory">, state: AgentState, width: number, height: number): Portrait {
  const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: true, powerPreference: "low-power" });
  renderer.setPixelRatio(Math.min(2, window.devicePixelRatio));
  renderer.setSize(width, height);
  renderer.toneMapping = THREE.NeutralToneMapping;
  renderer.shadowMap.enabled = true;
  renderer.shadowMap.type = THREE.PCFSoftShadowMap;

  const scene = new THREE.Scene();
  const studio = createStudio(renderer);
  scene.environment = studio.texture;
  scene.environmentIntensity = 0.95;
  const floor = new THREE.Mesh(new THREE.PlaneGeometry(20, 20), new THREE.ShadowMaterial({ opacity: 0.4 }));
  floor.rotation.x = -Math.PI / 2;
  floor.receiveShadow = true;
  const sun = createSun();
  const penguin = createPenguin(agent, state);
  scene.add(sun, floor, penguin.root);

  const camera = new THREE.PerspectiveCamera(20, width / height, 0.1, 60);
  camera.position.set(0, 2.3, 13.2);
  camera.lookAt(0, 1.62, 0);

  return {
    canvas: renderer.domElement,
    draw(time, elapsed) {
      penguin.animate(time, elapsed);
      renderer.render(scene, camera);
    },
    dispose() {
      disposeObjects(scene);
      sun.dispose();
      studio.dispose();
      renderer.dispose();
      // O navegador só permite alguns desenhos 3D abertos ao mesmo tempo.
      renderer.forceContextLoss();
    },
  };
}

function createSun(): THREE.DirectionalLight {
  const sun = new THREE.DirectionalLight("#fff3e2", 2.4);
  sun.position.set(-5, 9, 9);
  sun.castShadow = true;
  sun.shadow.mapSize.set(1024, 1024);
  sun.shadow.radius = 6;
  sun.shadow.bias = -0.0004;
  sun.shadow.normalBias = 0.03;
  Object.assign(sun.shadow.camera, { left: -5, right: 5, top: 3.5, bottom: -3.5, near: 1, far: 60 });
  return sun;
}

/** Painéis de luz em volta: dão volume e reflexos macios. */
function createStudio(renderer: THREE.WebGLRenderer): THREE.WebGLRenderTarget {
  const studio = new THREE.Scene();
  studio.background = new THREE.Color("#39466f");
  const addPanel = (color: string, intensity: number, position: Triple, width: number, height: number) => {
    const material = new THREE.MeshBasicMaterial({ color: new THREE.Color(color).multiplyScalar(intensity), side: THREE.DoubleSide });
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

function disposeObjects(scene: THREE.Scene) {
  scene.traverse((object) => {
    if (!(object instanceof THREE.Mesh)) return;
    const { geometry, material } = object as THREE.Mesh<THREE.BufferGeometry, THREE.Material>;
    geometry.dispose();
    if (material instanceof THREE.MeshPhysicalMaterial) material.map?.dispose();
    material.dispose();
  });
}
