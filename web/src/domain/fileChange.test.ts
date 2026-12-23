import { describeFileChange, type FileChange } from "./fileChange";

it("descreve a mudança com singular e plural corretos", () => {
  const change: FileChange = {
    path: "a/b.go",
    lines: [
      { kind: "removed", lineNumber: 1, text: "a" },
      { kind: "added", lineNumber: 1, text: "b" },
      { kind: "added", lineNumber: 2, text: "c" },
      { kind: "unchanged", lineNumber: 3, text: "d" },
    ],
  };
  expect(describeFileChange(change)).toBe("2 linhas novas, 1 removida");
});
