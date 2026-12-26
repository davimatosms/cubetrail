import * as THREE from "three";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { createPenguin } from "./penguin";
import { createRenderer, createStudio, createSun, disposeStage, type Scene3D } from "./stage";

export interface PortraitScene extends Scene3D {
  setState: (state: AgentState) => void;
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
  const penguin = createPenguin(agent, state);
  scene.add(sun, floor, penguin.root);

  const camera = new THREE.PerspectiveCamera(20, width / height, 0.1, 60);
  camera.position.set(0, 2.3, 13.2);
  camera.lookAt(0, 1.62, 0);

  return {
    canvas: renderer.domElement,
    setState: penguin.setState,
    draw(time, elapsed) {
      penguin.animate(time, elapsed);
      renderer.render(scene, camera);
    },
    dispose: () => disposeStage(renderer, scene, sun, studio),
  };
}
