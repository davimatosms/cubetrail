import { queryOptions, useMutation, useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import type { ModelGroup, ModelOption } from "../domain/models";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export interface ClaudeCodeStatus {
  installed: boolean;
  signed_in: boolean;
  plan?: string;
}

export interface UsageWindow {
  used_percent: number;
  resets_at: string;
}

/** Chega junto com cada resposta do Claude, então falta até a primeira. */
export interface ClaudeCodeUsage {
  five_hours?: UsageWindow;
  week?: UsageWindow;
  updated_at?: string;
}

export interface ChatGPTStatus {
  signed_in: boolean;
  plan_allowed: boolean;
  email?: string;
  signing_in: boolean;
  login_error?: string;
  usage_page: string;
}

export interface OllamaStatus {
  state: "not_installed" | "stopped" | "ready";
  version?: string;
}

export interface OllamaModel extends ModelOption {
  size_bytes: number;
}

export interface OllamaDownload {
  model: string;
  status: "downloading" | "completed" | "cancelled" | "failed";
  completed_bytes: number;
  total_bytes: number;
  error?: string;
}

export interface KeyProvider {
  id: string;
  name: string;
  connected: boolean;
  key_hint?: string;
}

const LOGIN_CHECK_MS = 1500;

/** Instalar e entrar acontecem fora do CubeTrail, então o estado é relido quando a pessoa volta. */
const claudeCodeStatus = queryOptions({ queryKey: queryKeys.claudeCode, queryFn: () => request<ClaudeCodeStatus>("GET", "/claude-code"), staleTime: 0 });
const ollamaStatus = queryOptions({ queryKey: queryKeys.ollama, queryFn: () => request<OllamaStatus>("GET", "/ollama"), staleTime: 0 });
const chatGPTStatus = queryOptions({
  queryKey: queryKeys.chatGPT,
  queryFn: () => request<ChatGPTStatus>("GET", "/chatgpt"),
  staleTime: 0,
  refetchInterval: ({ state }) => (state.data?.signing_in ? LOGIN_CHECK_MS : false),
});
const keyProviders = queryOptions({
  queryKey: queryKeys.keyProviders,
  queryFn: async () => (await request<{ providers: KeyProvider[] }>("GET", "/providers")).providers,
});

export const useClaudeCode = () => useQuery(claudeCodeStatus);
export const useClaudeCodeUsage = () => useQuery({ queryKey: queryKeys.claudeCodeUsage, queryFn: () => request<ClaudeCodeUsage>("GET", "/claude-code/usage"), staleTime: 0 });
export const useChatGPT = () => useQuery(chatGPTStatus);
export const useOllama = () => useQuery(ollamaStatus);
export const useKeyProviders = () => useQuery(keyProviders);

export function useOllamaModels() {
  const { data: status } = useOllama();
  return useQuery({
    queryKey: queryKeys.ollamaModels,
    queryFn: async () => (await request<{ models: OllamaModel[] }>("GET", "/ollama/models")).models,
    enabled: status?.state === "ready",
  });
}

/** A lista vem do servidor e o progresso chega pelos eventos. */
export function useOllamaDownloads() {
  return useQuery({
    queryKey: queryKeys.downloads,
    queryFn: async () => (await request<{ downloads: OllamaDownload[] }>("GET", "/ollama/downloads")).downloads,
  });
}

/** Modelos que podem ser escolhidos agora, por provedor. */
export function useModelGroups(): ModelGroup[] {
  const { data: claudeCode } = useClaudeCode();
  const { data: chatGPT } = useChatGPT();
  const { data: providers = [] } = useKeyProviders();
  const { data: ollamaModels = [] } = useOllamaModels();
  const remote = [
    { provider: "claude-code", label: "Your Claude plan", path: "/claude-code/models", isReady: claudeCode?.signed_in ?? false },
    { provider: "chatgpt", label: "Your ChatGPT plan", path: "/chatgpt/models", isReady: (chatGPT?.signed_in && chatGPT.plan_allowed) ?? false },
    ...providers.map(({ id, name, connected }) => ({ provider: id, label: `${name}, with an API key`, path: `/providers/${id}/models`, isReady: connected })),
  ].filter(({ isReady }) => isReady);
  const results = useQueries({
    queries: remote.map(({ provider, path }) => ({
      queryKey: queryKeys.providerModels(provider),
      // Os provedores com chave de API devolvem só os nomes.
      queryFn: async () => (await request<{ models: (ModelOption | string)[] }>("GET", path)).models.map((model) => (typeof model === "string" ? { name: model } : model)),
    })),
  });

  return [
    ...remote.map(({ provider, label }, index) => ({ provider, label, models: results[index]?.data ?? [] })),
    { provider: "ollama", label: "On your computer, with Ollama", models: ollamaModels },
  ].filter(({ models }) => models.length > 0);
}

/** Ação de um provedor. Depois dela, tudo que depende dos provedores é relido. */
export function useProviderAction<Variables = void>(action: (variables: Variables) => Promise<unknown>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: action,
    onSettled: () => Promise.all(PROVIDER_KEYS.map((queryKey) => client.invalidateQueries({ queryKey }))),
  });
}

const PROVIDER_KEYS = [queryKeys.claudeCode, queryKeys.chatGPT, queryKeys.ollama, queryKeys.keyProviders, queryKeys.allProviderModels, queryKeys.onboarding];
