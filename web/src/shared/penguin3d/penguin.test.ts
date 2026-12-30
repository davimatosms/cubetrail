import { beforeEach, expect, test, vi } from "vitest";
import { createPenguin } from "./penguin";

const coder = { color: "blue", accessory: "headphones" } as const;
const FRAME = 1 / 15;

beforeEach(() => {
  // O ambiente de teste não tem canvas. A pintura não importa aqui, só o movimento.
  const context = { createImageData: (width: number, height: number) => ({ data: new Uint8ClampedArray(width * height * 4) }), putImageData: () => {} };
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue(context as unknown as null);
  vi.spyOn(Math, "random").mockReturnValue(0.1);
});

function countChanges(isCalm: boolean): number {
  const penguin = createPenguin(coder, "idle", isCalm);
  penguin.animate(0, Infinity);
  return Array.from({ length: 150 }, (_, i) => penguin.animate((i + 1) * FRAME, FRAME)).filter(Boolean).length;
}

test("calmo, só pede um novo desenho quando os olhos se mexem", () => {
  const changes = countChanges(true);
  expect(changes).toBeGreaterThan(0);
  expect(changes).toBeLessThan(75);
  expect(countChanges(false)).toBe(150);
});

test("calmo, a troca de estado aparece até a pose terminar", () => {
  const penguin = createPenguin(coder, "idle", true);
  penguin.animate(0, Infinity);
  penguin.setState("waiting");
  expect(penguin.animate(FRAME, FRAME)).toBe(true);
});
