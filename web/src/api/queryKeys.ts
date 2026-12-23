export const queryKeys = {
  agents: ["agents"],
  threads: ["threads"],
  messages: (threadId: string) => ["messages", threadId],
  draft: (threadId: string) => ["draft", threadId],
  pendingApprovals: ["approvals", "pending"],
  threadApprovals: (threadId: string) => ["approvals", threadId],
  schedules: ["schedules"],
  downloads: ["ollama", "downloads"],
  ollamaModels: ["ollama", "models"],
  activity: ["activity"],
} as const;
