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
      <CardRow
        Icon={Folder}
        title={project.dir ? <span className="font-mono text-detail">{project.dir}</span> : "No folder chosen"}
        description={describeProject(project)}
        isConnected={project.valid && project.git}
      >
        <Button variant="secondary" onClick={typePath}>
          Type the path
        </Button>
        {/* aria-disabled, e não disabled, que tiraria o foco do teclado. */}
        <Button variant={project.dir ? "secondary" : "primary"} onClick={chooseFolder} aria-disabled={choose.isPending}>
          {choose.isPending ? "Choose in the window" : project.dir ? "Change folder" : "Choose folder"}
        </Button>
      </CardRow>
      {project.valid && (
        <p className="pb-4 text-detail wrap-anywhere text-ink-muted">
          {project.rules_files?.length ? `Agents follow ${project.rules_files.join(", ")}` : "Add an AGENTS.md or CLAUDE.md to tell agents how to work here."}
        </p>
      )}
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
  if (!dir) return "Agents only work inside it.";
  if (!valid) return reason ?? "This folder can't be used.";
  if (!git) return "No Git: agents work directly on the files.";
  return branch ? `Git project, on branch ${branch}` : "Git project found";
}

function PathDialog({ current, onClose }: { current: string; onClose: () => void }) {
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
