// Os pinguins da abertura: andam em fila, param com frio, piscam e seguem.
// Cada folha tem 11 quadros: 0 a 7 andando, 8 parado, 9 encolhido de frio, 10 piscando.
// Em uma de cada dez visitas, alguém de fora entra no fim da fila.

const NAMES = ["architect", "coder", "reviewer", "devops", "guide"];
/** O Mestre da montanha dá um golpe no ar em vez de tremer: é o quadro 9 da folha dele. */
const MASTER = "master";
const VISITORS = [MASTER, "snowboarder", "accordionist", "fisher"];
const VISITOR_CHANCE = 0.1;
const FRAME = 360;
const FEET_IN_FRAME = 316 / FRAME;
const STANDING = 8;
const COLD = 9;
const BLINKING = 10;
const WALK_FRAMES = 8;

/** Tamanho do quadro e linha dos pés, em partes da altura da abertura. */
const SIZE = 0.25;
const PATH = 0.955;
/** No celular, cabem ao menos três pinguins na tela. */
const MAX_WIDTH_SHARE = 0.34;
const SECONDS_PER_WALK_CYCLE = 0.9;
/** Distância de um ciclo de passos, em larguras do pinguim. Evita que os pés deslizem. */
const STRIDE = 0.36;
const GAP = 0.86;
const SNOWFLAKES = 70;

type Action = "walk" | "stand" | "shiver";
type Walker = { name: string; sheet: HTMLImageElement; x: number; phase: number; action: Action; left: number; blinkIn: number; depth: number };
type Flake = { x: number; y: number; size: number; speed: number; sway: number };

/** `?visitor=master` mostra um visitante sem depender da sorte. */
export function pickVisitor(search: string, luck: number, choice: number): string | undefined {
  const asked = new URLSearchParams(search).get("visitor");
  if (asked && VISITORS.includes(asked)) return asked;
  return luck < VISITOR_CHANCE ? VISITORS[Math.floor(choice * VISITORS.length)] : undefined;
}

const between = (min: number, max: number) => min + Math.random() * (max - min);

