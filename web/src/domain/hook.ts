export type HookMoment = "before" | "after";

/** Um programa que roda antes ou depois das ações dos agentes. */
export interface Hook {
  id: string;
  moment: HookMoment;
  /** Nome da ferramenta. `*` vale por qualquer texto. */
  tool: string;
  command: string;
}

export interface ProjectHooks {
  file: string;
  status: "none" | "untrusted" | "trusted" | "changed";
  /** Identifica o conteúdo que a pessoa viu. Vazio quando o arquivo não pode ser usado. */
  digest: string;
  error: string;
  hooks: Hook[];
}

export function describeHook({ moment, tool }: Pick<Hook, "moment" | "tool">): string {
  return `${moment === "before" ? "Before" : "After"} ${tool === "*" ? "every action" : tool}`;
}

export const PROJECT_HOOKS_STATUS: Record<ProjectHooks["status"], string> = {
  none: "",
  untrusted: "This project has hooks. They do not run until you trust them.",
  trusted: "You trust these hooks. They run confined to the project folder.",
  changed: "The hooks changed after you trusted them. No action runs until you review them.",
};
