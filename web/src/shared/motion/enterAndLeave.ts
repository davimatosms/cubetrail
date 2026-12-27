interface Motion {
  /** De onde o elemento vem, e para onde volta ao sair. */
  from: string;
  duration: number;
  origin?: string;
}

const EASING = "cubic-bezier(0.2, 0, 0, 1)";

const PANEL: Motion = { from: "translateX(24px)", duration: 220 };
const DIALOG: Motion = { from: "translateY(12px)", duration: 180 };
const MESSAGE: Motion = { from: "translateY(8px)", duration: 180 };

/** O ajuste do app fica em `data-animations`. O do Mac sempre vence. */
function hasMotion(): boolean {
  return document.documentElement.dataset.animations !== "off" && !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function enter(element: HTMLElement, { from, duration, origin = "" }: Motion) {
  // O jsdom não anima.
  if (!hasMotion() || !("animate" in element)) return;
  element.animate([{ transform: from, transformOrigin: origin, opacity: 0 }, { transformOrigin: origin }], { duration, easing: EASING });
}

/**
 * O React tira o elemento da tela na hora. Uma cópia sem função fica no lugar e faz a saída.
 * Precisa ser chamada antes de o elemento sair da página.
 */
function leave(element: HTMLElement, { from, duration, origin = "" }: Motion, shadow = "") {
  if (!hasMotion() || !("animate" in element)) return;
  const { left, top, width, height } = element.getBoundingClientRect();
  if (width === 0) return;
  const ghost = element.cloneNode(true) as HTMLElement;
  ghost.inert = true;
  ghost.setAttribute("aria-hidden", "true");
  // Um iframe copiado abriria o arquivo de novo.
  for (const frame of ghost.querySelectorAll("iframe")) frame.remove();
  Object.assign(ghost.style, { position: "fixed", inset: "auto", left: `${left}px`, top: `${top}px`, width: `${width}px`, height: `${height}px`, maxWidth: "none", margin: "0", zIndex: "50", pointerEvents: "none" });
  if (shadow) ghost.style.boxShadow = shadow;
  document.body.append(ghost);
  copyScroll(element, ghost);
  const animation = ghost.animate([{ transformOrigin: origin }, { transform: from, transformOrigin: origin, opacity: 0 }], { duration, easing: EASING, fill: "forwards" });
  const remove = () => ghost.remove();
  animation.finished.then(remove, remove);
}

function copyScroll(from: HTMLElement, to: HTMLElement) {
  to.scrollTop = from.scrollTop;
  const copies = to.querySelectorAll("[role=region]");
  from.querySelectorAll("[role=region]").forEach((area, i) => copies[i]?.scrollTo(area.scrollLeft, area.scrollTop));
}

/** Para usar como `ref` de um painel lateral. */
export function animatePanel(panel: HTMLElement | null) {
  if (!panel) return;
  enter(panel, PANEL);
  return () => leave(panel, PANEL);
}

/** Para usar dentro do `ref` de um menu. Ele cresce a partir do botão que o abriu. */
export function animateMenu(menu: HTMLElement, align: "left" | "right", opensUp = false) {
  const motion: Motion = { from: "scale(0.94)", duration: 140, origin: `${align} ${opensUp ? "bottom" : "top"}` };
  enter(menu, motion);
  return () => leave(menu, motion);
}

/** Chame logo depois de abrir o diálogo, porque o fundo só existe a partir daí. */
export function enterDialog(dialog: HTMLDialogElement) {
  enter(dialog, DIALOG);
  if (hasMotion() && "animate" in dialog) dialog.animate([{ opacity: 0 }, {}], { duration: DIALOG.duration, pseudoElement: "::backdrop" });
}

export function leaveDialog(dialog: HTMLDialogElement) {
  // A cópia não tem fundo próprio, então a sombra escurece a tela no lugar dele.
  leave(dialog, DIALOG, "0 0 0 100vmax rgb(0 0 0 / 0.7)");
}

/** Um pedido de aprovação sobe mais devagar, para ser notado. */
export function enterMessage(message: HTMLElement, isApproval: boolean) {
  enter(message, isApproval ? { ...MESSAGE, duration: 240 } : MESSAGE);
}
