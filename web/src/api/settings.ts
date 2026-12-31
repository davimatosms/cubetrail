import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Settings } from "../domain/settings";
import { request } from "./client";
import { refreshProject } from "./projects";
import { queryKeys } from "./queryKeys";

export function useSettings() {
  return useQuery({ queryKey: queryKeys.settings, queryFn: () => request<Settings>("GET", "/settings") });
}

export function useUpdateSettings() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (changes: Partial<Settings>) => request<Settings>("PATCH", "/settings", changes),
    onSuccess: (settings) => {
      client.setQueryData(queryKeys.settings, settings);
      void refreshProject(client);
    },
  });
}
