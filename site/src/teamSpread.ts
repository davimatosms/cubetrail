/** Quanto do percurso cada par de cartões espera antes de sair de trás do Coder. */
const DELAY_PER_PAIR = 0.28;
const TRAVEL = 0.6;
const STACKED_TILT_DEG = 5;

const clamp = (value: number) => Math.min(1, Math.max(0, value));
const easeOut = (value: number) => 1 - (1 - value) ** 3;

/**
 * Empilha a equipe atrás do Coder e a abre para os lados conforme a rolagem.
 * O CSS já define a posição final, então sem este código a equipe aparece aberta.
 */
export function spreadTeamOnScroll(section: HTMLElement): void {
  const stage = section.querySelector<HTMLElement>(".team-stage");
  const cards = [...section.querySelectorAll<HTMLElement>(".cards > li")];
  const center = cards.find((card) => card.dataset.order === "0");
  if (!stage || !center) return;
  section.classList.add("is-scroll-driven");

  let frame = 0;
  const update = () => {
    frame = 0;
    const box = section.getBoundingClientRect();
    const pinnedDistance = section.offsetHeight - stage.offsetHeight;
    // Preso na tela: conta a rolagem dentro da seção. Solto (celular): conta a entrada dos cartões.
    const progress = pinnedDistance > 40 ? -box.top / (pinnedDistance * 0.85) : (innerHeight * 0.75 - box.top) / (innerHeight * 0.6);
    cards.forEach((card) => {
      const order = Number(card.dataset.order);
      if (order === 0) return;
      const opened = easeOut(clamp((clamp(progress) - (order - 1) * DELAY_PER_PAIR) / TRAVEL));
      const closed = 1 - opened;
      const x = (center.offsetLeft + center.offsetWidth / 2 - card.offsetLeft - card.offsetWidth / 2) * closed;
      const y = (center.offsetTop + center.offsetHeight / 2 - card.offsetTop - card.offsetHeight / 2) * closed;
      const side = card.offsetLeft < center.offsetLeft ? -1 : 1;
      card.style.transform = `translate(${x}px, ${y}px) rotate(${side * order * STACKED_TILT_DEG * closed}deg)`;
      card.style.setProperty("--label", String(clamp(opened * 2 - 1)));
    });
  };
  const schedule = () => { frame ||= requestAnimationFrame(update); };
  addEventListener("scroll", schedule, { passive: true });
  addEventListener("resize", schedule);
  update();
}
