import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Schedule, ScheduleFields } from "../domain/schedule";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export function useSchedules() {
  return useQuery({
    queryKey: queryKeys.schedules,
    queryFn: async () => (await request<{ schedules: Schedule[] }>("GET", "/schedules")).schedules,
  });
}

export function useCreateSchedule() {
  return useScheduleAction((schedule: ScheduleFields & { agent_id: string }) => request("POST", "/schedules", schedule));
}

/** O servidor substitui todos os campos, então sempre vão todos. */
export function useUpdateSchedule(id: string) {
  return useScheduleAction(({ title, prompt, cron, timezone, enabled, trigger, suggest_tokens }: ScheduleFields) => request("PUT", `/schedules/${id}`, { title, prompt, cron, timezone, enabled, trigger, suggest_tokens }));
}

export function useDeleteSchedule(id: string) {
  return useScheduleAction(() => request("DELETE", `/schedules/${id}`));
}

/** Roda uma vez agora, sem mudar o próximo horário. */
export function useTestSchedule(id: string) {
  return useScheduleAction(() => request("POST", `/schedules/${id}/run`));
}

function useScheduleAction<Variables>(action: (variables: Variables) => Promise<unknown>) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: action,
    onSettled: () => Promise.all([queryKeys.schedules, queryKeys.threads].map((queryKey) => client.invalidateQueries({ queryKey }))),
  });
}
