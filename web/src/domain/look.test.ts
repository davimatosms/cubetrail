import { expect, test } from "vitest";
import { AGENT_ACCESSORIES } from "./agent";
import { buildAppearanceKey, findAccessory, findLook, findTint, LOOK_PARTS, PART_NAMES, pickRandomLook, READY_LOOKS, wearPiece } from "./look";

test("o acessório antigo vira a peça igual, e volta", () => {
  for (const accessory of AGENT_ACCESSORIES) {
    const look = findLook({ color: "blue", accessory });
    for (const part of PART_NAMES) expect(LOOK_PARTS[part].pieces).toHaveProperty(look[part]);
    expect(findAccessory({ color: "blue", accessory: "none", look })).toBe(accessory);
  }
});

test("trocar a peça esquece a cor só daquela parte", () => {
  const look = { ...findLook({ color: "blue", accessory: "none" }), head: "cap", tints: { head: "#e5484d", neck: "#8a5a3c" } };
  const changed = wearPiece(look, "head", "beanie");
  expect(JSON.parse(JSON.stringify(changed))).toMatchObject({ head: "beanie", tints: { neck: "#8a5a3c" } });
  expect(changed.tints?.head).toBeUndefined();
});

test("o cachecol sem cor escolhida segue a cor do corpo", () => {
  const look = findLook({ color: "teal", accessory: "none" });
  expect(findTint({ color: "teal", accessory: "none" }, look, "neck")).not.toBe(findTint({ color: "red", accessory: "none" }, look, "neck"));
});

test("a chave muda quando a aparência muda", () => {
  const look = findLook({ color: "blue", accessory: "none" });
  const keys = [look, wearPiece(look, "head", "cap"), { ...look, tints: { neck: "#e5484d" } }].map((next) => buildAppearanceKey({ color: "blue", accessory: "none", look: next }));
  expect(new Set(keys).size).toBe(3);
});

test("os looks prontos e os sorteados só usam peças que existem", () => {
  const looks = [...READY_LOOKS.map(({ look }) => look), ...Array.from({ length: 200 }, pickRandomLook)];
  for (const look of looks) {
    for (const part of PART_NAMES) {
      expect(Object.keys(LOOK_PARTS[part].pieces)).toContain(look[part]);
      if (look.tints?.[part]) expect(LOOK_PARTS[part].pieces[look[part]]?.tint).toBeDefined();
    }
  }
});
