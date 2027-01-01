import { Plus } from "lucide-react";
import type { ReactNode } from "react";
import { groupTemplates, type AgentTemplate } from "../../api/agentTemplates";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";

const GRID = "grid grid-cols-[repeat(auto-fill,minmax(220px,1fr))] gap-5";

interface TemplateGridProps {
  templates: AgentTemplate[];
  /** Indefinido enquanto nada foi escolhido. Nulo é começar do zero. */
  selected?: AgentTemplate | null;
  onSelect: (template: AgentTemplate | null) => void;
}

export function TemplateGrid({ templates, selected, onSelect }: TemplateGridProps) {
  return (
    <div className="flex flex-col gap-8">
      {groupTemplates(templates).map(([group, members]) => (
        <section key={group} aria-label={group}>
          <h2 className="mb-3 text-body font-semibold text-ink-muted">{group}</h2>
          <div className={GRID}>
            {members.map((template) => (
              <TemplateCard key={template.id} name={template.name} role={template.role} isSelected={selected?.id === template.id} onClick={() => onSelect(template)}>
                <AgentAvatar agent={template} size={96} />
              </TemplateCard>
            ))}
          </div>
        </section>
      ))}
      <div className={GRID}>
        <TemplateCard name="From scratch" role="Choose the name, the look and what it does" isSelected={selected === null} onClick={() => onSelect(null)}>
          <span className="flex size-24 items-center justify-center rounded-full border border-line bg-bubble">
            <Plus size={32} aria-hidden="true" />
          </span>
        </TemplateCard>
      </div>
    </div>
  );
}

function TemplateCard({ name, role, isSelected, onClick, children }: { name: string; role: string; isSelected: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <button type="button" aria-pressed={isSelected} onClick={onClick} className={`flex flex-col items-center rounded-card border bg-card px-6 py-6 text-center hover:border-ink-muted ${isSelected ? "border-ink" : "border-line"}`}>
      {children}
      <span className="mt-5 text-title font-semibold">{name}</span>
      <span className="mt-1.5 text-body text-ink-muted">{role}</span>
    </button>
  );
}
