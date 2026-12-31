import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Settings } from "../domain/settings";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export interface Project {
  dir: string;
  valid: boolean;
  reason?: string;
  git: boolean;
  branch?: string;
  /** Arquivos como AGENTS.md, que os agentes seguem. */
  rules_files?: string[];
}

export interface Onboarding {
  done: boolean;
  project: Project;
  ready_providers: string[];
  missing: ("project" | "ai" | "model")[];
}

export function useOnboarding() {
  return useQuery({ queryKey: queryKeys.onboarding, queryFn: () => request<Onboarding>("GET", "/onboarding"), staleTime: 0 });
}

const AI_CHECK_MS = 3000;

/** Como useOnboarding, mas percebe sozinho quando a pessoa termina de entrar ou instalar fora daqui. */
export function useWatchOnboarding() {
  return useQuery({
    queryKey: queryKeys.onboarding,
    queryFn: () => request<Onboarding>("GET", "/onboarding"),
    staleTime: 0,
    refetchInterval: ({ state }) => (state.data?.missing.includes("ai") ? AI_CHECK_MS : false),
  });
}

export function useCompleteOnboarding() {
  const client = useQueryClient();
  return useMutation({
    // Uma leitura começada antes voltaria dizendo que o primeiro uso não acabou.
    onMutate: () => client.cancelQueries({ queryKey: queryKeys.onboarding }),
    /** `templates` são os modelos escolhidos. O servidor cria só os que ainda não existem. */
    mutationFn: (templates: string[]) => request<Settings & { agent_ids: string[] }>("POST", "/onboarding/complete", { templates }),
    onSuccess: async () => {
      void client.invalidateQueries({ queryKey: queryKeys.settings });
      await client.invalidateQueries({ queryKey: queryKeys.agents, refetchType: "all" });
      client.setQueryData<Onboarding>(queryKeys.onboarding, (onboarding) => onboarding && { ...onboarding, done: true });
    },
    // Se ainda falta algo, a tela precisa saber o quê.
    onError: () => client.invalidateQueries({ queryKey: queryKeys.onboarding }),
  });
}

export function useInspectProject() {
  return useMutation({ mutationFn: (dir: string) => request<Project>("POST", "/onboarding/project", { dir }) });
}

/** Abre o seletor do sistema. Devolve dir vazio se a pessoa desistir. */
export function useChooseFolder() {
  return useMutation({ mutationFn: () => request<Project>("POST", "/onboarding/choose-folder") });
}
