import { expect, it } from "vitest";
import { findWorkKind } from "./toolActivity";

it.each([
  ["fs_search", "read"],
  ["fs_edit", "write"],
  ["shell_exec", "run"],
  ["web_search", "web"],
  ["browser_click", "web"],
  ["agent_ask", undefined],
  ["github__create_issue", undefined],
])("%s é um trabalho do tipo %s", (tool, kind) => {
  expect(findWorkKind(tool)).toBe(kind);
});
