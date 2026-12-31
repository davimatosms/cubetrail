/** Cobre o vídeo com a capa. O clique toca com som, e a capa volta no fim. Sem este código, o vídeo mostra os próprios controles. */
export function startFilm(card: HTMLElement): void {
  const video = card.querySelector("video");
  const cover = card.querySelector<HTMLButtonElement>(".film-cover");
  if (!video || !cover) return;
  cover.hidden = false;
  video.inert = true; // Atrás da capa, o teclado não deve parar no vídeo.
  cover.addEventListener("click", () => {
    cover.hidden = true;
    video.inert = false;
    video.focus();
    void video.play().catch(() => {}); // Se falhar, os controles do vídeo continuam ali.
  });
  video.addEventListener("ended", () => {
    if (document.fullscreenElement) void document.exitFullscreen();
    cover.hidden = false;
    const hadFocus = document.activeElement === video;
    video.inert = true;
    if (hadFocus) cover.focus({ preventScroll: true });
  });
}
