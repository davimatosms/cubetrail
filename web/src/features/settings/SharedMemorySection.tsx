import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { request } from "../../api/client";
import { useCurrentProject } from "../../api/projects";
import { queryKeys } from "../../api/queryKeys";
import { findProjectName } from "../../domain/project";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { TextArea } from "../../shared/ui/TextArea";

export function SharedMemorySection() {
  const project = useCurrentProject();
  const projectId = project?.id ?? "";
  const title = project ? `Shared memory of ${findProjectName(project)}` : "Shared memory";
  // Relida a cada abertura, porque os agentes também a mudam.
  const { data, error } = useQuery({
    queryKey: queryKeys.sharedMemory(projectId),
    queryFn: async () => (await request<{ content: string }>("GET", "/memory")).content,
    staleTime: Infinity,
    gcTime: 0,
  });
  return (
    <section aria-label={title}>
      <h2 className="mb-3 text-title font-semibold">{title}</h2>
      {error && <ErrorNotice error={error} />}
      {data !== undefined && <SharedMemoryForm key={projectId} projectId={projectId} saved={data} />}
    </section>
  );
}

function SharedMemoryForm({ projectId, saved }: { projectId: string; saved: string }) {
  const client = useQueryClient();
  const [text, setText] = useState(saved);
  const save = useMutation({
    mutationFn: () => request<{ content: string }>("PUT", "/memory", { content: text }),
    onSuccess: ({ content }) => client.setQueryData(queryKeys.sharedMemory(projectId), content),
  });
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <TextArea label="What every agent knows" placeholder={"## Project\n\n- The site is in the web folder"} value={text} onChange={(event) => setText(event.target.value)} />
      <div className="mt-3 flex items-center justify-between gap-4">
        <p className="text-detail text-ink-muted">Agents ask before they change it. Each one also has its own memory, in its edit screen.</p>
        <Button type="submit" className="shrink-0" disabled={save.isPending || text === saved}>
          Save memory
        </Button>
      </div>
      {save.error && <ErrorNotice error={save.error} />}
    </form>
  );
}
