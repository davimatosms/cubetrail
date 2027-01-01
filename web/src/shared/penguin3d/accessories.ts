import * as THREE from "three";
import { RoundedBoxGeometry } from "three/addons/geometries/RoundedBoxGeometry.js";
import type { AgentAccessory } from "../../domain/agent";
import { capsule, mesh, onBodyFront, paint, SPHERE, tube, wool, type Triple } from "./shapes";

const { PI } = Math;
const SIDES = [-1, 1];

export function createAccessory(accessory: AgentAccessory): THREE.Group {
  return BUILDERS[accessory]();
}

const BUILDERS: Record<AgentAccessory, () => THREE.Group> = {
  none: () => new THREE.Group(),
  beret: createBeret,
  headphones: createHeadphones,
  glasses: createGlasses,
  hardhat: createHardhat,
  gradcap: createGradcap,
  bowtie: createBowtie,
  megaphone: createMegaphone,
  visor: createVisor,
};

function createBeret() {
  const felt = wool("#23243a");
  const beret = new THREE.Group();
  beret.add(
    mesh(SPHERE, felt, [0, 0, 0], [0, 0, 0], [0.8, 0.22, 0.78]),
    mesh(new THREE.TorusGeometry(0.56, 0.075, 20, 60), felt, [-0.05, -0.13, 0], [PI / 2, 0, 0]),
    mesh(capsule(0.035, 0.12), felt, [0.02, 0.25, 0], [0, 0, -0.3]),
  );
  beret.position.set(0.08, 1.15, -0.02);
  beret.rotation.set(-0.12, 0, -0.16);
  return beret;
}

function createHeadphones() {
  const plastic = paint("#20222f", { roughness: 0.32, clearcoat: 0.8 });
  const cushion = paint("#3b3e55", { roughness: 0.9 });
  const light = paint("#5cc4ff", { emissive: "#2f9bff", emissiveIntensity: 1.2 });
  const band = Array.from({ length: 31 }, (_, i): Triple => [Math.cos((PI * i) / 30) * 1.06, 0.42 + Math.sin((PI * i) / 30) * 0.82, 0]);
  const headphones = new THREE.Group();
  headphones.add(mesh(tube(band, 0.068), plastic));
  for (const side of SIDES)
    headphones.add(
      mesh(new THREE.CylinderGeometry(0.27, 0.27, 0.19, 48), plastic, [side * 1.05, 0.4, 0], [0, 0, PI / 2]),
      mesh(new THREE.TorusGeometry(0.2, 0.08, 20, 48), cushion, [side * 0.96, 0.4, 0], [0, PI / 2, 0]),
      mesh(new THREE.CylinderGeometry(0.13, 0.13, 0.03, 40), light, [side * 1.15, 0.4, 0], [0, 0, PI / 2]),
    );
  return headphones;
}

function createGlasses() {
  const frame = paint("#171926", { roughness: 0.22, clearcoat: 1 });
  const glasses = new THREE.Group();
  for (const side of SIDES) {
    const center = onBodyFront(side * 0.275, 0.5, 0.1);
    const arm: Triple[] = [[center[0] + side * 0.22, center[1], center[2] - 0.03], onBodyFront(side * 0.74, 0.54, 0.05), onBodyFront(side * 0.9, 0.55, 0.02)];
    glasses.add(mesh(new THREE.TorusGeometry(0.24, 0.036, 20, 64), frame, center, [-0.14, side * 0.2, 0]), mesh(tube(arm, 0.026), frame));
  }
  glasses.add(mesh(capsule(0.028, 0.07), frame, onBodyFront(0, 0.53, 0.07), [0, 0, PI / 2]));
  return glasses;
}

