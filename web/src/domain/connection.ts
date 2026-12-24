export interface AppTool {
  name: string;
  description: string;
  read_only: boolean;
}

/** App conectado por MCP. */
export interface Connection {
  id: string;
  name: string;
  /** Vazio quando o app roda neste computador. */
  url: string;
  /** O comando que inicia um app deste computador. */
  command?: string;
  trusts_read_only: boolean;
  tools: AppTool[];
  agent_ids: string[];
}

/** Como o app aceita ser conectado. */
export type AppAccess = "login" | "own_client" | "token" | "none";

/** App conhecido, cujo servidor MCP é mantido por quem faz o app. */
export interface CatalogApp {
  name: string;
  url: string;
  access: AppAccess[];
  note?: string;
  docs: string;
}