export async function startWalkers(hero: HTMLElement, isStill: boolean): Promise<void> {
  const canvas = hero.querySelector<HTMLCanvasElement>(".walkers");
  const pen = canvas?.getContext("2d");
  if (!canvas || !pen) return;

  const visitor = pickVisitor(location.search, Math.random(), Math.random());
  const names = visitor ? [visitor, ...NAMES] : NAMES;
  const sheets = await Promise.all(names.map(loadSheet));
  let width = 0;
  let height = 0;
  let size = 0;
  let pathY = 0;
  const resize = () => {
    const ratio = Math.min(devicePixelRatio, 2);
    width = canvas.clientWidth;
    height = canvas.clientHeight;
    canvas.width = Math.round(width * ratio);
    canvas.height = Math.round(height * ratio);
    pen.setTransform(ratio, 0, 0, ratio, 0, 0);
    size = Math.min(height * SIZE, width * MAX_WIDTH_SHARE);
    pathY = height * PATH;
  };
  resize();

  // A unidade de x é a largura do pinguim, então a fila se mantém em qualquer tela.
  const lineStart = Math.max(-0.2, (width / size - (names.length - 1) * GAP) / 2 - 0.5);
  const walkers = sheets.map<Walker>((sheet, index) => ({
    name: names[index] ?? "", sheet, x: lineStart + index * GAP, phase: index * 0.37, action: "walk", left: between(2, 7), blinkIn: between(1, 5), depth: index % 2 ? 0.05 : 0,
  }));
  const flakes = Array.from({ length: SNOWFLAKES }, (): Flake => ({ x: Math.random(), y: Math.random(), size: between(0.8, 2.6), speed: between(0.03, 0.08), sway: between(0, 6) }));

  let time = 0;
  const draw = () => {
    pen.clearRect(0, 0, width, height);
    [...walkers].sort((a, b) => a.depth - b.depth).forEach(drawWalker);
    pen.fillStyle = "rgb(255 255 255 / .75)";
    for (const flake of flakes) {
      pen.beginPath();
      pen.arc((flake.x + Math.sin(time * 0.6 + flake.sway) * 0.008) * width, flake.y * height, flake.size, 0, Math.PI * 2);
      pen.fill();
    }
  };

  const drawWalker = (walker: Walker) => {
    const isShivering = walker.action === "shiver" && walker.name !== MASTER;
    const tremble = isShivering ? Math.sin(time * 70 + walker.phase) * size * 0.006 : 0;
    const x = walker.x * size + tremble;
    const feet = pathY + walker.depth * size;
    const frame = walker.action === "walk" ? Math.floor(walker.phase * WALK_FRAMES) % WALK_FRAMES : walker.action === "shiver" ? COLD : walker.blinkIn < 0.14 ? BLINKING : STANDING;

    pen.save();
    pen.translate(x + size * 0.56, feet);
    pen.scale(1, 0.13);
    const shadow = pen.createRadialGradient(0, 0, 0, 0, 0, size * 0.5);
    shadow.addColorStop(0, "rgb(62 52 140 / .5)");
    shadow.addColorStop(1, "rgb(62 52 140 / 0)");
    pen.fillStyle = shadow;
    pen.fillRect(-size, -size, size * 2, size * 2);
    pen.restore();

    pen.drawImage(walker.sheet, frame * FRAME, 0, FRAME, FRAME, x, feet - size * FEET_IN_FRAME, size, size);
    if (isShivering) drawBreath(x + size * 0.8, feet - size * 0.5, walker.phase);
  };

  /** Vapor que sai do bico no frio. */
  const drawBreath = (x: number, y: number, offset: number) => {
    for (let puff = 0; puff < 3; puff++) {
      const age = (time * 0.7 + offset + puff / 3) % 1;
      pen.fillStyle = `rgb(255 255 255 / ${0.55 * Math.sin(age * Math.PI)})`;
      pen.beginPath();
      pen.arc(x + age * size * 0.28, y - age * size * 0.1, size * (0.02 + age * 0.05), 0, Math.PI * 2);
      pen.fill();
    }
  };

  const move = (seconds: number) => {
    time += seconds;
    const last = width / size + 0.3;
    for (const walker of walkers) {
      walker.left -= seconds;
      walker.blinkIn = walker.blinkIn < 0 ? between(1.5, 5) : walker.blinkIn - seconds;
      if (walker.left < 0) chooseNext(walker);
      if (walker.action !== "walk" || isBlocked(walker)) continue;
      walker.phase += seconds / SECONDS_PER_WALK_CYCLE;
      walker.x += (seconds / SECONDS_PER_WALK_CYCLE) * STRIDE;
      if (walker.x > last) walker.x = Math.min(-1.1, ...walkers.map((other) => other.x - GAP));
    }
    for (const flake of flakes) flake.y = flake.y > 1.02 ? -0.02 : flake.y + flake.speed * seconds;
  };

  /** Quem vem atrás espera quem parou na frente. */
  const isBlocked = (walker: Walker) => {
    const blocked = walkers.some((other) => other !== walker && other.x > walker.x && other.x - walker.x < GAP * 0.8);
    if (blocked) Object.assign(walker, { action: "stand", left: between(0.4, 1) });
    return blocked;
  };

  const chooseNext = (walker: Walker) => {
    const wasWalking = walker.action === "walk";
    walker.action = wasWalking ? (Math.random() < 0.65 ? "shiver" : "stand") : "walk";
    walker.left = wasWalking ? between(1.6, 3) : between(5, 11);
  };

  if (isStill) {
    walkers.forEach((walker) => { walker.action = "stand"; });
    draw();
    addEventListener("resize", () => { resize(); draw(); });
    return;
  }

  let isVisible = true;
  let frame = 0;
  let before = 0;
  const loop = (now: number) => {
    move(Math.min(0.05, (now - before) / 1000));
    before = now;
    draw();
    frame = requestAnimationFrame(loop);
  };
  const refresh = () => {
    cancelAnimationFrame(frame);
    if (!isVisible) return;
    before = performance.now();
    frame = requestAnimationFrame(loop);
  };
  new IntersectionObserver(([entry]) => { isVisible = entry?.isIntersecting ?? true; refresh(); }).observe(hero);
  addEventListener("resize", () => { resize(); draw(); });
}

async function loadSheet(name: string): Promise<HTMLImageElement> {
  const sheet = new Image();
  sheet.src = `./images/walk-${name}.webp`;
  await sheet.decode();
  return sheet;
}