function createHardhat() {
  const shell = paint("#ffc22e", { roughness: 0.3, clearcoat: 0.8 });
  const hardhat = new THREE.Group();
  hardhat.add(
    mesh(new THREE.SphereGeometry(0.8, 64, 40, 0, PI * 2, 0, PI / 2), shell, [0, 0, 0], [0, 0, 0], [1, 0.86, 1]),
    mesh(new THREE.CylinderGeometry(0.92, 0.94, 0.07, 72), shell, [0, 0, 0.05]),
    mesh(new THREE.CylinderGeometry(0.16, 0.13, 0.15, 40), paint("#2b2d3d"), [0, 0.28, 0.8], [PI / 2 - 0.1, 0, 0]),
    mesh(new THREE.CylinderGeometry(0.12, 0.12, 0.03, 40), paint("#fff6cf", { emissive: "#ffe9a0", emissiveIntensity: 2 }), [0, 0.29, 0.88], [PI / 2 - 0.1, 0, 0]),
  );
  for (const x of [-0.22, 0, 0.22]) hardhat.add(mesh(new THREE.TorusGeometry(0.72, 0.055, 16, 60, PI), shell, [x, 0, 0], [0, PI / 2, 0], [1, 0.93, 1]));
  hardhat.position.set(0, 0.98, -0.03);
  hardhat.rotation.x = -0.12;
  return hardhat;
}

function createGradcap() {
  const felt = wool("#262840");
  const gold = paint("#ffc94a");
  const cord: Triple[] = [[0, 0.26, 0], [0.5, 0.27, 0.3], [0.8, 0.2, 0.42], [0.83, -0.16, 0.44]];
  const gradcap = new THREE.Group();
  gradcap.add(
    mesh(new THREE.CylinderGeometry(0.62, 0.7, 0.32, 48), felt),
    mesh(new RoundedBoxGeometry(1.45, 0.07, 1.45, 5, 0.03), felt, [0, 0.2, 0], [0, PI / 4, 0]),
    mesh(SPHERE, gold, [0, 0.26, 0], [0, 0, 0], [0.07, 0.04, 0.07]),
    mesh(tube(cord, 0.022), gold),
    mesh(capsule(0.055, 0.14), gold, [0.83, -0.24, 0.44]),
  );
  gradcap.position.set(0, 1.13, 0);
  gradcap.rotation.set(-0.06, 0, -0.1);
  return gradcap;
}

function createBowtie() {
  const satin = paint("#5b40ea", { roughness: 0.55, sheen: 0.6 });
  const [x, y, z] = onBodyFront(0, -0.05, 0.1);
  const bowtie = new THREE.Group();
  for (const side of SIDES)
    bowtie.add(
      mesh(SPHERE, satin, [x + side * 0.2, y, z], [0, side * 0.3, side * 0.12], [0.19, 0.15, 0.08]),
      mesh(SPHERE, satin, [x + side * 0.3, y, z - 0.03], [0, side * 0.3, 0], [0.09, 0.19, 0.07]),
    );
  bowtie.add(mesh(SPHERE, paint("#8a75ff"), [x, y, z + 0.05], [0, 0, 0], [0.085, 0.1, 0.08]));
  return bowtie;
}

function createMegaphone() {
  const shell = paint("#fff4e2", { roughness: 0.3, clearcoat: 0.8, side: THREE.DoubleSide });
  const trim = paint("#ffc22e", { roughness: 0.3, clearcoat: 0.8 });
  const megaphone = new THREE.Group();
  megaphone.add(
    mesh(new THREE.CylinderGeometry(0.4, 0.13, 0.62, 56, 1, true), shell, [0, 0.3, 0]),
    mesh(new THREE.TorusGeometry(0.4, 0.045, 18, 60), trim, [0, 0.61, 0], [PI / 2, 0, 0]),
    mesh(new THREE.CylinderGeometry(0.14, 0.14, 0.2, 40), trim, [0, -0.08, 0]),
    mesh(capsule(0.05, 0.2), paint("#2b2d3d"), [0, 0.05, 0.22]),
  );
  megaphone.position.set(0.3, 0.02, 1.2);
  megaphone.rotation.set(0.5, 0, -1.05);
  megaphone.scale.setScalar(0.82);
  return megaphone;
}

