import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { request } from "../../api/client";
import { queryKeys } from "../../api/queryKeys";
import type { Thread } from "../../domain/conversation";
import { Button } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";
import { TextField } from "../../shared/ui/TextField";

export function RenameThreadDialog({ thread, onClose }: { thread: Thread; onClose: () => void }) {
  const client = useQueryClient();
  const [title, setTitle] = useState(thread.title);
  const rename = useMutation({
    mutationFn: () => request("PATCH", `/threads/${thread.id}`, { title: title.trim() }),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: queryKeys.threads });
      onClose();
    },
  });

  return (
    <Dialog title="Renomear conversa" onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          rename.mutate();
        }}
      >
        <TextField label="Nome" value={title} onChange={(event) => setTitle(event.target.value)} error={rename.error?.message} autoFocus />
        <Button type="submit" className="self-end" disabled={rename.isPending || title.trim() === ""}>
          Salvar
        </Button>
      </form>
    </Dialog>
  );
}
