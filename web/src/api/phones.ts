import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { PairingCode, PhoneAccess } from "../domain/phone";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

/** Com um código na tela, confere a cada poucos segundos se o celular já entrou. */
export function usePhoneAccess(isPairing: boolean) {
  return useQuery({ queryKey: queryKeys.phones, queryFn: () => request<PhoneAccess>("GET", "/phone"), refetchInterval: isPairing ? 3000 : false });
}

export function useSetPhoneAccess() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (enabled: boolean) => request<PhoneAccess>("PUT", "/phone", { enabled }),
    onSuccess: (access) => client.setQueryData(queryKeys.phones, access),
  });
}

export function useCreatePairingCode() {
  return useMutation({ mutationFn: () => request<PairingCode>("POST", "/phone/code") });
}

export function useRemovePhone() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => request("DELETE", `/phones/${encodeURIComponent(id)}`),
    onSettled: () => client.invalidateQueries({ queryKey: queryKeys.phones }),
  });
}

export function usePairPhone() {
  return useMutation({ mutationFn: (pairing: { code: string; name: string }) => request("POST", "/pair", pairing) });
}
