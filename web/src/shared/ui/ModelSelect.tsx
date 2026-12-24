import { useModelGroups } from "../../api/aiProviders";
import { decodeModelChoice, encodeModelChoice, type ModelChoice } from "../../domain/models";
import { Select } from "./Select";

interface ModelSelectProps {
  label: string;
  value: ModelChoice;
  emptyLabel: string;
  onChange: (choice: ModelChoice) => void;
  className?: string;
}

export function ModelSelect({ label, value, emptyLabel, onChange, className }: ModelSelectProps) {
  const groups = useModelGroups();
  const current = encodeModelChoice(value);
  const isListed = groups.some(({ provider, models }) => provider === value.provider && models.some(({ name }) => name === value.model));

  return (
    <Select aria-label={label} value={current} onChange={(event) => onChange(decodeModelChoice(event.target.value))} className={className}>
      <option value="">{emptyLabel}</option>
      {current && !isListed && <option value={current}>{value.model} (unavailable right now)</option>}
      {groups.map(({ provider, label: groupLabel, models }) => (
        <optgroup key={provider} label={groupLabel}>
          {models.map(({ name, label: modelLabel }) => (
            <option key={name} value={encodeModelChoice({ provider, model: name })}>
              {modelLabel || name}
            </option>
          ))}
        </optgroup>
      ))}
    </Select>
  );
}
