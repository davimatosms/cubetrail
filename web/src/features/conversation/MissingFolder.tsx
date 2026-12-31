import { TriangleAlert } from "lucide-react";
import { useFindProjectFolder } from "../../api/projects";
import { findProjectName, type Project } from "../../domain/project";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";

/** A pasta do projeto sumiu: a conversa continua legível, mas os agentes não têm onde trabalhar. */
export function MissingFolder({ project }: { project: Project }) {
  const find = useFindProjectFolder(project.id);
  return (
    <div className="mx-4 mt-2">
      <div role="status" className="flex flex-wrap items-center gap-3.5 rounded-card border border-line bg-card px-4 py-3">
        <TriangleAlert size={20} aria-hidden="true" className="shrink-0 text-attention" />
        <div className="min-w-0 flex-1 basis-60">
          <p className="font-semibold wrap-anywhere">The folder {findProjectName(project)} was moved or deleted</p>
          <p className="text-detail text-ink-muted">Your conversations are safe. Find the folder to keep working.</p>
        </div>
        <Button onClick={() => !find.isPending && find.mutate()} aria-disabled={find.isPending}>
          {find.isPending ? "Choose in the window" : "Find folder"}
        </Button>
      </div>
      {find.error && <ErrorNotice error={find.error} />}
    </div>
  );
}
