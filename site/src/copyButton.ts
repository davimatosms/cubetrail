const FEEDBACK_MS = 2500;

/** O botão só existe com JavaScript. Sem ele, os comandos continuam selecionáveis. */
export function addCopyButton(container: HTMLElement): void {
  const code = container.querySelector("code");
  if (!code) return;

  const button = document.createElement("button");
  button.type = "button";
  button.className = "button copy-button";
  button.textContent = "Copiar comandos";

  const status = document.createElement("span");
  status.className = "visually-hidden";
  status.role = "status";

  let resetTimer: number | undefined;
  button.addEventListener("click", () => {
    void copyText(code).then((isCopied) => {
      const feedback = isCopied ? "Copiado" : "Selecionado, copie com o teclado";
      button.textContent = feedback;
      status.textContent = feedback;
      window.clearTimeout(resetTimer);
      resetTimer = window.setTimeout(() => {
        button.textContent = "Copiar comandos";
        status.textContent = "";
      }, FEEDBACK_MS);
    });
  });
  container.append(button, status);
}

/** O navegador pode negar a área de transferência. Nesse caso, deixa o texto selecionado. */
async function copyText(element: HTMLElement): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(element.textContent);
    return true;
  } catch {
    window.getSelection()?.selectAllChildren(element);
    return false;
  }
}
