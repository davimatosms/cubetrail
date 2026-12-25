import { useQuery } from "@tanstack/react-query";
import { request } from "./client";

interface VersionInfo {
  /** Vazio quando o programa foi compilado do código. */
  version: string;
  newer: { version: string; url: string } | null;
}

const ONE_HOUR = 60 * 60 * 1000;

/** O servidor consulta o GitHub no máximo uma vez por dia. */
export function useVersion() {
  return useQuery({ queryKey: ["version"], queryFn: () => request<VersionInfo>("GET", "/version"), staleTime: ONE_HOUR, refetchInterval: ONE_HOUR });
}
