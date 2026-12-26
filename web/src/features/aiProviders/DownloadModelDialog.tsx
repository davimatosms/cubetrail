import { useState } from "react";
import { useProviderAction } from "../../api/aiProviders";
import { request } from "../../api/client";
import { Button } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";
import { TextField } from "../../shared/ui/TextField";

/** Sugestões que sabem usar ferramentas, do menor para o maior. */
const SUGGESTIONS = [
  { name: "llama3.2:3b", description: "Light, for summaries and simple tasks. About 2 GB" },
  { name: "qwen2.5-coder:7b", description: "Good for code on computers with 16 GB of memory. About 4.7 GB" },
  { name: "qwen2.5-coder:14b", description: "More capable, needs 32 GB of memory. About 9 GB" },
];

export function DownloadModelDialog({ installed, onClose }: { installed: string[]; onClose: () => void }) {
  const [model, setModel] = useState("");
  const download = useProviderAction((name: string) => request("POST", "/ollama/downloads", { model: name }));
  const start = (name: string) => download.mutate(name, { onSuccess: onClose });

  return (
    <Dialog title="Install model" onClose={onClose}>
      <ul className="flex flex-col gap-2">
        {SUGGESTIONS.filter(({ name }) => !installed.includes(name)).map(({ name, description }) => (
          <li key={name}>
            <button type="button" disabled={download.isPending} onClick={() => start(name)} className="w-full rounded-card border border-line bg-card px-4 py-3 text-left hover:border-ink-muted">
              <span className="font-mono text-detail">{name}</span>
              <span className="mt-0.5 block text-detail text-ink-muted">{description}</span>
            </button>
          </li>
        ))}
      </ul>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          start(model.trim());
        }}
      >
        <TextField label="Another model" value={model} onChange={(event) => setModel(event.target.value)} placeholder="name:version" hint="Use the name shown on ollama.com/library." error={download.error?.message} />
        <Button type="submit" className="self-end" disabled={model.trim() === "" || download.isPending}>
          Download
        </Button>
      </form>
    </Dialog>
  );
}
