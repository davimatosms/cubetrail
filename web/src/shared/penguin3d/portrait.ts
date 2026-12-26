import * as THREE from "three";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { createPenguin, type Gaze } from "./penguin";
import { createRenderer, createStudio, createSun, disposeObjects, disposeStage, type Scene3D } from "./stage";

export interface PortraitScene extends Scene3D {
  setState: (state: AgentState) => void;
  setAgent: (agent: Pick<Agent, "color" | "accessory">, state: AgentState) => void;
  lookAt: (gaze: Gaze | undefined) => void;
}

/** Um pinguim de corpo inteiro sobre fundo transparente. */
export function createPortrait(agent: Pick<Agent, "color" | "accessory">, state: AgentState, width: number, height: number): PortraitScene {
  const renderer = createRenderer(width, height);
  const scene = new THREE.Scene();
  const studio = createStudio(renderer, 1);
  scene.environment = studio.texture;
  scene.environmentIntensity = 0.95;
  const floor = new THREE.Mesh(new THREE.PlaneGeometry(20, 20), new THREE.ShadowMaterial({ opacity: 0.4 }));
  floor.rotation.x = -Math.PI / 2;
  floor.receiveShadow = true;
  const sun = createSun({ color: "#fff3e2", intensity: 2.4, position: [-5, 9, 9], range: 5, shadowSize: 1024 });
  let penguin = createPenguin(agent, state);
  scene.add(sun, floor, penguin.root);

  const camera = new THREE.PerspectiveCamera(20, width / height, 0.1, 60);
  camera.position.set(0, 2.3, 13.2);
  camera.lookAt(0, 1.62, 0);

  return {
    canvas: renderer.domElement,
    setState: (next) => penguin.setState(next),
    setAgent(next, nextState) {
      scene.remove(penguin.root);
      disposeObjects(penguin.root);
      penguin = createPenguin(next, nextState);
      scene.add(penguin.root);
    },
    lookAt: (gaze) => penguin.lookAt(gaze),
    draw(time, elapsed) {
      penguin.animate(time, elapsed);
      renderer.render(scene, camera);
    },
    dispose: () => disposeStage(renderer, scene, sun, studio),
  };
}
