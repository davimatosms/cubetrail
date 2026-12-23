import { useState } from "react";
import { useChooseFolder, useInspectProject, type Project } from "../../api/onboarding";
import { useUpdateSettings } from "../../api/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow } from "../../shared/ui/Card";
import { Dialog } from "../../shared/ui/Dialog";
import { TextField } from "../../shared/ui/TextField";
import { Folder } from "lucide-react";

/** Mostra a pasta em que os agentes trabalham e permite trocá-la. */
export function ProjectPicker({ project }: { project: Project }) {
  const choose = useChooseFolder();
  const update = useUpdateSettings();
  const [isTyping, setIsTyping] = useState(false);
  const [refusal, setRefusal] = useState<string | null>(null);

  function chooseFolder() {
    setRefusal(null);
    choose.mutate(undefined, {
      onSuccess: ({ dir, valid, reason }) => {
        if (!dir) return;
        if (valid) update.mutate({ project_dir: dir });
        else setRefusal(reason ?? "Esta pasta não pode ser usada.");
      },
    });
  }

  const failure = choose.error ?? update.error ?? (refusal ? new Error(refusal) : null);
  return (
    <div>
      <CardRow
        Icon={Folder}
        title={project.dir ? <span className="font-mono text-[13px]">{project.dir}</span> : "Nenhuma pasta escolhida"}
        description={describeProject(project)}
        isConnected={project.valid && project.git}
      >
        <Button variant="secondary" onClick={() => setIsTyping(true)}>
          Digitar caminho
        </Button>
        <Button variant={project.dir ? "secondary" : "primary"} onClick={chooseFolder} disabled={choose.isPending}>
          {choose.isPending ? "Escolha na janela" : project.dir ? "Trocar pasta" : "Escolher pasta"}
        </Button>
      </CardRow>
      {failure && (
        <div className="pb-3">
          <ErrorNotice error={failure} />
        </div>
      )}
      {isTyping && <PathDialog current={project.dir} onClose={() => setIsTyping(false)} />}
    </div>
  );
}

function describeProject({ dir, valid, reason, git, branch }: Project): string {
  if (!dir) return "Os agentes só trabalham dentro dela.";
  if (!valid) return reason ?? "Esta pasta não pode ser usada.";
  if (!git) return "Sem Git: os agentes trabalham direto nos arquivos.";
  return branch ? `Projeto Git, na branch ${branch}` : "Projeto Git encontrado";
}

function PathDialog({ current, onClose }: { current: string; onClose: () => void }) {
  const [dir, setDir] = useState(current);
  const inspect = useInspectProject();
  const update = useUpdateSettings();
  const refusal = inspect.data && !inspect.data.valid ? (inspect.data.reason ?? "Esta pasta não pode ser usada.") : undefined;

  async function save() {
    const project = await inspect.mutateAsync(dir.trim());
    if (!project.valid) return;
    await update.mutateAsync({ project_dir: project.dir });
    onClose();
  }

  return (
    <Dialog title="Pasta do projeto" onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          // O erro aparece no campo, pelo estado das mutações.
          save().catch(() => undefined);
        }}
      >
        <TextField
          label="Caminho completo"
          value={dir}
          onChange={(event) => {
            inspect.reset();
            setDir(event.target.value);
          }}
          error={refusal ?? inspect.error?.message ?? update.error?.message}
          autoFocus
        />
        <Button type="submit" className="self-end" disabled={dir.trim() === "" || inspect.isPending || update.isPending}>
          Usar esta pasta
        </Button>
      </form>
    </Dialog>
  );
}
