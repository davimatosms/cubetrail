import * as THREE from "three";
import type { AgentColor, Appearance } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { SCARF_COLORS } from "../../domain/look";
import { createAccessory, createLaptop, createMug, createScarf, createThoughtCloud } from "./accessories";
import { dress, placeInHand } from "./pieces";
import { capsule, createBodyGeometry, mesh, onBodyFront, paint, smoothStep, SPHERE, type Triple } from "./shapes";

const { PI, sin } = Math;
const BODY_Y = 1.275;
const FOOT_Y = 0.075;

const COLORS: Record<AgentColor, { body: string; wing: string }> = {
  lime: { body: "#8ccf2e", wing: "#4f8f10" },
  violet: { body: "#8a78ff", wing: "#5540d8" },
  blue: { body: "#3a92ff", wing: "#1656d6" },
  teal: { body: "#2cc7ab", wing: "#0c8474" },
  pink: { body: "#ff86b5", wing: "#d84486" },
  red: { body: "#f2665a", wing: "#b9322b" },
  ice: { body: "#aebfee", wing: "#5f78b8" },
  classic: { body: "#323a58", wing: "#1b2138" },
  orange: { body: "#ff9440", wing: "#d15c10" },
  gold: { body: "#f5c02f", wing: "#b98206" },
  mint: { body: "#9be8c8", wing: "#45a884" },
  blush: { body: "#f7bccb", wing: "#cf7f97" },
};

interface Pose {
  /** Cada mão como se fosse a do lado direito. A outra é espelhada. */
  left: Triple;
  right: Triple;
  lookX?: number;
  lookY?: number;
  beakOpen?: number;
  tilt?: number;
  lean?: number;
  joy?: number;
  sadness?: number;
  thought?: number;
  laptop?: number;
  mug?: number;
}

const RELAXED_HAND: Triple = [1.2, -0.52, 0.18];

const POSES: Record<AgentState, Pose> = {
  idle: { left: [0.24, -0.4, 1.24], right: [0.24, -0.4, 1.24], beakOpen: 0.4, mug: 1 },
  thinking: { left: RELAXED_HAND, right: [0.26, 0.02, 1.2], lookX: 0.9, lookY: 1.2, tilt: 0.09, thought: 1 },
  working: { left: [0.5, -0.58, 1.2], right: [0.5, -0.58, 1.2], lookY: -1, beakOpen: 0.35, lean: 0.07, laptop: 1 },
  waiting: { left: RELAXED_HAND, right: [1.42, 1.05, 0.4], lookY: 0.1, beakOpen: 0.85, tilt: -0.09, lean: 0.06 },
  done: { left: [1.36, 1.12, 0.25], right: [1.36, 1.12, 0.25], beakOpen: 1, joy: 1 },
  error: { left: [1.08, -0.72, 0.42], right: [1.08, -0.72, 0.42], lookY: -1.1, lean: 0.13, sadness: 1 },
};

/** Parado, sem a caneca. */
const EMPTY_HANDED: Pose = { left: RELAXED_HAND, right: RELAXED_HAND, beakOpen: 0.4 };
const HOLDING: Pose = { ...EMPTY_HANDED, right: [0.98, -0.2, 0.86] };

export interface Penguin {
  root: THREE.Group;
  /** Desenha o instante `time`, em segundos. `elapsed` infinito vai direto para a pose. Devolve falso quando nada mudou, o que só acontece com um pinguim calmo. */
  animate: (time: number, elapsed: number) => boolean;
  /** A pose muda aos poucos nos próximos instantes desenhados. */
  setState: (state: AgentState) => void;
  /** De -1 a 1 em cada eixo. Sem valor, volta a olhar para onde a pose manda. */
  lookAt: (gaze: Gaze | undefined) => void;
}

export interface Gaze {
  x: number;
  y: number;
}

