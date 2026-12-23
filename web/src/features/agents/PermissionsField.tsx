import type { Agent, PermissionAction, PermissionPolicy } from "../../domain/agent";

const ACTIONS: { action: PermissionAction; label: string }[] = [
  { action: "read_files", label: "Ler arquivos do projeto" },
  { action: "write_files", label: "Alterar arquivos" },
  { action: "run_commands", label: "Rodar comandos no terminal" },
];

const POLICIES: { policy: PermissionPolicy; label: string }[] = [
  { policy: "allow", label: "Permitir" },
  { policy: "ask", label: "Pedir aprovação" },
];

interface PermissionsFieldProps {
  permissions: Agent["permissions"];
  onChange: (permissions: Agent["permissions"]) => void;
}

export function PermissionsField({ permissions, onChange }: PermissionsFieldProps) {
  return (
    <section aria-label="Permissões">
      <h2 className="font-medium">Permissões</h2>
      <div className="mt-2 divide-y divide-line rounded-2xl border border-line bg-card px-4">
        {ACTIONS.map(({ action, label }) => (
          <fieldset key={action} className="flex flex-wrap items-center justify-between gap-2 py-2">
            <legend className="float-left py-1.5">{label}</legend>
            <div className="flex rounded-xl bg-panel p-1">
              {POLICIES.map(({ policy, label: policyLabel }) => (
                <label key={policy} className="cursor-pointer rounded-lg px-4 py-1.5 text-[13px] text-ink-muted has-checked:bg-line has-checked:font-medium has-checked:text-ink has-focus-visible:outline-2 has-focus-visible:outline-ink">
                  <input type="radio" name={action} checked={permissions[action] === policy} onChange={() => onChange({ ...permissions, [action]: policy })} className="sr-only" />
                  {policyLabel}
                </label>
              ))}
            </div>
          </fieldset>
        ))}
      </div>
      {permissions.run_commands === "allow" && (
        <p role="status" className="mt-2 text-[13px] text-attention">
          Um comando pode mexer em qualquer arquivo do seu computador, mesmo fora do projeto. Sem aprovação, você só descobre depois.
        </p>
      )}
    </section>
  );
}
