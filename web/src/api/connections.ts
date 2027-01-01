import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { CatalogApp, Connection } from "../domain/connection";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export interface AppLoginStatus {
  in_progress: boolean;
  error?: string;
  /** App que está sendo conectado. */
  name?: string;
  /** O código que a pessoa cola no site do app. */
  code?: { text: string; url: string };
  /** App conectado pelo último login que deu certo. */
  connection_id?: string;
}

export interface NewConnection {
  name: string;
  url: string;
  trusts_read_only: boolean;
}

export interface OAuthClient {
  client_id: string;
  client_secret: string;
}

const LOGIN_CHECK_MS = 1500;

export function useConnections() {
  return useQuery({
    queryKey: queryKeys.connections,
    queryFn: async () => (await request<{ connections: Connection[] }>("GET", "/connections")).connections,
  });
}

export function useAppCatalog() {
  return useQuery({
    queryKey: queryKeys.appCatalog,
    queryFn: async () => (await request<{ apps: CatalogApp[] }>("GET", "/connections/catalog")).apps,
    staleTime: Infinity,
  });
}

/** O login acontece no navegador, então o resultado é consultado até ele terminar. */
export function useAppLogin() {
  const client = useQueryClient();
  return useQuery({
    queryKey: queryKeys.appLogin,
    queryFn: async () => {
      const status = await request<AppLoginStatus>("GET", "/connections/login");
      if (status.connection_id) await client.invalidateQueries({ queryKey: queryKeys.connections });
      return status;
    },
    staleTime: 0,
    refetchInterval: ({ state }) => (state.data?.in_progress ? LOGIN_CHECK_MS : false),
  });
}

/** Conecta com token, ou sem nada quando o app não pede acesso. */
export function useConnectApp() {
  return useConnectionAction((app: NewConnection & { token: string }) => request<Connection>("POST", "/connections", app));
}

export interface NewLocalApp {
  name: string;
  command: string;
  /** Uma por linha, no formato NOME=valor. */
  variables: string;
  trusts_read_only: boolean;
  confirmed: true;
}

export function useConnectLocalApp() {
  return useConnectionAction((app: NewLocalApp) => request<Connection>("POST", "/connections/local", app));
}

export function useStartAppLogin() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ connectionId, ...body }: Partial<NewConnection> & OAuthClient & { connectionId?: string }) =>
      request("POST", connectionId ? `/connections/${connectionId}/login` : "/connections/login", body),
    onSuccess: () => client.setQueryData<AppLoginStatus>(queryKeys.appLogin, { in_progress: true }),
  });
}

export function useCancelAppLogin() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => request("POST", "/connections/login/cancel"),
    onSettled: () => client.invalidateQueries({ queryKey: queryKeys.appLogin }),
  });
}

export function useSetConnectionAgents(id: string) {
  return useConnectionAction((agentIds: string[]) => request<Connection>("PUT", `/connections/${id}/agents`, { agent_ids: agentIds }));
}

export function useSetConnectionTrust(id: string) {
  return useConnectionAction((trustsReadOnly: boolean) =>
    request<Connection>("PUT", `/connections/${id}/trust`, {
      trusts_read_only: trustsReadOnly,
    }),
  );
}

export function useRefreshConnection(id: string) {
  return useConnectionAction(() => request<Connection>("POST", `/connections/${id}/refresh`));
}

export function useDisconnectApp(id: string) {
  return useConnectionAction(() => request<{ revoked: boolean }>("DELETE", `/connections/${id}`));
}

function useConnectionAction<Variables, Result>(action: (variables: Variables) => Promise<Result>) {
  const client = useQueryClient();
  return useMutation({ mutationFn: action, onSettled: () => client.invalidateQueries({ queryKey: queryKeys.connections }) });
}
