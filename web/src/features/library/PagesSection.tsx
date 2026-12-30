import type { Agent } from "../../domain/agent";
import type { ReportPage } from "../../domain/page";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { formatMoment } from "../../shared/time/formatActivityTime";

interface PagesSectionProps {
  pages: ReportPage[];
  agents: Agent[];
  openedId: string | undefined;
  onOpen: (id: string) => void;
}

export function PagesSection({ pages, agents, openedId, onOpen }: PagesSectionProps) {
  return (
    <section aria-labelledby="pages-title" className="mb-8">
      <h2 id="pages-title" className="font-semibold">
        Pages
      </h2>
      <p className="mb-3 text-detail text-ink-muted">Reports that your agents keep up to date.</p>
      <ul className="grid gap-3">
        {pages.map((page) => {
          const agent = agents.find(({ id }) => id === page.agent_id);
          return (
            <li key={page.id}>
              <button
                type="button"
                onClick={() => onOpen(page.id)}
                className={`flex w-full items-center gap-4 rounded-card border bg-card p-4 text-left hover:brightness-125 ${page.id === openedId ? "border-ink-muted" : "border-line"}`}
              >
                {agent && <AgentAvatar agent={agent} size={32} />}
                <span className="min-w-0">
                  <span className="block truncate font-medium">{page.title}</span>
                  <span className="block text-detail text-ink-muted">{[agent?.name, `updated ${formatMoment(new Date(page.updated_at), new Date())}`].filter(Boolean).join(", ")}</span>
                </span>
              </button>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
