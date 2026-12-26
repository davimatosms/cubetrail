import { useState, type FormEvent } from "react";
import { useCreateHook, useDeleteHook, useHooks, useTrustProjectHooks } from "../../api/hooks";
import { revealHiddenCharacters } from "../../domain/fileChange";
import { describeHook, PROJECT_HOOKS_STATUS, type HookMoment, type ProjectHooks } from "../../domain/hook";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { Select } from "../../shared/ui/Select";

const INPUT = "h-10 min-w-0 rounded-field border border-line bg-canvas px-4 font-mono text-detail outline-none placeholder:text-ink-muted focus-visible:border-ink";

export function HooksSection() {
  const { data, error } = useHooks();
  const deleteHook = useDeleteHook();
  return (
    <CardSection
      title="Hooks"
      note="Your programs, run around the actions of the agents. Before an action, a program that ends with an error blocks it. They run with your access: use full paths, and keep them outside the project."
    >
      {data?.hooks.map((hook) => (
        <CardRow key={hook.id} title={<code className="font-mono text-detail">{hook.command}</code>} description={describeHook(hook)}>
          <Button variant="secondary" aria-label={`Remove hook ${hook.command}`} disabled={deleteHook.isPending} onClick={() => deleteHook.mutate(hook.id)}>
            Remove
          </Button>
        </CardRow>
      ))}
      <NewHookForm />
      {data && data.project.status !== "none" && <ProjectHooksRow project={data.project} />}
      {(error ?? deleteHook.error) && <ErrorNotice error={error ?? deleteHook.error} />}
    </CardSection>
  );
}

function NewHookForm() {
  const createHook = useCreateHook();
  const [moment, setMoment] = useState<HookMoment>("before");
  const [tool, setTool] = useState("*");
  const [command, setCommand] = useState("");

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    createHook.mutate({ moment, tool, command }, { onSuccess: () => setCommand("") });
  }

  return (
    <form onSubmit={handleSubmit} className="py-3">
      <div className="flex flex-wrap gap-2">
        <Select aria-label="When the hook runs" className="w-28" value={moment} onChange={(event) => setMoment(event.target.value as HookMoment)}>
          <option value="before">Before</option>
          <option value="after">After</option>
        </Select>
        <input aria-label="Tool" value={tool} onChange={(event) => setTool(event.target.value)} spellCheck={false} className={`${INPUT} w-32`} />
        <input aria-label="Program" value={command} onChange={(event) => setCommand(event.target.value)} placeholder="/Users/me/check.sh" spellCheck={false} className={`${INPUT} flex-1 basis-40`} />
        <Button type="submit" variant="secondary" disabled={!tool.trim() || !command.trim() || createHook.isPending}>
          Add
        </Button>
      </div>
      {createHook.error && (
        <div className="mt-3">
          <ErrorNotice error={createHook.error} />
        </div>
      )}
    </form>
  );
}

function ProjectHooksRow({ project }: { project: ProjectHooks }) {
  const trust = useTrustProjectHooks();
  const isTrusted = project.status === "trusted";
  return (
    <div className="py-3">
      <p className="font-medium">{project.file}</p>
      <p className={`text-detail ${project.status === "changed" ? "text-attention" : "text-ink-muted"}`}>{PROJECT_HOOKS_STATUS[project.status]}</p>
      {project.error && <p className="mt-1 text-detail text-danger wrap-anywhere">Problem: {project.error}</p>}
      <ul className="mt-2 flex flex-col gap-2">
        {project.hooks.map((hook) => (
          <li key={hook.id} className="text-detail">
            {describeHook(hook)}
            <code className="mt-1 block rounded-small bg-canvas px-3 py-2 font-mono text-label whitespace-pre-wrap wrap-anywhere">{revealHiddenCharacters(hook.command)}</code>
          </li>
        ))}
      </ul>
      <div className="mt-3 flex flex-wrap gap-3">
        {!isTrusted && project.digest && (
          <Button disabled={trust.isPending} onClick={() => trust.mutate(project.digest)}>
            Trust these hooks
          </Button>
        )}
        {project.status !== "untrusted" && (
          <Button variant="secondary" disabled={trust.isPending} onClick={() => trust.mutate("")}>
            Stop trusting
          </Button>
        )}
      </div>
      {trust.error && (
        <div className="mt-3">
          <ErrorNotice error={trust.error} />
        </div>
      )}
    </div>
  );
}
