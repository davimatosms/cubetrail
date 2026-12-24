/** Quem se incomoda com movimento consegue parar cada animação contínua da página. */
export function createPauseButton(onChange: (paused: boolean) => void): HTMLButtonElement {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "pause-button";
  button.textContent = "Pause animation";
  let isPaused = false;
  button.addEventListener("click", () => {
    isPaused = !isPaused;
    button.textContent = isPaused ? "Play animation" : "Pause animation";
    onChange(isPaused);
  });
  return button;
}
