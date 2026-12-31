import type { Scene3D } from "./stage";

const FRAME_MS = 1000 / 30;

/** Anima a cena até a função devolvida ser chamada. Para sozinha fora da tela e com a janela escondida. */
export function playScene(scene: Scene3D): () => void {
  const start = performance.now();
  let last = start;
  let request = 0;
  const next = (now: number) => {
    request = requestAnimationFrame(next);
    // Uma folga, porque a tela nem sempre atualiza em múltiplos exatos do intervalo.
    if (!scene.isMoving?.() && now - last < (scene.isResting?.() ? 2 * FRAME_MS : FRAME_MS) - 2) return;
    scene.draw((now - start) / 1000, Math.min(0.1, (now - last) / 1000));
    last = now;
  };
  const observer = new IntersectionObserver((entries) => {
    cancelAnimationFrame(request);
    if (entries.at(-1)?.isIntersecting) request = requestAnimationFrame(next);
  });
  observer.observe(scene.canvas);
  return () => {
    observer.disconnect();
    cancelAnimationFrame(request);
  };
}
