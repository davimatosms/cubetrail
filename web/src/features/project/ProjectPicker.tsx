import { useState, type ReactNode } from "react";
import { useChooseFolder, useInspectProject, type Project } from "../../api/onboarding";
import { describeFolder, findProjectName, shortenPath } from "../../domain/project";
import { useUpdateSettings } from "../../api/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow } from "../../shared/ui/Card";
import { Dialog } from "../../shared/ui/Dialog";
import { TextField } from "../../shared/ui/TextField";

/** Escolha da primeira pasta. `children` fica ao lado de "Type the path". */
export function ProjectPicker({ project, children }: { project: Project; children: ReactNode }) {
  const choose = useChooseFolder();
  const update = useUpdateSettings();
  const [isTyping, setIsTyping] = useState(false);
  const [refusal, setRefusal] = useState<string | null>(null);

  function chooseFolder() {
    if (choose.isPending) return;
    setRefusal(null);
    choose.mutate(undefined, {
      onSuccess: ({ dir, valid, reason }) => {
        if (!dir) return;
        if (valid) update.mutate({ project_dir: dir });
        else setRefusal(reason ?? "This folder can't be used.");
      },
    });
  }

  function typePath() {
    // Uma janela ainda aberta continua valendo: só o erro antigo sai.
    if (choose.isError) choose.reset();
    if (update.isError) update.reset();
    setRefusal(null);
    setIsTyping(true);
  }

  const failure = choose.error ?? update.error ?? (refusal ? new Error(refusal) : null);
  return (
    <div>
      <div className="glass px-5">
        <CardRow title={project.dir ? findProjectName(project) : "Choose your project folder"} description={describeProject(project)}>
          {/* aria-disabled, e não disabled, que tiraria o foco do teclado. */}
          <Button variant={project.dir ? "secondary" : "primary"} onClick={chooseFolder} aria-disabled={choose.isPending}>
            {choose.isPending ? "Choose in the window" : project.dir ? "Change" : "Choose folder"}
          </Button>
        </CardRow>
      </div>
      {failure && (
        <div className="mt-3">
          <ErrorNotice error={failure} />
        </div>
      )}
      <div className="mt-6 flex items-center gap-2">
        {children}
        <button type="button" onClick={typePath} className="h-13 rounded-full px-5 font-semibold text-ink-night hover:text-ink">
          Type the path
        </button>
      </div>
      {isTyping && <PathDialog current={project.dir} onClose={() => setIsTyping(false)} />}
    </div>
  );
}

function describeProject(project: Project): string {
  if (!project.dir) return "Agents only work inside it.";
  if (!project.valid) return project.reason ?? "This folder can't be used.";
  return `${shortenPath(project.dir)} · ${describeFolder(project)}`;
}

export function PathDialog({ current, onClose }: { current: string; onClose: () => void }) {
  const [dir, setDir] = useState(current);
  const inspect = useInspectProject();
  const update = useUpdateSettings();
  const refusal = inspect.data && !inspect.data.valid ? (inspect.data.reason ?? "This folder can't be used.") : undefined;

  async function save() {
    const project = await inspect.mutateAsync(dir.trim());
    if (!project.valid) return;
    await update.mutateAsync({ project_dir: project.dir });
    onClose();
  }

  return (
    <Dialog title="Project folder" onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          // O erro aparece no campo, pelo estado das mutações.
          save().catch(() => undefined);
        }}
      >
        <TextField
          label="Full path"
          value={dir}
          onChange={(event) => {
            inspect.reset();
            setDir(event.target.value);
          }}
          error={refusal ?? inspect.error?.message ?? update.error?.message}
          autoFocus
        />
        <Button type="submit" className="self-end" disabled={dir.trim() === "" || inspect.isPending || update.isPending}>
          Use this folder
        </Button>
      </form>
    </Dialog>
  );
}
