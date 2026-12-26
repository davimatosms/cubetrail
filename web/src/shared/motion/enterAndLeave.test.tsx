import { render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { Timeline } from "../../features/conversation/Timeline";
import type { TimelineItem } from "../../domain/timeline";
import { animatePanel } from "./enterAndLeave";

const animate = vi.fn(() => ({ finished: Promise.resolve() }));

beforeEach(() => {
  Object.assign(HTMLElement.prototype, { animate });
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue(new DOMRect(0, 0, 300, 200));
});

afterEach(() => {
  Reflect.deleteProperty(HTMLElement.prototype, "animate");
  vi.restoreAllMocks();
  animate.mockClear();
  delete document.documentElement.dataset.animations;
});

function Panel() {
  return <aside ref={animatePanel}>Mudança</aside>;
}

it("a saída usa uma cópia que ninguém alcança e que some no fim", async () => {
  const { rerender } = render(<Panel />);
  expect(animate).toHaveBeenCalledTimes(1);
  rerender(<p>Fechado</p>);
  const ghost = screen.getByText("Mudança");
  expect(ghost).toHaveAttribute("aria-hidden", "true");
  expect(ghost).toHaveProperty("inert", true);
  await vi.waitFor(() => expect(screen.queryByText("Mudança")).toBeNull());
});

it("com as animações desligadas, nada se move e nada sobra", () => {
  document.documentElement.dataset.animations = "off";
  const { rerender } = render(<Panel />);
  rerender(<p>Fechado</p>);
  expect(animate).not.toHaveBeenCalled();
  expect(screen.queryByText("Mudança")).toBeNull();
});

it("só a mensagem que acabou de chegar entra com movimento", () => {
  const say = (id: string): TimelineItem => ({ type: "message", id, author: "user", text: id, isWriting: false }) as TimelineItem;
  const show = (items: TimelineItem[], isHistoryLoaded = true) => (
    <Timeline label="Conversa" items={items} isHistoryLoaded={isHistoryLoaded} requestedId={undefined} requestKey="" renderItem={({ id }) => id} hasOlder={false} isLoadingOlder={false} onLoadOlder={() => {}} />
  );
  const { rerender } = render(show([], false));
  rerender(show([say("b"), say("c")]));
  expect(animate).not.toHaveBeenCalled();
  rerender(show([say("a"), say("b"), say("c")]));
  expect(animate).not.toHaveBeenCalled();
  rerender(show([say("a"), say("b"), say("c"), say("d")]));
  expect(animate.mock.contexts).toEqual([screen.getByText("d")]);
  const dots: TimelineItem = { type: "thinking", id: "thinking" };
  rerender(show([say("d"), dots]));
  rerender(show([say("d"), say("e"), dots]));
  expect(animate.mock.contexts).toEqual([screen.getByText("d"), screen.getByText("e")]);
});
