import { useMutation } from "@tanstack/react-query";
import { request } from "./client";

/** A mudança chega à tela pelo evento plan_mode.changed. */
export function usePlanMode(threadId: string | undefined) {
  return useMutation({ mutationFn: (isOn: boolean) => request("PATCH", `/threads/${threadId}`, { plan_mode: isOn }) });
}
