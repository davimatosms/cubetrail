import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { PermissionRule } from "../domain/permissionRule";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export function usePermissionRules() {
  return useQuery({
    queryKey: queryKeys.permissionRules,
    queryFn: async () => (await request<{ rules: PermissionRule[] }>("GET", "/permission-rules")).rules,
  });
}

export function useCreatePermissionRule() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (rule: Pick<PermissionRule, "agent_id" | "kind" | "pattern" | "effect">) => request("POST", "/permission-rules", rule),
    onSuccess: () => client.invalidateQueries({ queryKey: queryKeys.permissionRules }),
  });
}

export function useDeletePermissionRule() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => request("DELETE", `/permission-rules/${id}`),
    onSettled: () => client.invalidateQueries({ queryKey: queryKeys.permissionRules }),
  });
}
