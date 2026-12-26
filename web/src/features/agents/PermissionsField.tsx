import type { Agent, PermissionAction, PermissionPolicy } from "../../domain/agent";

const ACTIONS: { action: PermissionAction; label: string }[] = [
  { action: "read_files", label: "Read project files" },
  { action: "write_files", label: "Change files" },
  { action: "run_commands", label: "Run terminal commands" },
];

const POLICIES: { policy: PermissionPolicy; label: string }[] = [
  { policy: "allow", label: "Allow" },
  { policy: "ask", label: "Ask for approval" },
];

interface PermissionsFieldProps {
  permissions: Agent["permissions"];
  onChange: (permissions: Agent["permissions"]) => void;
}

export function PermissionsField({ permissions, onChange }: PermissionsFieldProps) {
  return (
    <section aria-label="Permissions">
      <h2 className="font-medium">Permissions</h2>
      <div className="mt-2 divide-y divide-line rounded-card border border-line bg-card px-4">
        {ACTIONS.map(({ action, label }) => (
          <fieldset key={action} className="flex flex-wrap items-center justify-between gap-2 py-2">
            <legend className="float-left py-1.5">{label}</legend>
            <div className="flex rounded-field bg-panel p-1">
              {POLICIES.map(({ policy, label: policyLabel }) => (
                <label key={policy} className="cursor-pointer rounded-small px-4 py-1.5 text-detail text-ink-muted has-checked:bg-line has-checked:font-medium has-checked:text-ink has-focus-visible:outline-2 has-focus-visible:outline-focus">
                  <input type="radio" name={action} checked={permissions[action] === policy} onChange={() => onChange({ ...permissions, [action]: policy })} className="sr-only" />
                  {policyLabel}
                </label>
              ))}
            </div>
          </fieldset>
        ))}
      </div>
      {permissions.run_commands === "allow" && (
        <p role="status" className="mt-2 text-detail text-attention">
          A command can touch any file on your computer, even outside the project. Without approval, you only find out afterwards.
        </p>
      )}
    </section>
  );
}
