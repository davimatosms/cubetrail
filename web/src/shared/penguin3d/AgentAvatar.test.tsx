import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, waitFor } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { AgentAvatar } from "./AgentAvatar";
import * as avatar from "./avatar";

const coder = { color: "blue", accessory: "headphones" } as const;

function draw(element: React.ReactElement) {
  return render(<QueryClientProvider client={new QueryClient()}>{element}</QueryClientProvider>).container;
}

function createScene() {
  return { canvas: document.createElement("canvas"), draw: vi.fn(), setState: vi.fn(), setAgent: vi.fn(), lookAt: vi.fn(), dispose: vi.fn() };
}

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

test("sem 3D, o pinguim plano entra no lugar, com o mesmo estado", async () => {
  vi.spyOn(console, "warn").mockImplementation(() => {});
  vi.spyOn(avatar, "createAvatar").mockImplementation(() => {
    throw new Error("sem WebGL");
  });
  const container = draw(<AgentAvatar agent={coder} size={38} state="waiting" isCalm />);
  await waitFor(() => expect(container.querySelector("svg.mascot")).toHaveAttribute("data-state", "waiting"));
});

test("sem estado, usa a imagem parada", async () => {
  const still = vi.spyOn(avatar, "createStillAvatar").mockReturnValue(createScene());
  const moving = vi.spyOn(avatar, "createAvatar");
  const container = draw(<AgentAvatar agent={coder} size={38} />);
  await waitFor(() => expect(container.querySelector("canvas")).not.toBeNull());
  expect(still).toHaveBeenCalledOnce();
  expect(moving).not.toHaveBeenCalled();
});

test("com o movimento reduzido, fica parado mas mostra o estado", async () => {
  vi.stubGlobal("matchMedia", () => ({ matches: true, addEventListener: () => {}, removeEventListener: () => {} }));
  const still = vi.spyOn(avatar, "createStillAvatar").mockReturnValue(createScene());
  const moving = vi.spyOn(avatar, "createAvatar");
  draw(<AgentAvatar agent={coder} size={38} state="error" />);
  await waitFor(() => expect(still).toHaveBeenCalledWith(coder, "error", 38));
  expect(moving).not.toHaveBeenCalled();
});
