import { Plus } from "lucide-react";
import { useState } from "react";
import { useAgents } from "../../api/conversations";
import { useSchedules } from "../../api/schedules";
import type { Schedule } from "../../domain/schedule";
import { EmptyScene } from "../../shared/feedback/EmptyScene";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { Page } from "../../shared/ui/Page";
import { ScheduleCard } from "./ScheduleCard";
import { ScheduleDialog } from "./ScheduleDialog";

export function SchedulesPage() {
  const { data: schedules, error } = useSchedules();
  const { data: agents = [] } = useAgents();
  const [creating, setCreating] = useState<"task" | "mainAgent" | null>(null);

  const isEmpty = schedules?.length === 0;
  const newTask = (
    <Button className="flex items-center gap-2" disabled={agents.length === 0} onClick={() => setCreating("task")}>
      <Plus size={18} aria-hidden="true" /> New task
    </Button>
  );

  return (
    <Page
      title="Scheduled"
      description="Tasks your agents do on their own while CubeTrail is open."
      // Só depois da carga, para o botão não mudar de lugar na hora do clique.
      action={(schedules || error) && !isEmpty && newTask}
    >
      <div className="flex flex-col gap-8">
        {error && <ErrorNotice error={error} />}
        {isEmpty && (
          <EmptyScene penguin={{ look: { color: "pink", accessory: "hardhat" }, state: "idle" }} title="Nothing scheduled yet" action={newTask}>
            Ask an agent to run the tests every evening, or to sum up the week.
          </EmptyScene>
        )}
        <ScheduleList title="Active" schedules={schedules?.filter(({ enabled }) => enabled)} />
        {schedules && !schedules.some(({ suggest_tokens }) => suggest_tokens) && (
          <section aria-label="Main agent" className="flex flex-wrap items-center justify-between gap-4 rounded-[18px] border border-line bg-card px-5 py-4.5">
            <div className="min-w-0 flex-1 basis-72">
              <h2 className="font-medium">Main agent</h2>
              <p className="text-[13px] text-ink-muted">One agent looks at the project, warns you about problems and suggests what to do. It never changes your project or your apps. Off for now.</p>
            </div>
            <Button variant="secondary" disabled={agents.length === 0} onClick={() => setCreating("mainAgent")}>
              Choose an agent
            </Button>
          </section>
        )}
        <ScheduleList title="Paused" schedules={schedules?.filter(({ enabled }) => !enabled)} />
      </div>
      {creating && <ScheduleDialog agents={agents} isMainAgent={creating === "mainAgent"} onClose={() => setCreating(null)} />}
    </Page>
  );
}

function ScheduleList({ title, schedules = [] }: { title: string; schedules?: Schedule[] }) {
  const { data: agents = [] } = useAgents();
  if (schedules.length === 0) return null;
  return (
    <section aria-label={title}>
      <h2 className="mb-4 text-[15px] font-semibold">{title}</h2>
      <ul className="flex flex-col gap-3">
        {schedules.map((schedule) => {
          const agent = agents.find(({ id }) => id === schedule.agent_id);
          return agent && <ScheduleCard key={schedule.id} schedule={schedule} agent={agent} />;
        })}
      </ul>
    </section>
  );
}
