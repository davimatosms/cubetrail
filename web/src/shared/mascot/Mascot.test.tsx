import { render } from "@testing-library/react";
import { expect, test } from "vitest";
import { AGENT_ACCESSORIES, AGENT_COLORS } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Mascot } from "./Mascot";

const STATES: AgentState[] = ["waiting", "error", "working", "thinking", "done", "idle"];
const coder = { color: "blue", accessory: "headphones" } as const;

function draw(state?: AgentState): Element {
  const { container } = render(<Mascot agent={coder} size={76} state={state} />);
  const mascot = container.querySelector("svg");
  if (!mascot) throw new Error("o pinguim não foi desenhado");
  return mascot;
}

test("sem estado, o pinguim é um retrato sem poses nem animações", () => {
  const mascot = draw();
  expect(mascot).not.toHaveAttribute("data-state");
  expect(mascot.querySelector(".mascot-wing, .mascot-thought, .mascot-sparkle")).toBeNull();
});

test("cada estado tem um desenho próprio e continua decorativo", () => {
  const drawings = STATES.map((state) => {
    const mascot = draw(state);
    expect(mascot).toHaveAttribute("aria-hidden", "true");
    return mascot.outerHTML.replace(/id="[^"]*"|url\([^)]*\)/g, "");
  });
  expect(new Set(drawings).size).toBe(STATES.length);
});

test("só acena quem espera pela pessoa", () => {
  expect(STATES.filter((state) => draw(state).querySelector(".mascot-wing"))).toEqual(["waiting"]);
});

test("todas as cores e acessórios funcionam em todos os estados", () => {
  for (const color of AGENT_COLORS)
    for (const accessory of AGENT_ACCESSORIES)
      for (const state of STATES) {
        const { container, unmount } = render(<Mascot agent={{ color, accessory }} size={38} state={state} />);
        expect(container.querySelector(".mascot-pose")).not.toBeNull();
        unmount();
      }
});
