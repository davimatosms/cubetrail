export interface AppTool {
  name: string;
  description: string;
  read_only: boolean;
}

/** App conectado por MCP. */
export interface Connection {
  id: string;
  name: string;
  url: string;
  trusts_read_only: boolean;
  tools: AppTool[];
  agent_ids: string[];
}
