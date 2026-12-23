import { Plus } from "lucide-react";
import { useState } from "react";
import { useAgents } from "../../api/conversations";
import { useSchedules } from "../../api/schedules";
import type { Schedule } from "../../domain/schedule";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { Page } from "../../shared/ui/Page";
import { ScheduleCard } from "./ScheduleCard";
import { ScheduleDialog } from "./ScheduleDialog";

export function SchedulesPage() {
  const { data: schedules, error } = useSchedules();
  const { data: agents = [] } = useAgents();
  const [isCreating, setIsCreating] = useState(false);

  return (
    <Page
      title="Agendadas"
      description="Tarefas que seus agentes fazem sozinhos enquanto o CubeTrail está aberto."
      action={
        <Button className="flex items-center gap-2" disabled={agents.length === 0} onClick={() => setIsCreating(true)}>
          <Plus size={18} aria-hidden="true" /> Nova tarefa
        </Button>
      }
    >
      <div className="flex flex-col gap-8">
        {error && <ErrorNotice error={error} />}
        {schedules?.length === 0 && <p className="rounded-[18px] border border-dashed border-line p-8 text-center text-ink-muted">Nenhuma tarefa ainda. Peça, por exemplo, uma revisão do código novo todo dia de manhã.</p>}
        <ScheduleList title="Ativas" schedules={schedules?.filter(({ enabled }) => enabled)} />
        <ScheduleList title="Pausadas" schedules={schedules?.filter(({ enabled }) => !enabled)} />
      </div>
      {isCreating && <ScheduleDialog agents={agents} onClose={() => setIsCreating(false)} />}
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
