import { useMutation, useQuery } from "@tanstack/react-query";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export interface Project {
  dir: string;
  valid: boolean;
  reason?: string;
  git: boolean;
  branch?: string;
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

export function useInspectProject() {
  return useMutation({ mutationFn: (dir: string) => request<Project>("POST", "/onboarding/project", { dir }) });
}

/** Abre o seletor do sistema. Devolve dir vazio se a pessoa desistir. */
export function useChooseFolder() {
  return useMutation({ mutationFn: () => request<Project>("POST", "/onboarding/choose-folder") });
}
