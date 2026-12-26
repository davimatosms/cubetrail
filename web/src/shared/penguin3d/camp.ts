import * as THREE from "three";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { createPenguin } from "./penguin";
import { createCampfire, createGround, createMountains, createPine, createSky, createSnowfall, createSnowPaint, createTent, findSnowHeight } from "./scenery";
import { paint, type Triple } from "./shapes";
import { createRenderer, createStudio, createSun, disposeStage, type Scene3D } from "./stage";

export type CampMember = Pick<Agent, "id" | "color" | "accessory">;

/** Onde um pinguim aparece, em pontos da tela. */
export interface CampSpot {
  id: string;
  x: number;
  head: number;
  /** Igual para toda a fila, para os nomes ficarem alinhados. */
  feet: number;
}

export interface CampScene extends Scene3D {
  resize: (width: number, height: number) => CampSpot[];
  setState: (id: string, state: AgentState) => void;
}

const ONE_ROW_MAX = 6;
const FIELD_OF_VIEW = 17;
// Quem já tinha terminado quando a tela abriu não comemora de novo.
const TIME_BEFORE_OPENING = 10;
const PINES: Triple[] = [[-12.5, -8, 1.45], [-10.2, -11, 1.15], [-7, -14, 1.2], [-3.2, -15, 1], [3.5, -14.5, 1.1], [12.6, -9, 1.5], [10.4, -13, 1.2], [15, -12, 1.4], [-15.5, -12, 1.5]];

export function createCamp(team: CampMember[], findState: (id: string) => AgentState, width: number, height: number): CampScene {
  const hasTwoRows = team.length > ONE_ROW_MAX;
  const perRow = hasTwoRows ? Math.ceil(team.length / 2) : team.length;
  const spacing = hasTwoRows ? 4.2 : 3.55;
  // Com poucos agentes a câmera não chega mais perto, para os nomes caberem no quadro.
  const viewWidth = spacing * Math.max(hasTwoRows ? 6 : 4.4, perRow + 0.35);
  // A fila de trás fica em um degrau, para não sumir atrás da outra.
  const findStep = (z: number) => (hasTwoRows ? THREE.MathUtils.smoothstep(-z, -0.6, 3.2) * 3.5 : 0);
  const findGround = (x: number, z: number) => findSnowHeight(x, z) + findStep(z);

  const renderer = createRenderer(width, height);
  const scene = new THREE.Scene();
  const studio = createStudio(renderer, 0.7);
  scene.environment = studio.texture;
  scene.environmentIntensity = 0.95;
  scene.background = createSky();
  const fog = new THREE.Fog("#3f5397");
  scene.fog = fog;
  const sun = createSun({ color: "#d3dfff", intensity: 1.9, position: [-7, 11, 15], range: viewWidth * 0.75, shadowSize: 2048 });
  scene.add(sun, new THREE.HemisphereLight("#9db2ff", "#55649c", 1));

  const snow = createSnowPaint();
  const green = paint("#1f5a55", { roughness: 0.9 });
  const mountains = createMountains();
  mountains.position.y = findStep(-9);
  scene.add(createGround(findGround, snow), mountains);
  for (const [x, z, size] of PINES) {
    const pine = createPine(size, snow, green);
    pine.position.set(x * (hasTwoRows ? 1.25 : 1), findGround(x, z) + 0.15, z);
    pine.rotation.y = x;
    scene.add(pine);
  }
  const tent = createTent();
  tent.position.set(hasTwoRows ? 6.6 : 5.1, 0.05 + findStep(-9), hasTwoRows ? -9 : -4.4);
  tent.rotation.y = -0.38;
  const fire = createCampfire();
  const fireZ = hasTwoRows ? -6.6 : -2.1;
  // Com um número ímpar há alguém no meio, na frente do fogo.
  fire.root.position.set(!hasTwoRows && team.length % 2 ? spacing / 2 : 0, findGround(0, fireZ), fireZ);
  const snowfall = createSnowfall(viewWidth * 1.3);
  scene.add(tent, fire.root, snowfall.root);

  const states = new Map(team.map(({ id }) => [id, findState(id)]));
  const members = team.map((member, i) => {
    const isBack = hasTwoRows && i < perRow;
    const column = hasTwoRows && !isBack ? i - perRow : i;
    const rowLength = hasTwoRows && !isBack ? team.length - perRow : perRow;
    const x = (column - (rowLength - 1) / 2) * spacing;
    const z = hasTwoRows ? (isBack ? -4.4 : 2.6) : 0.4 - Math.abs(x) * 0.05;
    const penguin = createPenguin(member, findState(member.id));
    penguin.root.position.set(x, findGround(x, z) - 0.03, z);
    penguin.root.rotation.y = -x * 0.03;
    scene.add(penguin.root);
    return { id: member.id, penguin, isBack };
  });

  const camera = new THREE.PerspectiveCamera(FIELD_OF_VIEW, 1, 0.1, 200);

  function resize(newWidth: number, newHeight: number): CampSpot[] {
    renderer.setSize(newWidth, newHeight);
    camera.aspect = newWidth / newHeight;
    const distance = viewWidth / 2 / (Math.tan(THREE.MathUtils.degToRad(FIELD_OF_VIEW / 2)) * camera.aspect);
    // Em um quadro estreito, olhar mais de cima abre lugar para os nomes entre as duas filas.
    const tilt = THREE.MathUtils.clamp(0.08 * (1328 / newWidth) ** 1.5, 0.08, 0.36);
    camera.position.set(0, hasTwoRows ? 2.95 + distance * tilt : 2.7, distance);
    camera.lookAt(0, hasTwoRows ? 2.95 : 1.55, 0);
    camera.updateProjectionMatrix();
    camera.updateMatrixWorld();
    fog.near = distance + 4;
    fog.far = distance + 75;

    const project = (penguin: THREE.Object3D, y: number, z: number) => {
      const point = penguin.position.clone().add(new THREE.Vector3(0, y, z)).project(camera);
      return { x: ((point.x + 1) / 2) * newWidth, y: ((1 - point.y) / 2) * newHeight };
    };
    const spots = members.map(({ id, penguin, isBack }) => {
      const feet = project(penguin.root, -0.12, 1.05);
      return { id, isBack, x: feet.x, feet: feet.y, head: project(penguin.root, 2.9, 0).y };
    });
    return spots.map(({ id, isBack, x, head }) => ({ id, x, head, feet: Math.max(...spots.filter((spot) => spot.isBack === isBack).map(({ feet }) => feet)) }));
  }
  resize(width, height);

  return {
    canvas: renderer.domElement,
    resize,
    isResting: () => [...states.values()].every((state) => state === "idle"),
    setState(id, state) {
      states.set(id, state);
      members.find((member) => member.id === id)?.penguin.setState(state);
    },
    draw(time, elapsed) {
      const now = time + TIME_BEFORE_OPENING;
      fire.animate(now);
      snowfall.animate(now);
      for (const { penguin } of members) penguin.animate(now, elapsed);
      renderer.render(scene, camera);
    },
    dispose: () => disposeStage(renderer, scene, sun, studio),
  };
}
