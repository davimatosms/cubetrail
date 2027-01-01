import { expect, it } from "vitest";
import { findSuggestions } from "./suggestions";

it.each([
  ["Personal agent", "Helps with your day: notes, plans and questions", "Plan my day"],
  ["Researcher", "Reads, compares and cites sources", "Summarize an article"],
  ["Marketing", "Plans campaigns and writes posts", "Write a launch post"],
  ["Data analyst", "Explains the numbers in your data", "Explain this file"],
  ["Architect", "Plans the solution and splits the work", "Plan a feature"],
  ["Coder", "Writes and changes the code", "Explain this project"],
  ["Reviewer", "Looks for mistakes before you approve", "Review my changes"],
  ["DevOps", "Runs tests, builds and releases", "Run the tests"],
  ["Nico", "", "What can you do?"],
])("%s recebe pedidos da sua função", (name, role, first) => {
  const suggestions = findSuggestions({ name, role });
  expect(suggestions).toHaveLength(3);
  expect(suggestions[0]?.title).toBe(first);
});
