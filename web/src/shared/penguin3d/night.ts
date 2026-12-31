import * as THREE from "three";
import { createPine, createSky } from "./scenery";
import { paint, type Triple } from "./shapes";
import { createStudio, createSun } from "./stage";

/** x, z e tamanho de cada pinheiro. */
export const PINES: Triple[] = [[-12.5, -8, 1.45], [-10.2, -11, 1.15], [-7, -14, 1.2], [-3.2, -15, 1], [3.5, -14.5, 1.1], [12.6, -9, 1.5], [10.4, -13, 1.2], [15, -12, 1.4], [-15.5, -12, 1.5]];

/** O céu e a luz da noite, iguais em todo acampamento. */
export function createNight(renderer: THREE.WebGLRenderer, sunRange: number) {
  const scene = new THREE.Scene();
  const studio = createStudio(renderer, 0.7);
  scene.environment = studio.texture;
  scene.environmentIntensity = 0.95;
  scene.background = createSky();
  const fog = new THREE.Fog("#3f5397");
  scene.fog = fog;
  const sun = createSun({ color: "#d3dfff", intensity: 1.9, position: [-7, 11, 15], range: sunRange, shadowSize: 2048 });
  scene.add(sun, new THREE.HemisphereLight("#9db2ff", "#55649c", 1));
  return { scene, fog, sun, studio };
}

export function plantPines(scene: THREE.Scene, pines: Triple[], findGround: (x: number, z: number) => number, snow: THREE.Material) {
  const green = paint("#1f5a55", { roughness: 0.9 });
  for (const [x, z, size] of pines) {
    const pine = createPine(size, snow, green);
    pine.position.set(x, findGround(x, z) + 0.15, z);
    pine.rotation.y = x;
    scene.add(pine);
  }
}
