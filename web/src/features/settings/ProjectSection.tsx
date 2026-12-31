import { Folder } from "lucide-react";
import { useState } from "react";
import { useAddProject, useFindProjectFolder, useProjects, useRemoveProject } from "../../api/projects";
import { describeFolder, describeRules, findProjectName, shortenPath, type Project } from "../../domain/project";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { PathDialog } from "../project/ProjectPicker";

export function ProjectSection() {
  const { data: projects = [], error } = useProjects();
  const add = useAddProject();
  const [isTyping, setIsTyping] = useState(false);
  const failure = error ?? add.error;
  return (
    <CardSection title="Projects" note="Removing a project never deletes files. Its conversations come back if you add it again.">
      {projects.map((project) => (
        <ProjectRow key={project.id} project={project} canRemove={projects.length > 1} />
      ))}
      <div className="flex flex-wrap justify-end gap-2 py-3">
        <Button variant="secondary" onClick={() => setIsTyping(true)}>
          Type the path
        </Button>
        {/* aria-disabled, e não disabled, que tiraria o foco do teclado. */}
        <Button onClick={() => !add.isPending && add.mutate()} aria-disabled={add.isPending}>
          {add.isPending ? "Choose in the window" : "Add project"}
        </Button>
      </div>
      {failure && <ErrorNotice error={failure} />}
      {isTyping && <PathDialog current="" onClose={() => setIsTyping(false)} />}
    </CardSection>
  );
}

function ProjectRow({ project, canRemove }: { project: Project; canRemove: boolean }) {
  const name = findProjectName(project);
  const find = useFindProjectFolder(project.id);
  const remove = useRemoveProject();
  const [isRemoving, setIsRemoving] = useState(false);
  return (
    <div>
      <CardRow Icon={Folder} title={name} description={project.valid ? `${shortenPath(project.dir)} · ${describeFolder(project)}` : describeFolder(project)}>
        {!project.valid && (
          <Button variant="secondary" aria-label={`Find the folder of ${name}`} onClick={() => !find.isPending && find.mutate()} aria-disabled={find.isPending}>
            Find folder
          </Button>
        )}
        {canRemove && (
          <Button variant="secondary" aria-label={`Remove project ${name}`} onClick={() => setIsRemoving(true)}>
            Remove
          </Button>
        )}
      </CardRow>
      {project.valid && (project.current || project.rules_files?.length) ? <p className="pb-3 text-detail wrap-anywhere text-ink-muted">{describeRules(project)}</p> : null}
      {find.error && <ErrorNotice error={find.error} />}
      {isRemoving && (
        <ConfirmDialog
          title={`Remove ${name}?`}
          confirmLabel="Remove"
          isDanger={false}
          isWorking={remove.isPending}
          error={remove.error}
          onConfirm={() => remove.mutate(project.id, { onSuccess: () => setIsRemoving(false) })}
          onClose={() => setIsRemoving(false)}
        >
          Its conversations leave the list and its schedules are paused. The files stay on your computer.
        </ConfirmDialog>
      )}
    </div>
  );
}
