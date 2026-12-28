import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { request } from "./client";

export interface NewerVersion {
  version: string;
  url: string;
  /** Falso quando esta cópia não consegue se trocar, como no Linux ou aberta do instalador. */
  can_install: boolean;
}

export interface UpdateState {
  /** Vazio antes de a pessoa pedir. `waiting` reinicia quando nenhum agente trabalha, e em `restarting` a troca já começou. */
  stage: "" | "downloading" | "ready" | "waiting" | "restarting" | "failed";
  done: number;
  total: number;
}

interface VersionInfo {
  /** Vazio quando o programa foi compilado do código. */
  version: string;
  newer: NewerVersion | null;
  update: UpdateState;
}

const ONE_HOUR = 60 * 60 * 1000;
const WHILE_UPDATING = 500;
const CHANGING_STAGES: UpdateState["stage"][] = ["downloading", "restarting"];

/** O servidor consulta o site no máximo uma vez por dia. */
export function useVersion() {
  return useQuery({
    queryKey: ["version"],
    queryFn: () => request<VersionInfo>("GET", "/version"),
    staleTime: ONE_HOUR,
    refetchInterval: ({ state }) => (state.data && CHANGING_STAGES.includes(state.data.update.stage) ? WHILE_UPDATING : ONE_HOUR),
  });
}

export function useDownloadUpdate() {
  const client = useQueryClient();
  return useMutation({ mutationFn: () => request("POST", "/version/download"), onSettled: () => client.invalidateQueries({ queryKey: ["version"] }) });
}

/** Sem `now`, espera os agentes terminarem. O CubeTrail fecha logo depois. */
export function useInstallUpdate() {
  const client = useQueryClient();
  return useMutation({ mutationFn: (now: boolean) => request("POST", "/version/install", { now }), onSettled: () => client.invalidateQueries({ queryKey: ["version"] }) });
}
