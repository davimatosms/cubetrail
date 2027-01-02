// O palco grande, as miniaturas e o avatar redondo. Um desenho 3D só para as miniaturas.
import * as THREE from "three";
import { createGround, createMountains, createPine, findSnowHeight } from "@penguin/scenery";
import { paint } from "@penguin/shapes";
import { createRenderer, createStudio, createSun, disposeObjects } from "@penguin/stage";
import { BODIES } from "./cores";
import { createPenguin, headroom, type Look, type Slot } from "./pecas";
type State = Parameters<typeof createPenguin>[1];

function sky(top: string, bottom: string): THREE.Texture {
  const c = Object.assign(document.createElement("canvas"), { width: 4, height: 512 }), g = c.getContext("2d")!, d = g.createLinearGradient(0, 0, 0, 512);
  d.addColorStop(0, top); d.addColorStop(0.62, bottom); d.addColorStop(1, bottom); g.fillStyle = d; g.fillRect(0, 0, 4, 512);
  return Object.assign(new THREE.CanvasTexture(c), { colorSpace: THREE.SRGBColorSpace });
}
function tintMountains(m: THREE.Mesh, rock: string) { const p = m.material as THREE.MeshStandardMaterial; p.color.set(rock).multiplyScalar(1.5); p.emissive.set(rock); p.emissiveIntensity = 0.25; }

export function createStage(host: HTMLElement, look: Look) {
  const renderer = createRenderer(800, 800), scene = new THREE.Scene(), camera = new THREE.PerspectiveCamera(22, 1, 0.1, 140);
  renderer.setPixelRatio(Math.min(2, devicePixelRatio)); host.prepend(renderer.domElement);
  scene.environment = createStudio(renderer, 1).texture; scene.environmentIntensity = 1;
  const mountains = createMountains(); mountains.position.x += 7; mountains.position.y -= 1.2;
  const snow = paint("#fff", { roughness: 0.88, sheen: 0.4 }), green = paint("#2f7a63", { roughness: 0.85 });
  const ground = createGround((x, z) => findSnowHeight(x, z) * Math.min(1, Math.max(0, (Math.hypot(x, z) - 1.4) / 3)), snow);
  const pines = ([[-5.2, -7, 1.25], [-7.6, -10, 1.6], [6.4, -9.5, 1.3], [8.2, -7.6, 1.05], [3.9, -12, 1.4]] as const).map(([x, z, s]) => { const p = createPine(s, paint("#fff", { roughness: 0.9 }), green); p.position.set(x, findSnowHeight(x, z) - 0.25, z); return p; });
  scene.add(mountains, ground, ...pines, createSun({ color: "#fff3e2", intensity: 2.7, position: [-5, 9, 9], range: 8, shadowSize: 2048 }));
  let penguin = createPenguin(look, "idle"), state: State = "idle", turn = 0, wanted = 0, rise = headroom(look), last = 0, dressedAt = -9, now = 0;
  scene.add(penguin.root);
  const paintBackdrop = (l: Look) => { const { sky: top, horizon, rock } = BODIES[l.body]!; (scene.background as THREE.Texture | null)?.dispose?.(); scene.background = sky(top, horizon); scene.fog = new THREE.Fog(horizon, 16, 80); tintMountains(mountains, rock); snow.color.set(horizon).lerp(new THREE.Color("#fff"), 0.55); };
  paintBackdrop(look);
  const draw = (time: number) => {
    const elapsed = Math.min(0.1, time - last); last = now = time; turn += (wanted - turn) * (1 - Math.exp(-elapsed * 9)); rise += (headroom(look) - rise) * (1 - Math.exp(-elapsed * 6));
    penguin.animate(time, elapsed); penguin.root.rotation.y = turn;
    const pop = Math.max(0, 1 - (time - dressedAt) / 0.45); penguin.root.scale.setScalar(1 + Math.sin(pop * Math.PI) * 0.035);
    camera.position.set(0, 2.35 + rise * 0.4, 11.4 + rise * 2.4); camera.lookAt(0, 1.5 + rise * 0.45, 0); renderer.render(scene, camera);
  };
  const resize = () => { const { width, height } = host.getBoundingClientRect(); renderer.setSize(width, height); renderer.domElement.style.cssText = "position:absolute;inset:0;width:100%;height:100%"; camera.aspect = width / height; camera.updateProjectionMatrix(); };
  new ResizeObserver(resize).observe(host); resize();
  return {
    draw, turnBy: (x: number) => (wanted += x), turnTo: (x: number) => (wanted = x), lookAt: (g?: { x: number; y: number }) => penguin.lookAt(g),
    setState(next: State) { state = next; penguin.setState(next); },
    setLook(next: Look) { if (next.body !== look.body) paintBackdrop(next); look = next; scene.remove(penguin.root); disposeObjects(penguin.root); penguin = createPenguin(next, state); penguin.animate(now, Infinity); scene.add(penguin.root); dressedAt = now; },
  };
}

const PX = 264, small = createRenderer(PX, PX); small.setPixelRatio(1);
const studio = createStudio(small, 1).texture, ready = new Map<string, string>();
/** Onde a câmera olha para mostrar cada parte. */
const VIEW: Record<Slot | "all" | "avatar", [number, number]> = { head: [2.25, 7.4], face: [1.85, 5.6], neck: [1.15, 6.8], outfit: [1.0, 8.4], hand: [1.15, 8.4], all: [1.5, 10.6], avatar: [1.95, 6.7] };
export function picture(look: Look, view: keyof typeof VIEW, state: State = "idle"): string {
  const key = JSON.stringify([look, view, state]), known = ready.get(key); if (known) return known;
  const scene = new THREE.Scene(), { sky: top, horizon, rock } = BODIES[look.body]!, chance = Math.random; Math.random = () => 0;
  const penguin = createPenguin(look, state, view !== "all"); Math.random = chance; penguin.animate(0, Infinity);
  const plain = view !== "avatar" && view !== "all", extra = view === "head" || view === "all" ? headroom(look) * 0.55 : view === "avatar" ? headroom(look) * 0.8 : 0;
  scene.environment = studio; scene.environmentIntensity = 1.1; scene.add(penguin.root, createSun({ color: "#fff3e2", intensity: 2.9, position: [-5, 9, 9], range: 5, shadowSize: 1024 }));
  if (plain) scene.background = new THREE.Color("#232323"); else { const m = createMountains(); tintMountains(m, rock); m.position.x += 7; m.position.y -= view === "all" ? 2.4 : 1.5; scene.add(m); scene.background = sky(top, horizon); scene.fog = new THREE.Fog(horizon, 12, 92); }
  const [y, z] = VIEW[view], camera = new THREE.PerspectiveCamera(20, 1, 0.1, 120), side = view === "hand" ? 0.34 : 0; camera.position.set(side * 2.2, y + 0.15 + extra, z + extra * 3); camera.lookAt(side, y + extra, 0);
  small.render(scene, camera); const url = small.domElement.toDataURL("image/png"); disposeObjects(scene); ready.set(key, url); return url;
}
