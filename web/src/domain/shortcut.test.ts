import { buildShortcut, describeShortcut } from "./shortcut";

const press = (code: string, ...held: string[]) => buildShortcut({ code, ctrlKey: held.includes("ctrl"), altKey: held.includes("alt"), shiftKey: held.includes("shift"), metaKey: held.includes("meta") });

it("aceita dois modificadores com letra, número ou espaço", () => {
  expect(press("Space", "shift", "alt")).toBe("Alt+Shift+Space");
  expect(press("KeyA", "ctrl", "alt", "shift", "meta")).toBe("Control+Alt+Shift+Meta+KeyA");
  expect(press("KeyC", "meta")).toBeNull();
  expect(press("Enter", "alt", "meta")).toBeNull();
  expect(press("AltLeft", "alt", "shift")).toBeNull();
});

it("mostra as teclas como no Mac", () => {
  expect(describeShortcut("Alt+Meta+Digit1")).toEqual([{ symbol: "⌥", name: "Option" }, { symbol: "⌘", name: "Command" }, { symbol: "1", name: "1" }]);
});
