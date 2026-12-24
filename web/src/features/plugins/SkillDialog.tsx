import { useState } from "react";
import { ApiError } from "../../api/client";
import { useDeleteSkill, useSaveSkill } from "../../api/skills";
import type { SkillText } from "../../domain/skill";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { Dialog } from "../../shared/ui/Dialog";
import { TextArea } from "../../shared/ui/TextArea";
import { TextField } from "../../shared/ui/TextField";

/** Sem `skill`, cria uma. O nome não muda depois, porque é o da pasta. */
export function SkillDialog({ skill, onClose }: { skill?: SkillText; onClose: () => void }) {
  const [text, setText] = useState<SkillText>(skill ?? { name: "", description: "", steps: "" });
  const [isDeleting, setIsDeleting] = useState(false);
  const save = useSaveSkill(!skill);
  const remove = useDeleteSkill();
  const failedField = save.error instanceof ApiError ? save.error.field : undefined;
  const errorOf = (field: string) => (failedField === field ? save.error?.message : undefined);
  const change = (changes: Partial<SkillText>) => setText((current) => ({ ...current, ...changes }));

  if (skill && isDeleting) {
    return (
      <ConfirmDialog title={`Delete ${skill.name}?`} confirmLabel="Delete" isWorking={remove.isPending} error={remove.error} onConfirm={() => remove.mutate(skill.name, { onSuccess: onClose })} onClose={() => setIsDeleting(false)}>
        The folder of this skill will be deleted forever.
      </ConfirmDialog>
    );
  }

  return (
    <Dialog title={skill ? "Edit skill" : "New skill"} onClose={onClose}>
      <form
        noValidate
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save.mutate(text, { onSuccess: onClose });
        }}
      >
        <TextField label="Name" placeholder="release-notes" value={text.name} readOnly={Boolean(skill)} onChange={(event) => change({ name: event.target.value })} error={errorOf("name")} />
        <TextField label="When to use it" placeholder="Writes the notes of a version from the commits" value={text.description} onChange={(event) => change({ description: event.target.value })} error={errorOf("description")} />
        <TextArea label="Steps" value={text.steps} onChange={(event) => change({ steps: event.target.value })} />
        {save.error && failedField !== "name" && failedField !== "description" && <ErrorNotice error={save.error} />}
        <div className="flex flex-wrap items-center gap-3">
          {skill && (
            <Button variant="quietDanger" onClick={() => setIsDeleting(true)}>
              Delete
            </Button>
          )}
          <span className="flex-1" />
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button type="submit" disabled={save.isPending}>
            Save
          </Button>
        </div>
      </form>
    </Dialog>
  );
}
