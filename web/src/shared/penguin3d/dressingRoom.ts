import * as THREE from "three";
import type { Appearance } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { createPenguin } from "./penguin";
import { findHeadroom } from "./pieces";
import type { PortraitScene } from "./portrait";
import { COLOR_VIEWS, createColorSky, createGround, createMountains, createPine, findSnowHeight, tintMountains } from "./scenery";
import { paint, type Triple } from "./shapes";
import { createRenderer, createStudio, createSun, disposeObjects, disposeStage } from "./stage";

const PINES: Triple[] = [[-5.2, -7, 1.25], [-7.6, -10, 1.6], [6.4, -9.5, 1.3], [8.2, -7.6, 1.05], [3.9, -12, 1.4]];
const POP_S = 0.45;

export interface DressingRoom extends PortraitScene {
  /** Gira o pinguim, em radianos. */
  turnBy: (angle: number) => void;
  resize: (width: number, height: number) => void;
}

/** O pinguim grande na neve, com o cenário na cor dele, para montar a aparência. */
export function createDressingRoom(agent: Appearance, state: AgentState, width: number, height: number): DressingRoom {
  const renderer = createRenderer(width, height);
  const scene = new THREE.Scene();
  const studio = createStudio(renderer, 1);
  scene.environment = studio.texture;
  const mountains = createMountains();
  mountains.position.x += 7;
  mountains.position.y -= 1.2;
  const snow = paint("#fff", { roughness: 0.88, sheen: 0.4 });
  // Plano no meio, para os pés encostarem no chão.
  const ground = createGround((x, z) => findSnowHeight(x, z) * Math.min(1, Math.max(0, (Math.hypot(x, z) - 1.4) / 3)), snow);
  const sun = createSun({ color: "#fff3e2", intensity: 2.7, position: [-5, 9, 9], range: 8, shadowSize: 2048 });
  const green = paint("#2f7a63", { roughness: 0.85 });
  for (const [x, z, size] of PINES) {
    const pine = createPine(size, paint("#fff", { roughness: 0.9 }), green);
    pine.position.set(x, findSnowHeight(x, z) - 0.25, z);
    scene.add(pine);
  }
  let penguin = createPenguin(agent, state);
  scene.add(mountains, ground, sun, penguin.root);

  const camera = new THREE.PerspectiveCamera(22, width / height, 0.1, 140);
  const findRise = () => findHeadroom(agent.look?.head ?? agent.accessory);
  let rise = findRise();
  let turn = 0;
  let wantedTurn = 0;
  let pop = 0;

  function paintBackdrop() {
    const { sky, horizon, rock } = COLOR_VIEWS[agent.color];
    if (scene.background instanceof THREE.Texture) scene.background.dispose();
    scene.background = createColorSky(sky, horizon, 0.62);
    scene.fog = new THREE.Fog(horizon, 16, 80);
    tintMountains(mountains, rock);
    snow.color.set(horizon).lerp(new THREE.Color("#fff"), 0.55);
  }
  paintBackdrop();

  return {
    canvas: renderer.domElement,
    isMoving: () => pop > 0 || Math.abs(wantedTurn - turn) > 0.002,
    turnBy: (angle) => (wantedTurn += angle),
    lookAt: (gaze) => penguin.lookAt(gaze),
    setState(next) {
      state = next;
      penguin.setState(next);
    },
    setAgent(next, nextState) {
      const hasNewColor = next.color !== agent.color;
      [agent, state] = [next, nextState];
      if (hasNewColor) paintBackdrop();
      scene.remove(penguin.root);
      disposeObjects(penguin.root);
      penguin = createPenguin(next, nextState);
      penguin.animate(0, Infinity);
      scene.add(penguin.root);
      pop = 1;
    },
    resize(nextWidth, nextHeight) {
      renderer.setSize(nextWidth, nextHeight);
      camera.aspect = nextWidth / nextHeight;
      camera.updateProjectionMatrix();
    },
    draw(time, elapsed) {
      turn += (wantedTurn - turn) * (1 - Math.exp(-elapsed * 9));
      rise += (findRise() - rise) * (1 - Math.exp(-elapsed * 6));
      pop = Math.max(0, pop - elapsed / POP_S);
      penguin.animate(time, elapsed);
      penguin.root.rotation.y = turn;
      penguin.root.scale.setScalar(1 + Math.sin(pop * Math.PI) * 0.035);
      camera.position.set(0, 2.35 + rise * 0.4, 11.4 + rise * 2.4);
      camera.lookAt(0, 1.5 + rise * 0.45, 0);
      renderer.render(scene, camera);
    },
    dispose: () => disposeStage(renderer, scene, sun, studio),
  };
}
