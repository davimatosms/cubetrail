import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { ReportPage } from "../domain/page";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export function usePages() {
  return useQuery({ queryKey: queryKeys.pages, queryFn: async () => (await request<{ pages: ReportPage[] }>("GET", "/pages")).pages });
}

export function useDeletePage() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => request("DELETE", `/pages/${id}`),
    onSuccess: () => client.invalidateQueries({ queryKey: queryKeys.pages }),
  });
}
