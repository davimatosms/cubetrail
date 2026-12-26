import * as THREE from "three";

export type Triple = [number, number, number];

export function smoothStep(start: number, end: number, value: number): number {
  const progress = Math.min(1, Math.max(0, (value - start) / (end - start)));
  return progress * progress * (3 - 2 * progress);
}

export const SPHERE = new THREE.SphereGeometry(1, 48, 32);

export function paint(color: string, options: THREE.MeshPhysicalMaterialParameters = {}): THREE.MeshPhysicalMaterial {
  return new THREE.MeshPhysicalMaterial({ color, roughness: 0.5, ...options });
}

export function wool(color: string): THREE.MeshPhysicalMaterial {
  return paint(color, { roughness: 0.9, sheen: 0.7, sheenColor: new THREE.Color("#fff").lerp(new THREE.Color(color), 0.5) });
}

export function mesh(geometry: THREE.BufferGeometry, material: THREE.Material, position: Triple = [0, 0, 0], rotation: Triple = [0, 0, 0], scale: Triple = [1, 1, 1]): THREE.Mesh {
  const result = new THREE.Mesh(geometry, material);
  result.position.set(...position);
  result.rotation.set(...rotation);
  result.scale.set(...scale);
  result.castShadow = result.receiveShadow = true;
  return result;
}

export function capsule(radius: number, length: number): THREE.CapsuleGeometry {
  return new THREE.CapsuleGeometry(radius, length, 10, 20);
}

export function tube(points: Triple[], radius: number): THREE.TubeGeometry {
  return new THREE.TubeGeometry(new THREE.CatmullRomCurve3(points.map((point) => new THREE.Vector3(...point))), 60, radius, 14);
}

const BODY_HEIGHT = 1.24;
const BODY_DEPTH = 0.96;

/** O corpo é uma esfera esticada, mais larga embaixo. */
function bodyWidthAt(height: number): number {
  return 1 + 0.15 * smoothStep(0.35, -0.75, height) - 0.05 * smoothStep(0.2, 0.95, height);
}

export function createBodyGeometry(): THREE.BufferGeometry {
  const geometry = new THREE.SphereGeometry(1, 96, 64);
  const points = geometry.getAttribute("position");
  for (let i = 0; i < points.count; i++) {
    const height = points.getY(i);
    const width = bodyWidthAt(height);
    points.setXYZ(i, points.getX(i) * width, height * BODY_HEIGHT, points.getZ(i) * width * BODY_DEPTH);
  }
  geometry.computeVertexNormals();
  return geometry;
}

/** Ponto na frente do corpo. `offset` afasta da superfície. */
export function onBodyFront(x: number, y: number, offset = 0): Triple {
  const height = y / BODY_HEIGHT;
  const width = bodyWidthAt(height);
  return [x, y, Math.sqrt(Math.max(0, 1 - height * height - (x / width) ** 2)) * width * BODY_DEPTH + offset];
}
