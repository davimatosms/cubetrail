import { playScene } from "./playScene";

it("desenha na metade das vezes enquanto todos descansam", () => {
  let next: FrameRequestCallback = () => {};
  vi.stubGlobal("requestAnimationFrame", (callback: FrameRequestCallback) => ((next = callback), 1));
  vi.stubGlobal("cancelAnimationFrame", () => {});
  vi.stubGlobal("IntersectionObserver", class {
    constructor(private readonly report: (entries: { isIntersecting: boolean }[]) => void) {}
    observe() { this.report([{ isIntersecting: true }]); }
    disconnect() {}
  });
  let isResting = true;
  const draw = vi.fn();
  const stop = playScene({ canvas: document.createElement("canvas"), draw, dispose: () => {}, isResting: () => isResting });
  let now = performance.now();
  const playSecond = () => {
    draw.mockClear();
    for (let i = 0; i < 60; i++) next((now += 1000 / 60));
    return draw.mock.calls.length;
  };

  expect(playSecond()).toBe(15);
  isResting = false;
  expect(playSecond()).toBe(30);
  stop();
  vi.unstubAllGlobals();
});
