import { keepPreviousData, useQuery } from "@tanstack/react-query";
import type { FoundMessage } from "../domain/search";
import { request } from "./client";

/** Mantém os resultados anteriores enquanto a próxima letra é buscada, para a lista não piscar. */
export function useFoundMessages(text: string) {
  return useQuery({
    queryKey: ["search", text],
    queryFn: async () => (await request<{ messages: FoundMessage[] }>("GET", `/search?q=${encodeURIComponent(text)}`)).messages,
    enabled: text !== "",
    placeholderData: keepPreviousData,
    staleTime: 0,
    gcTime: 0,
  });
}