/** Calmo, só os olhos se mexem. */
export function createPenguin({ color, accessory, look }: Appearance, initialState: AgentState, isCalm = false): Penguin {
  const colors = COLORS[color];
  const root = new THREE.Group();
  const body = new THREE.Group();
  root.add(body);
  body.add(mesh(createBodyGeometry(), createSkin(colors.body)));
  if (!look) {
    body.add(createAccessory(accessory));
    if (accessory !== "bowtie") body.add(createScarf(SCARF_COLORS[color]));
  }

  const wingPaint = paint(colors.wing, { roughness: 0.55, sheen: 0.5, sheenColor: new THREE.Color(colors.body) });
  const orange = paint("#ff9a3d", { roughness: 0.38, clearcoat: 0.4 });
  const eyes = createEyes(body);
  const brows = createBrows(body, wingPaint);
  const beak = createBeak(body, orange);
  const wings = [-1, 1].map((side) => {
    const wing = mesh(SPHERE, wingPaint);
    body.add(wing);
    return { side, wing, hand: new THREE.Vector3(side * RELAXED_HAND[0], RELAXED_HAND[1], RELAXED_HAND[2]) };
  });
  const rightWing = wings.at(-1);
  const held = look ? dress(body, wings.map(({ wing }) => wing), look, color) : undefined;
  const feet = [-1, 1].map((side) => createFoot(root, side, orange));
  const laptop = createLaptop();
  const mug = createMug();
  const cloud = createThoughtCloud();
  body.add(laptop, mug, cloud);
  const stars = createStars(body);

  let state = initialState;
  // Sem valor, o estado acabou de mudar e o próximo instante desenhado é o primeiro dele.
  let changedAt: number | undefined = 0;
  const now = { lookX: 0, lookY: 0, beakOpen: 0, tilt: 0, lean: 0, joy: 0, sadness: 0, thought: 0, laptop: 0, mug: 0, turn: 0 };
  let gaze: Gaze | undefined;
  // Dois pinguins juntos não podem piscar ao mesmo tempo.
  const phase = Math.random() * 6;
  let wasBlinking = false;

  function animate(time: number, elapsed: number): boolean {
    const t = time + phase;
    const pose = state === "idle" && look && look.hand !== "mug" ? (held ? HOLDING : EMPTY_HANDED) : POSES[state];
    changedAt ??= time;
    const age = time - changedAt;
    const step = 1 - Math.exp(-elapsed * 9);
    const target: Partial<typeof now> = gaze ? { ...pose, lookX: gaze.x * 1.2, lookY: gaze.y * 1.2, turn: gaze.x * 0.4 } : { ...pose, lookX: findLookX(state, pose.lookX ?? 0, t) };
    let change = 0;
    for (const key of Object.keys(now) as (keyof typeof now)[]) {
      const move = ((target[key] ?? 0) - now[key]) * step;
      now[key] += move;
      change += Math.abs(move);
    }

    const hop = !isCalm && state === "done" && age < 1.5 ? Math.abs(sin((age / 0.5) * PI)) * 0.55 * (1 - age / 1.7) : 0;
    const headShake = !isCalm && state === "error" && age < 0.8 ? sin(age * 24) * 0.16 * (1 - age / 0.8) : 0;
    const breath = isCalm ? 0 : sin(t * 1.9) * 0.012;
    const stretch = hop * 0.05;
    const sway = isCalm ? 0 : state === "waiting" ? sin(t * 1.6) * 0.035 : state === "working" ? sin(t * 2.6) * 0.012 : 0;
    body.position.y = BODY_Y + hop - now.sadness * 0.06;
    body.scale.set(1 - breath * 0.5 - stretch, 1 + breath + stretch, 1 - breath * 0.5 - stretch);
    body.rotation.set(now.lean, headShake + now.turn, now.tilt + sway);
    for (const foot of feet) foot.position.y = FOOT_Y + hop * 0.92;

    // Uma imagem parada não pode sair de olhos fechados.
    const isBlinking = Number.isFinite(elapsed) && t % 4.3 < 0.14;
    for (const { side, eye, open, happy } of eyes) {
      eye.position.set(...onBodyFront(side * 0.27 + now.lookX * 0.055, 0.5 + now.lookY * 0.05, 0.012));
      open.scale.y = Math.max(0.05, (isBlinking ? 0.08 : 1) * (1 - now.joy) * (1 - now.sadness * 0.22));
      open.visible = now.joy < 0.5;
      happy.visible = !open.visible;
    }
    for (const brow of brows) showAt(brow, now.sadness);
    beak.openTo(now.beakOpen);

    for (const { side, wing, hand } of wings) {
      const [x, y, z] = side < 0 ? pose.left : pose.right;
      const before = hand.clone();
      hand.lerp(isCalm ? new THREE.Vector3(x * side, y, z) : findHandTarget(state, [x, y, z], side, t), step);
      change += hand.distanceTo(before);
      placeWing(wing, side, hand);
    }
    // O notebook e a nuvem de pensamento precisam do espaço da mão.
    if (held && rightWing) {
      held.visible = now.laptop < 0.05 && now.thought < 0.05;
      placeInHand(held, rightWing.wing);
    }
    showAt(laptop, now.laptop);
    showAt(mug, now.mug);
    mug.position.y = wings.reduce((sum, { hand }) => sum + hand.y, 0) / wings.length + 0.06;
    showAt(cloud, now.thought);
    cloud.position.y = isCalm ? 0 : sin(t * 1.4) * 0.05;
    stars.forEach(({ star, size }, i) => {
      const glow = size * now.joy * (isCalm ? 1 : 0.75 + 0.35 * sin(t * 5 + i * 1.7));
      star.visible = now.joy > 0.1;
      star.scale.set(glow, glow * 1.5, glow * 0.5);
      star.rotation.y = isCalm ? 0 : t * 1.5;
    });
    const hasChanged = !isCalm || change > 0.004 || isBlinking !== wasBlinking;
    wasBlinking = isBlinking;
    return hasChanged;
  }

  return {
    root,
    animate,
    setState(next) {
      if (next === state) return;
      state = next;
      changedAt = undefined;
    },
    lookAt(next) {
      gaze = next;
    },
  };
}

