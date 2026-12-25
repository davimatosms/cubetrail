import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Hook, ProjectHooks } from "../domain/hook";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export function useHooks() {
  return useQuery({ queryKey: queryKeys.hooks, queryFn: () => request<{ hooks: Hook[]; project: ProjectHooks }>("GET", "/hooks"), staleTime: 0 });
}

function useHookMutation<T>(mutationFn: (value: T) => Promise<unknown>) {
  const client = useQueryClient();
  return useMutation({ mutationFn, onSettled: () => client.invalidateQueries({ queryKey: queryKeys.hooks }) });
}

export const useCreateHook = () => useHookMutation((hook: Omit<Hook, "id">) => request("POST", "/hooks", hook));
export const useDeleteHook = () => useHookMutation((id: string) => request("DELETE", `/hooks/${id}`));

/** Um digest vazio deixa de confiar. */
export const useTrustProjectHooks = () =>
  useHookMutation((digest: string) => (digest ? request("PUT", "/project-hooks/trust", { digest }) : request("DELETE", "/project-hooks/trust")));
