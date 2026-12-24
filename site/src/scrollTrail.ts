/**
 * Troca a barra de rolagem por uma trilha com o cubo do logo. A rolagem continua a do navegador:
 * roda, teclado e toque não passam por aqui. Em telas de toque, o CSS mantém a barra original.
 * Só aparece depois da abertura, para não cortar a cena.
 */
export function startScrollTrail(hero: HTMLElement | null): void {
  const page = document.documentElement;
  const trail = document.createElement("div");
  trail.className = "trail";
  trail.setAttribute("aria-hidden", "true");
  const thumb = document.createElement("img");
  thumb.className = "trail-thumb";
  thumb.src = "./images/icon.svg";
  thumb.alt = "";
  thumb.draggable = false;
  trail.append(thumb);
  document.body.append(trail);

  const update = () => {
    trail.classList.toggle("is-visible", !hero || hero.getBoundingClientRect().bottom <= 0);
    const distance = page.scrollHeight - innerHeight;
    trail.style.setProperty("--progress", String(distance > 0 ? Math.min(1, Math.max(0, scrollY / distance)) : 0));
  };

  /** Onde o cubo foi segurado, para ele não pular para o centro do cursor. */
  let grabbedAt = 0;
  const follow = (event: PointerEvent) => {
    const { top, height } = trail.getBoundingClientRect();
    const progress = (event.clientY - grabbedAt - top) / (height - thumb.offsetHeight);
    scrollTo({ top: progress * (page.scrollHeight - innerHeight), behavior: "instant" });
  };
  trail.addEventListener("pointerdown", (event) => {
    if (event.button !== 0) return;
    event.preventDefault();
    grabbedAt = event.target === thumb ? event.clientY - thumb.getBoundingClientRect().top : thumb.offsetHeight / 2;
    trail.setPointerCapture(event.pointerId);
    trail.classList.add("is-dragging");
    follow(event);
  });
  trail.addEventListener("pointermove", (event) => { if (trail.hasPointerCapture(event.pointerId)) follow(event); });
  trail.addEventListener("lostpointercapture", () => trail.classList.remove("is-dragging"));

  addEventListener("scroll", update, { passive: true });
  // A altura também muda quando as imagens e as fontes carregam.
  new ResizeObserver(update).observe(document.body);
  addEventListener("resize", update);
  update();
}