function findLookX(state: AgentState, resting: number, t: number): number {
  if (state === "thinking") return sin(t * 0.9) > -0.2 ? resting : resting * -0.8;
  if (state === "working") return sin(t * 2.2) * 0.7;
  if (state === "idle") return Math.abs(sin(t * 0.23)) > 0.92 ? 1 : 0;
  return resting;
}

function findHandTarget(state: AgentState, [x, y, z]: Triple, side: number, t: number): THREE.Vector3 {
  const target = new THREE.Vector3(x * side, y, z);
  if (state === "waiting" && side > 0) {
    const wave = sin(t * 7) * 0.28 * (sin(t * 1.5) > -0.35 ? 1 : 0.12);
    target.x += wave;
    target.y -= Math.abs(wave) * 0.25;
  }
  if (state === "working") target.y += Math.max(0, sin(t * 13 + (side > 0 ? PI : 0))) * 0.09;
  if (state === "done") target.y += sin(t * 9) * 0.07;
  if (state === "idle") target.y += smoothStep(0.93, 0.99, sin(t * 0.55)) * 0.36; // Um gole.
  return target;
}

/** A asa é uma esfera esticada do ombro até a mão. */
function placeWing(wing: THREE.Mesh, side: number, hand: THREE.Vector3) {
  const shoulder = new THREE.Vector3(side * 0.88, 0.2, 0.08);
  const reach = hand.clone().sub(shoulder);
  wing.position.copy(shoulder).addScaledVector(reach, 0.5);
  wing.scale.set(0.15, reach.length() / 2 + 0.1, 0.225);
  wing.quaternion.setFromUnitVectors(new THREE.Vector3(0, 1, 0), reach.normalize());
}

function showAt(object: THREE.Object3D, amount: number) {
  object.visible = amount > 0.05;
  object.scale.setScalar(Math.max(0.01, amount));
}

const skins = new Map<string, THREE.CanvasTexture>();

/** Pinta o rosto e a barriga ponto a ponto, para a borda ficar macia e sem emenda. Demora, então cada cor é pintada uma vez. */
function paintSkin(color: string): THREE.CanvasTexture {
  const known = skins.get(color);
  if (known) return known;
  const width = 1024;
  const height = 512;
  const canvas = Object.assign(document.createElement("canvas"), { width, height });
  const context = canvas.getContext("2d");
  if (!context) throw new Error("canvas is not available");
  const image = context.createImageData(width, height);
  const { r, g, b } = new THREE.Color(color).convertLinearToSRGB();
  const channels = [
    [r * 255, 255],
    [g * 255, 252],
    [b * 255, 246],
  ] as const;
  for (let row = 0; row < height; row++)
    for (let column = 0; column < width; column++) {
      const down = (row / height) * PI;
      const around = (column / width) * 2 * PI;
      const x = Math.abs(Math.cos(around) * sin(down));
      const y = Math.cos(down);
      const isFront = sin(around) * sin(down) > 0;
      const face = Math.hypot((x - 0.24) / 0.37, (y - 0.42) / 0.37);
      const cheeks = Math.hypot(x / 0.56, (y - 0.24) / 0.29);
      const belly = Math.hypot(x / 0.68, (y + 0.52) / 0.55);
      const white = isFront ? 1 - smoothStep(0.95, 1.03, Math.min(face, cheeks, belly)) : 0;
      const pixel = (row * width + column) * 4;
      channels.forEach(([base, light], i) => (image.data[pixel + i] = Math.min(255, base * (1 + 0.1 * y)) * (1 - white) + light * white));
      image.data[pixel + 3] = 255;
    }
  context.putImageData(image, 0, 0);
  const map = Object.assign(new THREE.CanvasTexture(canvas), { colorSpace: THREE.SRGBColorSpace, anisotropy: 8 });
  skins.set(color, map);
  return map;
}

