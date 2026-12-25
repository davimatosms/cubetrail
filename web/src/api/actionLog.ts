import { keepPreviousData, useInfiniteQuery } from "@tanstack/react-query";
import type { ActionRecord } from "../domain/actionLog";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export interface ActionSearch {
  agentId: string;
  text: string;
}

interface ActionsPage {
  actions: ActionRecord[];
  next_before: number;
}

const toParams = ({ agentId, text }: ActionSearch) => new URLSearchParams({ agent_id: agentId, q: text });

export function useActions(search: ActionSearch) {
  return useInfiniteQuery({
    queryKey: [...queryKeys.activity, "actions", search],
    queryFn: ({ pageParam }) => request<ActionsPage>("GET", `/actions?${toParams(search).toString()}&before=${pageParam}`),
    initialPageParam: 0,
    getNextPageParam: ({ next_before }) => next_before || undefined,
    placeholderData: keepPreviousData,
    staleTime: 0,
  });
}

export function buildExportUrl(search: ActionSearch): string {
  return `/api/actions/export?${toParams(search).toString()}`;
}
