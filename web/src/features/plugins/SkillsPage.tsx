import { useState } from "react";
import { useAgents } from "../../api/conversations";
import { useSkills } from "../../api/skills";
import type { Skill } from "../../domain/skill";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { Button } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";
import { Page } from "../../shared/ui/Page";
import { PluginTabs } from "./PluginTabs";
import { SkillDialog } from "./SkillDialog";

export function SkillsPage() {
  const { data: skills = [], error, isSuccess } = useSkills();
  const [open, setOpen] = useState<Skill | "new" | null>(null);
  const own = skills.filter(({ origin }) => !origin);
  const shared = skills.filter(({ origin }) => origin);
  const close = () => setOpen(null);

  return (
    <Page title="Plugins" description="Step-by-step guides that your agents read when a task calls for them." action={<Button onClick={() => setOpen("new")}>New skill</Button>}>
      <PluginTabs />
      <div className="flex max-w-4xl flex-col gap-8">
        {error && <ErrorNotice error={error} />}
        {isSuccess && (
          <>
            <SkillList title="Yours" skills={own} onOpen={setOpen} empty="No skills yet. Create one, or tell an agent to save what it just did as a skill." />
            <SkillList title="From this project" skills={shared} onOpen={setOpen} empty="CubeTrail reads the ones in .claude/skills and .agents/skills." />
            <p className="-mt-4 text-detail text-ink-muted">Every agent can use a skill, unless you turn it off when you edit the agent.</p>
          </>
        )}
      </div>
      {open === "new" ? (
        <SkillDialog onClose={close} />
      ) : open?.origin ? (
        <Dialog title={open.name} onClose={close}>
          <p>{open.description}</p>
          <pre className="max-h-96 overflow-y-auto rounded-field bg-canvas p-4 font-mono text-detail whitespace-pre-wrap wrap-anywhere">{open.steps}</pre>
          <p className="text-detail text-ink-muted">
            To change it, edit {open.origin}/{open.name}/SKILL.md in the project.
          </p>
        </Dialog>
      ) : (
        open && <SkillDialog skill={open} onClose={close} />
      )}
    </Page>
  );
}

interface SkillListProps {
  title: string;
  skills: Skill[];
  empty: string;
  onOpen: (skill: Skill) => void;
}

function SkillList({ title, skills, empty, onOpen }: SkillListProps) {
  const { data: agents = [] } = useAgents();
  return (
    <section aria-label={title}>
      <h2 className="mb-4 text-title font-semibold">{title}</h2>
      {skills.length === 0 && <p className="text-ink-muted">{empty}</p>}
      {skills.length > 0 && (
        <ul className="divide-y divide-line rounded-card border border-line bg-card px-5">
          {skills.map((skill) => {
            const users = agents.filter(({ id }) => skill.agent_ids.includes(id));
            return (
              <li key={skill.name} className="flex flex-wrap items-center gap-x-4 gap-y-2 py-4">
                <div className="min-w-48 flex-1">
                  <button type="button" onClick={() => onOpen(skill)} className="rounded-small font-medium wrap-anywhere hover:underline">
                    {skill.name}
                  </button>
                  <p className="text-detail wrap-anywhere text-ink-muted">{skill.description || "Without a description, agents don’t know when to use it."}</p>
                </div>
                {skill.origin && <span className="text-label text-ink-muted">{skill.origin}</span>}
                <span className="flex gap-1.5 text-detail text-ink-muted">
                  {users.length === 0 && "Off for everyone"}
                  {users.map((agent) => (
                    <span key={agent.id} role="img" aria-label={agent.name} title={agent.name}>
                      <AgentAvatar agent={agent} size={26} />
                    </span>
                  ))}
                </span>
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
