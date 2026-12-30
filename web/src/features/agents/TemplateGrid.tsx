import { Plus } from "lucide-react";
import type { ReactNode } from "react";
import type { AgentTemplate } from "../../api/agentTemplates";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";

interface TemplateGridProps {
  templates: AgentTemplate[];
  /** Indefinido enquanto nada foi escolhido. Nulo é começar do zero. */
  selected?: AgentTemplate | null;
  onSelect: (template: AgentTemplate | null) => void;
}

export function TemplateGrid({ templates, selected, onSelect }: TemplateGridProps) {
  return (
    <div className="grid grid-cols-[repeat(auto-fit,minmax(220px,1fr))] gap-5">
      {templates.map((template) => (
        <TemplateCard key={template.id} name={template.name} role={template.role} isSelected={selected?.id === template.id} onClick={() => onSelect(template)}>
          <AgentAvatar agent={template} size={96} />
        </TemplateCard>
      ))}
      <TemplateCard name="From scratch" role="Choose the name, the look and what it does" isSelected={selected === null} onClick={() => onSelect(null)}>
        <span className="flex size-24 items-center justify-center rounded-full border border-line bg-bubble">
          <Plus size={32} aria-hidden="true" />
        </span>
      </TemplateCard>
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
