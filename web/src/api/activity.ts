import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import type { Activity } from "../domain/activity";
import { startOfPeriod, type UsagePeriod, type UsageReport } from "../domain/usage";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

interface ActivityPage {
  activity: Activity[];
  next_cursor: string;
}

export function useActivity(agentId: string) {
  return useInfiniteQuery({
    queryKey: [...queryKeys.activity, "list", agentId],
    queryFn: ({ pageParam }) => request<ActivityPage>("GET", `/activity?${new URLSearchParams({ agent_id: agentId, cursor: pageParam }).toString()}`),
    initialPageParam: "",
    getNextPageParam: ({ next_cursor }) => next_cursor || undefined,
    staleTime: 0,
  });
}

export function useUsage(period: UsagePeriod) {
  return useQuery({
    queryKey: [...queryKeys.activity, "usage", period],
    queryFn: () => request<UsageReport>("GET", `/usage?${new URLSearchParams({ since: startOfPeriod(period, new Date()).toISOString() }).toString()}`),
    staleTime: 0,
  });
}
