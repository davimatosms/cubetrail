import { useState } from "react";
import { useProviderAction } from "../../api/aiProviders";
import { request } from "../../api/client";
import { Button } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";
import { TextField } from "../../shared/ui/TextField";

/** Sugestões que sabem usar ferramentas, do menor para o maior. */
const SUGGESTIONS = [
  { name: "llama3.2:3b", description: "Leve, para resumos e tarefas simples. Cerca de 2 GB" },
  { name: "qwen2.5-coder:7b", description: "Bom para código em computadores com 16 GB de memória. Cerca de 4,7 GB" },
  { name: "qwen2.5-coder:14b", description: "Mais capaz, pede 32 GB de memória. Cerca de 9 GB" },
];

export function DownloadModelDialog({ installed, onClose }: { installed: string[]; onClose: () => void }) {
  const [model, setModel] = useState("");
  const download = useProviderAction((name: string) => request("POST", "/ollama/downloads", { model: name }));
  const start = (name: string) => download.mutate(name, { onSuccess: onClose });

  return (
    <Dialog title="Instalar modelo" onClose={onClose}>
      <ul className="flex flex-col gap-2">
        {SUGGESTIONS.filter(({ name }) => !installed.includes(name)).map(({ name, description }) => (
          <li key={name}>
            <button type="button" disabled={download.isPending} onClick={() => start(name)} className="w-full rounded-2xl border border-line bg-card px-4 py-3 text-left hover:border-ink-muted">
              <span className="font-mono text-[13px]">{name}</span>
              <span className="mt-0.5 block text-[13px] text-ink-muted">{description}</span>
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
        <TextField label="Outro modelo" value={model} onChange={(event) => setModel(event.target.value)} placeholder="nome:versão" hint="Use o nome que aparece em ollama.com/library." error={download.error?.message} />
        <Button type="submit" className="self-end" disabled={model.trim() === "" || download.isPending}>
          Baixar
        </Button>
      </form>
    </Dialog>
  );
}
