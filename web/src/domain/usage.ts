export interface TokenUsage {
  tokens_in: number;
  tokens_out: number;
  /** Parte de tokens_in. */
  cached_tokens: number;
  total: number;
}

export type UsageOrigin = "local" | "plan" | "key";

export interface UsageReport {
  total: TokenUsage;
  agents: (TokenUsage & { agent_id: string })[];
  models: (TokenUsage & { origin: UsageOrigin; provider: string; model: string })[];
  origins: Record<UsageOrigin, TokenUsage>;
}

export type UsagePeriod = 1 | 7 | 30;

/** Começo do primeiro dia do período, no fuso da pessoa. Hoje conta como um dia. */
export function startOfPeriod(days: UsagePeriod, now: Date): Date {
  return new Date(now.getFullYear(), now.getMonth(), now.getDate() - days + 1);
}
