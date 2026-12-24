import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Skill, SkillText } from "../domain/skill";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export function buildSkillPath(name: string): string {
  return `/skills/${encodeURIComponent(name)}`;
}

export function useSkills() {
  return useQuery({
    queryKey: queryKeys.skills,
    queryFn: async () => (await request<{ skills: Skill[] }>("GET", "/skills")).skills,
    // Os arquivos também mudam fora do programa.
    staleTime: 0,
  });
}

export function useSaveSkill(isNew: boolean) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ name, description, steps }: SkillText) =>
      isNew ? request("POST", "/skills", { name, description, steps }) : request("PUT", buildSkillPath(name), { description, steps }),
    onSuccess: () => client.invalidateQueries({ queryKey: queryKeys.skills }),
  });
}

export function useDeleteSkill() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (name: string) => request("DELETE", buildSkillPath(name)),
    onSuccess: () => client.invalidateQueries({ queryKey: queryKeys.skills }),
  });
}
