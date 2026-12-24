import { useMutation, useQuery } from "@tanstack/react-query";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

/** O endereço aberto no navegador dos agentes, ou vazio. A mudança chega pelo evento browser.updated. */
export function useBrowserAddress(threadId: string) {
  return useQuery({
    queryKey: queryKeys.browser(threadId),
    queryFn: async () => (await request<{ url: string }>("GET", `/threads/${threadId}/browser`)).url,
  });
}

export function useShowBrowser(threadId: string) {
  return useMutation({ mutationFn: () => request<unknown>("POST", `/threads/${threadId}/browser/show`) });
}

export function useCloseBrowser(threadId: string) {
  return useMutation({ mutationFn: () => request<unknown>("DELETE", `/threads/${threadId}/browser`) });
}
