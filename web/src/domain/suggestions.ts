import type { Agent } from "./agent";

export interface Suggestion {
  title: string;
  hint: string;
  /** Vai para o campo de mensagem, e a pessoa completa ou envia. */
  prompt: string;
}

const EXPLAIN_PROJECT: Suggestion = {
  title: "Explain this project",
  hint: "How it is organized and where to start",
  prompt: "Explain how this project is organized and where I should start reading.",
};

/** Os pedidos do primeiro uso, para qualquer agente. Todos só leem o projeto. */
export const FIRST_SUGGESTIONS: Suggestion[] = [
  { title: "Explain this project", hint: "What it does and how it is organized", prompt: "Explain what this project does and how it is organized. Only read the files, do not change anything." },
  { title: "Find three improvements", hint: "Small ones, with the reason for each", prompt: "Find three small improvements for this project and give me the reason for each one. Only read the files, do not change anything." },
  { title: "Show me where to start", hint: "The files that matter most", prompt: "Which files matter most in this project, and in what order should I read them? Only read the files, do not change anything." },
];

/** A primeira linha que combina com o nome ou a função vence, então a ordem importa. */
const SUGGESTIONS: [RegExp, Suggestion[]][] = [
  [
    /\b(personal|your day|notes?|assistant)\b/i,
    [
      { title: "Plan my day", hint: "Turn a list of tasks into an order", prompt: "Help me plan my day. What I need to do: " },
      { title: "Organize my notes", hint: "Find the decisions and what is missing", prompt: "Organize these notes and list the decisions and open questions: " },
      { title: "Explain something", hint: "In simple words, with an example", prompt: "Explain in simple words, with an example: " },
    ],
  ],
  [
    /\b(review\w*|mistakes?|quality)\b/i,
    [
      { title: "Review my changes", hint: "What I changed and did not commit yet", prompt: "Review the changes I have not committed yet. Start with the most serious problems." },
      { title: "Look for risky code", hint: "What can break or leak data", prompt: "Look for the riskiest code in this project: what can break, lose data or expose it?" },
      { title: "Find missing tests", hint: "Important code that nothing checks", prompt: "Find important code in this project that has no tests, and say what each test should check." },
    ],
  ],
  [
    /\b(devops|tests?|builds?|releases?|deploy\w*|infra\w*)\b/i,
    [
      { title: "Run the tests", hint: "And explain what fails", prompt: "Run the tests of this project and explain what fails." },
      { title: "Check the build", hint: "From a clean start to the end", prompt: "Build this project and tell me about any error or warning." },
      { title: "Prepare a release", hint: "List what changed and what is missing", prompt: "List what changed since the last release and what is missing before a new one. Do not publish anything." },
    ],
  ],
  [
    /\b(architect\w*|plans?|designs?|solutions?)\b/i,
    [
      { title: "Plan a feature", hint: "Split it into small steps", prompt: "Plan this feature and split it into small steps: " },
      EXPLAIN_PROJECT,
      { title: "Compare two ways", hint: "What each one costs and gives", prompt: "Compare these two ways of solving the problem, and recommend one: " },
    ],
  ],
  [
    /\b(cod(e|er|es|ing)|develop\w*|program\w*|engineer\w*|frontend|backend)\b/i,
    [
      EXPLAIN_PROJECT,
      { title: "Find and fix a bug", hint: "Describe what goes wrong", prompt: "Find and fix this bug. What goes wrong: " },
      { title: "Write tests", hint: "For a file or a function you choose", prompt: "Write tests for " },
    ],
  ],
];

const GENERAL: Suggestion[] = [
  { title: "What can you do?", hint: "How this agent can help here", prompt: "What can you help me with in this project? Give me three examples." },
  EXPLAIN_PROJECT,
  { title: "Start a task", hint: "Describe the result you want", prompt: "I want this result: " },
];

export function findSuggestions({ name, role }: Pick<Agent, "name" | "role">): Suggestion[] {
  return SUGGESTIONS.find(([pattern]) => pattern.test(`${name} ${role}`))?.[1] ?? GENERAL;
}
