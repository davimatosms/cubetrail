import { useState } from "react";
import type { Agent, PermissionAction, PermissionPolicy } from "../../domain/agent";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { Switch } from "../../shared/ui/Switch";
import { FullAccessLists, FullAccessWarning } from "./FullAccessDetails";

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
  hasFullAccess: boolean;
  onChange: (permissions: Agent["permissions"]) => void;
  onFullAccessChange: (hasFullAccess: boolean) => void;
}

export function PermissionsField({ permissions, hasFullAccess, onChange, onFullAccessChange }: PermissionsFieldProps) {
  const [isConfirming, setIsConfirming] = useState(false);
  return (
    <section aria-label="Permissions">
      <h2 className="font-medium">Permissions</h2>
      <div className="mt-2 divide-y divide-line rounded-card border border-line bg-card px-4">
        <div className="flex items-center justify-between gap-4 py-3">
          <div>
            <p>Full access</p>
            <p className="text-detail text-ink-muted">{hasFullAccess ? "Works without asking you, except for the riskiest actions" : "Let this agent work without asking you each time"}</p>
          </div>
          <Switch label="Full access" isOn={hasFullAccess} onChange={(isOn) => (isOn ? setIsConfirming(true) : onFullAccessChange(false))} />
        </div>
        {hasFullAccess ? (
          <div className="py-4">
            <FullAccessLists />
          </div>
        ) : (
          ACTIONS.map(({ action, label }) => (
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
          ))
        )}
      </div>
      {hasFullAccess && (
        <div className="mt-2">
          <FullAccessWarning />
        </div>
      )}
      {!hasFullAccess && permissions.run_commands === "allow" && (
        <p role="status" className="mt-2 text-detail text-attention">
          A command can touch any file on your computer, even outside the project. Without approval, you only find out afterwards.
        </p>
      )}
      {isConfirming && (
        <ConfirmDialog
          title="Give this agent full access?"
          confirmLabel="Give full access"
          isDanger={false}
          isWorking={false}
          onConfirm={() => {
            onFullAccessChange(true);
            setIsConfirming(false);
          }}
          onClose={() => setIsConfirming(false)}
        >
          <div className="flex flex-col gap-4">
            <p>It will work without asking you each time. Rules that never allow something still apply.</p>
            <FullAccessLists />
            <FullAccessWarning />
          </div>
        </ConfirmDialog>
      )}
    </section>
  );
}