function createSkin(color: string): THREE.MeshPhysicalMaterial {
  const map = paintSkin(color);
  return new THREE.MeshPhysicalMaterial({
    map,
    emissiveMap: map,
    emissive: "#ffffff",
    emissiveIntensity: 0.1,
    roughness: 0.52,
    sheen: 0.7,
    sheenRoughness: 0.45,
    sheenColor: new THREE.Color("#dfe8ff"),
  });
}

function createEyes(body: THREE.Group) {
  const black = paint("#0b0d18", { roughness: 0.08, clearcoat: 1 });
  const shine = new THREE.MeshBasicMaterial({ color: "#fff" });
  return [-1, 1].map((side) => {
    const eye = new THREE.Group();
    const open = new THREE.Group();
    const happy = mesh(new THREE.TorusGeometry(0.115, 0.028, 12, 30, PI), black, [0, -0.05, 0.04]);
    open.add(
      mesh(SPHERE, black, [0, 0, 0], [0, 0, 0], [0.118, 0.17, 0.06]),
      mesh(SPHERE, shine, [0.04, 0.065, 0.052], [0, 0, 0], [0.038, 0.047, 0.014]),
      mesh(SPHERE, shine, [-0.038, -0.07, 0.05], [0, 0, 0], [0.018, 0.021, 0.009]),
    );
    eye.add(open, happy);
    eye.rotation.set(-0.25, side * 0.3, 0);
    body.add(eye);
    return { side, eye, open, happy };
  });
}

function createBrows(body: THREE.Group, material: THREE.Material): THREE.Mesh[] {
  const blush = paint("#ff9db5", { roughness: 0.85, transparent: true, opacity: 0.8 });
  return [-1, 1].map((side) => {
    const brow = mesh(capsule(0.034, 0.17), material, onBodyFront(side * 0.29, 0.77, 0.03), [-0.45, side * 0.3, PI / 2 - side * 0.42]);
    body.add(brow, mesh(SPHERE, blush, onBodyFront(side * 0.5, 0.25, -0.01), [-0.1, side * 0.62, 0], [0.105, 0.064, 0.014]));
    return brow;
  });
}

function createBeak(body: THREE.Group, orange: THREE.Material) {
  const [x, y, z] = onBodyFront(0, 0.335, 0.05);
  const mouth = mesh(SPHERE, paint("#7a1f33"), [x, y, z - 0.05]);
  const lower = mesh(SPHERE, paint("#f07f26", { roughness: 0.4 }), [x, y, z - 0.035], [0, 0, 0], [0.108, 0.042, 0.135]);
  body.add(mesh(SPHERE, orange, [x, y, z], [0.12, 0, 0], [0.155, 0.078, 0.175]), mouth, lower);
  return {
    openTo(amount: number) {
      mouth.scale.set(0.1, 0.03 + amount * 0.085, 0.1);
      mouth.position.y = y - 0.05 - amount * 0.045;
      lower.position.y = y - 0.06 - amount * 0.12;
      lower.rotation.x = 0.25 + amount * 0.35;
    },
  };
}

function createFoot(root: THREE.Group, side: number, orange: THREE.Material): THREE.Group {
  const foot = new THREE.Group();
  for (const toe of [-1, 0, 1]) foot.add(mesh(SPHERE, orange, [toe * 0.12, 0, -Math.abs(toe) * 0.05], [0, toe * 0.25, 0], [0.1, 0.075, 0.27]));
  foot.position.set(side * 0.4, FOOT_Y, 0.6);
  root.add(foot);
  return foot;
}

function createStars(body: THREE.Group) {
  const places: Triple[] = [[-1.35, 1.5, 0.12], [1.4, 1.75, 0.15], [-0.75, 1.95, 0.09], [0.8, 2.1, 0.08]];
  return places.map(([x, y, size]) => {
    const star = mesh(new THREE.OctahedronGeometry(1), new THREE.MeshBasicMaterial({ color: "#ffe08a" }), [x, y, 0.3]);
    star.castShadow = false;
    body.add(star);
    return { star, size };
  });
}
