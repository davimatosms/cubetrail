// A esteira de apps. Sem JavaScript ou com movimento reduzido, os apps aparecem todos, parados.
import { createPauseButton } from "./pauseButton";

export function startMarquee(marquee: HTMLElement): void {
  for (const row of marquee.querySelectorAll("ul")) {
    // A cópia entra pela ponta quando a original sai, e o laço não tem emenda.
    const copy = row.cloneNode(true) as HTMLElement;
    copy.setAttribute("aria-hidden", "true");
    const track = document.createElement("div");
    track.className = "track";
    row.replaceWith(track);
    track.append(row, copy);
  }
  marquee.classList.add("is-moving");
  marquee.after(createPauseButton((isPaused) => marquee.classList.toggle("is-paused", isPaused)));
}
