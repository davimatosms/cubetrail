import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import type { Project } from "../domain/project";
import type { Settings } from "../domain/settings";
import { request } from "./client";
import { useChooseFolder } from "./onboarding";
import { queryKeys } from "./queryKeys";

export function useProjects() {
  return useQuery({ queryKey: queryKeys.projects, queryFn: async () => (await request<{ projects: Project[] }>("GET", "/projects")).projects });
}

export function useCurrentProject(): Project | undefined {
  return useProjects().data?.find(({ current }) => current);
}

/** Tudo o que muda quando a pessoa passa a ver outro projeto. */
export function refreshProject(client: QueryClient) {
  return Promise.all([queryKeys.projects, queryKeys.settings, queryKeys.onboarding, queryKeys.threads, queryKeys.schedules, queryKeys.permissionRules, queryKeys.hooks, queryKeys.skills].map((queryKey) => client.invalidateQueries({ queryKey })));
}

export function useSelectProject() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => request("POST", `/projects/${id}/select`),
    onSuccess: (_, id) => {
      client.setQueryData<Project[]>(queryKeys.projects, (projects) => projects?.map((project) => ({ ...project, current: project.id === id })));
      void refreshProject(client);
    },
  });
}

export function useRemoveProject() {
  const client = useQueryClient();
  return useMutation({ mutationFn: (id: string) => request("DELETE", `/projects/${id}`), onSuccess: () => refreshProject(client) });
}

/** Abre o seletor do sistema e devolve falso se a pessoa desistir. */
function usePickFolder(save: (dir: string) => Promise<unknown>) {
  const client = useQueryClient();
  const { mutateAsync: choose } = useChooseFolder();
  return useMutation({
    mutationFn: async () => {
      const { dir, valid, reason } = await choose();
      if (!dir) return false;
      if (!valid) throw new Error(reason ?? "This folder can't be used.");
      await save(dir);
      await refreshProject(client);
      return true;
    },
  });
}

/** Uma pasta nova vira um projeto, e a pessoa passa a vê-lo. */
export function useAddProject() {
  return usePickFolder((dir) => request<Settings>("PATCH", "/settings", { project_dir: dir }));
}

/** Para a pasta que mudou de nome ou de lugar. */
export function useFindProjectFolder(id: string) {
  return usePickFolder((dir) => request("PUT", `/projects/${id}`, { dir }));
}
