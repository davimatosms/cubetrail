import { expect, it } from "vitest";
import { findAgentState, type AgentSignals } from "./agentState";

const calm: AgentSignals = { isWaitingForUser: false, isBusy: false, isThinking: false, hasFailed: false, hasJustFinished: false };

it.each([
  ["idle", {}],
  ["done", { hasJustFinished: true }],
  ["thinking", { isBusy: true, isThinking: true }],
  ["working", { isBusy: true }],
  ["error", { hasFailed: true, hasJustFinished: true }],
  ["working", { isBusy: true, hasFailed: true }],
  ["waiting", { isWaitingForUser: true, isBusy: true, hasFailed: true }],
])("mostra %s com %o", (state, signals) => {
  expect(findAgentState({ ...calm, ...signals })).toBe(state);
});
