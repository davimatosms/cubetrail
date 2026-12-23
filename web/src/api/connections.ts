import { useQuery } from "@tanstack/react-query";
import type { Connection } from "../domain/connection";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export function useConnections() {
  return useQuery({
    queryKey: queryKeys.connections,
    queryFn: async () => (await request<{ connections: Connection[] }>("GET", "/connections")).connections,
  });
}