function createVisor() {
  const band = paint("#1f9d68", { roughness: 0.5 });
  const shade = paint("#3ddc97", { roughness: 0.2, clearcoat: 1, emissive: "#1c8f5c", emissiveIntensity: 0.5, transparent: true, opacity: 0.9, side: THREE.DoubleSide });
  const visor = new THREE.Group();
  visor.add(
    mesh(new THREE.TorusGeometry(0.8, 0.07, 20, 80), band, [0, 0, 0], [PI / 2, 0, 0], [1, 1, 1.6]),
    mesh(new THREE.CylinderGeometry(1.2, 1.2, 0.05, 72, 1, false, -PI / 2.6, PI / 1.3), shade, [0, -0.05, 0.06], [0.22, 0, 0], [0.76, 1, 0.98]),
  );
  visor.position.set(0, 1.04, 0);
  visor.rotation.x = -0.04;
  return visor;
}

export function createScarf(color: string): THREE.Group {
  const knit = wool(color);
  const scarf = new THREE.Group();
  scarf.add(
    mesh(new THREE.TorusGeometry(1, 0.1, 20, 90), knit, [0, -0.1, 0], [PI / 2 + 0.1, 0, 0], [1.045, 1, 1.9]),
    mesh(SPHERE, knit, [0.42, -0.2, 0.98], [0, 0.35, 0], [0.17, 0.19, 0.12]),
    mesh(capsule(0.1, 0.3), knit, [0.36, -0.46, 0.99], [0.05, 0.35, 0.12], [1.05, 1, 0.5]),
    mesh(capsule(0.1, 0.24), knit, [0.52, -0.46, 0.99], [0.05, 0.35, -0.16], [1.05, 1, 0.5]),
  );
  return scarf;
}

export function createLaptop(): THREE.Group {
  const metal = paint("#d4daea", { roughness: 0.3, metalness: 0.3 });
  const laptop = new THREE.Group();
  laptop.add(
    mesh(new RoundedBoxGeometry(1.15, 0.05, 0.74, 6, 0.025), metal),
    mesh(new RoundedBoxGeometry(1.15, 0.76, 0.045, 6, 0.022), metal, [0, 0.38, 0.4], [0.16, 0, 0]),
    mesh(new THREE.OctahedronGeometry(0.1), paint("#5cc4ff", { emissive: "#2f9bff", emissiveIntensity: 1 }), [0, 0.4, 0.435], [0.16, 0.78, 0], [1, 1, 0.2]),
  );
  laptop.position.set(0, -0.66, 1.3);
  return laptop;
}

export function createMug(): THREE.Group {
  const ceramic = paint("#fff4e2", { roughness: 0.35, clearcoat: 0.6 });
  const mug = new THREE.Group();
  mug.add(
    mesh(new THREE.CylinderGeometry(0.2, 0.18, 0.36, 40), ceramic),
    mesh(new THREE.TorusGeometry(0.11, 0.035, 14, 36), ceramic, [0.22, 0, 0]),
    mesh(new THREE.CylinderGeometry(0.17, 0.17, 0.02, 36), paint("#6b3a1c", { roughness: 0.3 }), [0, 0.175, 0]),
  );
  mug.position.set(0, -0.36, 1.32);
  return mug;
}

export function createThoughtCloud(): THREE.Group {
  const vapor = paint("#fff", { roughness: 0.9, emissive: "#8fa6ff", emissiveIntensity: 0.25 });
  const cloud = new THREE.Group();
  cloud.add(mesh(SPHERE, vapor, [0.92, 1.2, 0.2], [0, 0, 0], [0.08, 0.08, 0.08]), mesh(SPHERE, vapor, [1.08, 1.42, 0.2], [0, 0, 0], [0.13, 0.13, 0.13]));
  const puffs: Triple[] = [[1.2, 1.75, 0.22], [1.44, 1.82, 0.26], [1.67, 1.73, 0.2], [1.42, 1.65, 0.21]];
  for (const [x, y, radius] of puffs) cloud.add(mesh(SPHERE, vapor, [x, y, 0.2], [0, 0, 0], [radius, radius * 0.85, radius * 0.8]));
  return cloud;
}
