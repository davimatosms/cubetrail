import { formatActivityTime } from "./formatActivityTime";

const now = new Date(2026, 0, 1, 0, 30);

it.each([
  ["today", new Date(2026, 0, 1, 0, 5), "00:05"],
  ["ontem, mesmo com poucos minutos de diferença", new Date(2025, 11, 31, 23, 59), "Yesterday"],
  ["antes de ontem", new Date(2025, 11, 30, 12, 0), "12/30"],
])("formata %s", (_case, date, expected) => {
  expect(formatActivityTime(date, now)).toBe(expected);
});
