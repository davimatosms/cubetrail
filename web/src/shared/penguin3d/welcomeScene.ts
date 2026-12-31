import * as THREE from "three";
import type { Agent } from "../../domain/agent";
import { createNight, PINES, plantPines } from "./night";
import { createPenguin } from "./penguin";
import { createCampfire, createGround, createMountains, createSnowfall, createSnowPaint, createTent, findSnowHeight } from "./scenery";
import type { Triple } from "./shapes";
import { createRenderer, disposeStage, type Scene3D } from "./stage";

type Look = Pick<Agent, "color" | "accessory">;

export type WelcomeView = "welcome" | "ai" | "team" | "arrival";

export interface WelcomeScene extends Scene3D {
  /** `covered` é a altura, em pontos, que o texto ocupa embaixo. Só a chegada usa. */
  resize: (width: number, height: number, covered: number) => void;
  show: (view: WelcomeView) => void;
}

/** Largura visível e o ponto para onde a câmera olha. Só ela anda: o lugar é o mesmo. */
const VIEWS: Record<WelcomeView, Triple> = { welcome: [18.5, -3.9, 3.1], ai: [11.5, -2.5, 2.35], team: [25, 0, 5.2], arrival: [18, 0, 0] };
const FAR_PINES: Triple[] = [...PINES, [-18, -9, 1.6], [19, -10, 1.6]];
const FIELD_OF_VIEW = 17;
const HALF_VIEW = Math.tan(THREE.MathUtils.degToRad(FIELD_OF_VIEW / 2));
const TRAVEL_SECONDS = 1.5;
const TIME_BEFORE_OPENING = 10;
/** Espaço entre os pés e o texto, em pontos. */
const FEET_GAP = 40;

const easeInOut = (t: number) => (t < 0.5 ? 4 * t ** 3 : 1 - (2 - 2 * t) ** 3 / 2);

/** O acampamento do primeiro uso, na tela inteira. Com `team`, a equipe chega andando. */
export function createWelcomeScene(guide: Look, team: Look[], firstView: WelcomeView, width: number, height: number): WelcomeScene {
  const renderer = createRenderer(width, height);
  const { scene, fog, sun, studio } = createNight(renderer, 15);
  const snow = createSnowPaint();
  scene.add(createGround(findSnowHeight, snow), createMountains());
  plantPines(scene, FAR_PINES, findSnowHeight, snow);
  const tent = createTent();
  tent.position.set(5.1, 0.05, -4.4);
  tent.rotation.y = -0.38;
  const fire = createCampfire();
  // Com um número par, o fogo aparece entre os dois do meio.
  const fireX = team.length > 0 && team.length % 2 === 0 ? 0 : 1.7;
  fire.root.position.set(fireX, findSnowHeight(fireX, -1.6), -1.6);
  const snowfall = createSnowfall(26);
  scene.add(tent, fire.root, snowfall.root);

  const host = createPenguin(guide, "idle");
  host.root.position.set(-0.6, findSnowHeight(-0.6, 0.4) - 0.03, 0.4);
  host.root.visible = team.length === 0;
  scene.add(host.root);

  const spacing = Math.min(3.5, 14 / Math.max(1, team.length));
  const walkers = team.map((look, i) => {
    const penguin = createPenguin(look, "done");
    scene.add(penguin.root);
    return { penguin, x: (i - (team.length - 1) / 2) * spacing, delay: 0.3 + i * 0.13 };
  });

  const camera = new THREE.PerspectiveCamera(FIELD_OF_VIEW, 1, 0.1, 220);
  const size = { width, height, covered: 0 };
  let view = firstView;
  let from = VIEWS[firstView];
  let departure = -Infinity;
  let now = 0;
  let isStill = false;

  const findView = (): Triple => {
    const progress = isStill ? 1 : easeInOut(Math.min(1, (now - departure) / TRAVEL_SECONDS));
    const [toWidth, toX, toY] = VIEWS[view];
    const between = (start: number, end: number) => start + (end - start) * progress;
    return [between(from[0], toWidth), between(from[1], toX), between(from[2], toY)];
  };

  function aim() {
    const [viewWidth, x, y] = findView();
    const aspect = size.width / size.height;
    // Em uma janela larga a cena abre para os lados, sem cortar em cima.
    const shown = Math.max(viewWidth, (viewWidth * aspect) / 1.6);
    const distance = shown / 2 / (HALF_VIEW * aspect);
    // Na chegada, os pés ficam logo acima do texto, em qualquer altura de janela.
    const feet = (size.height - size.covered - FEET_GAP) / size.height;
    const target = view === "arrival" ? (feet - 0.5) * (shown / aspect) : y;
    camera.aspect = aspect;
    camera.position.set(x, target + 1.15, distance);
    camera.lookAt(x, target, 0);
    camera.updateProjectionMatrix();
    fog.near = distance + 4;
    fog.far = distance + 75;
  }

  return {
    canvas: renderer.domElement,
    resize(newWidth, newHeight, covered) {
      Object.assign(size, { width: newWidth, height: newHeight, covered });
      renderer.setSize(newWidth, newHeight);
    },
    show(next) {
      if (next === view) return;
      from = findView();
      view = next;
      departure = now;
      host.root.visible = next !== "team";
      host.setState(next === "ai" ? "done" : "idle");
    },
    isMoving: () => now - departure < TRAVEL_SECONDS || (walkers.length > 0 && now < TRAVEL_SECONDS + 1),
    draw(time, elapsed) {
      now = time;
      isStill = elapsed === Infinity;
      const moment = time + TIME_BEFORE_OPENING;
      aim();
      fire.animate(moment);
      snowfall.animate(moment);
      host.animate(moment, elapsed);
      for (const { penguin, x, delay } of walkers) {
        const walked = isStill ? 1 : Math.min(1, Math.max(0, (now - delay) / TRAVEL_SECONDS));
        const current = x + 16 * (1 - walked) ** 3;
        const hop = Math.abs(Math.sin(walked * Math.PI * 5)) * 0.28 * (1 - walked);
        penguin.root.position.set(current, findSnowHeight(current, 0.5) - 0.03 + hop, 0.5);
        penguin.animate(moment, elapsed);
      }
      renderer.render(scene, camera);
    },
    dispose: () => disposeStage(renderer, scene, sun, studio),
  };
}
