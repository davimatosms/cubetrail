type Choice = "approve" | "reject";
type Line = { agent: "coder" | "reviewer" | "devops"; name: string; text: string };

const ANSWERS: Record<Choice, Line[]> = {
  approve: [
    { agent: "reviewer", name: "Reviewer", text: "Read it twice. Nothing to fix." },
    { agent: "devops", name: "DevOps", text: "All tests pass. The commit is ready." },
  ],
  reject: [{ agent: "coder", name: "Coder", text: "Got it. Nothing was changed. I'll look for another way." }],
};
const DECIDED: Record<Choice, string> = { approve: "You approved this change", reject: "You rejected this change" };

/** O exemplo responde de verdade à escolha. Nada é enviado. */
export function startApprovalDemo(demo: HTMLElement): void {
  const choices = demo.querySelector<HTMLElement>(".choices");
  const outcome = demo.querySelector<HTMLElement>(".outcome");
  if (!choices || !outcome) return;

  const decide = (choice: Choice) => {
    const decided = document.createElement("p");
    decided.className = "decided";
    decided.textContent = DECIDED[choice];
    const again = document.createElement("button");
    again.type = "button";
    again.className = "button quiet";
    again.textContent = "Try again";
    again.addEventListener("click", () => {
      outcome.replaceChildren();
      decided.replaceWith(choices);
      choices.querySelector("button")?.focus();
    });
    choices.replaceWith(decided);
    outcome.replaceChildren(...ANSWERS[choice].map(createTurn), again);
    again.focus({ preventScroll: true });
  };
  choices.querySelectorAll<HTMLButtonElement>("[data-choice]").forEach((button) => {
    button.addEventListener("click", () => decide(button.dataset.choice as Choice));
  });
}

function createTurn({ agent, name, text }: Line): HTMLElement {
  const turn = document.createElement("div");
  turn.className = "turn";
  const face = new Image(96, 96);
  face.src = `./images/face-${agent}.webp`;
  face.alt = name;
  const bubble = document.createElement("p");
  bubble.className = "bubble";
  bubble.textContent = text;
  turn.append(face, bubble);
  return turn;
}
