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

/** Como o app aceita ser conectado. Em "code", a pessoa cola no site do app um código mostrado aqui. */
export type AppAccess = "login" | "code" | "own_client" | "token" | "none";

/** App conhecido, cujo servidor MCP é mantido por quem faz o app. */
export interface CatalogApp {
  name: string;
  url: string;
  access: AppAccess[];
  note?: string;
  /** O preparo que a pessoa faz no app antes de conectar. */
  steps?: { text: string; url?: string }[];
  /** Onde a pessoa escolhe, depois de conectar, o que o CubeTrail pode abrir. */
  content_url?: string;
  docs: string;
}
