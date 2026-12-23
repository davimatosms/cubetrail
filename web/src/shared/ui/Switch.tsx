interface SwitchProps {
  label: string;
  isOn: boolean;
  disabled?: boolean;
  onChange: (isOn: boolean) => void;
}

export function Switch({ label, isOn, disabled, onChange }: SwitchProps) {
  return (
    <button
      type="button"
      role="switch"
      aria-label={label}
      aria-checked={isOn}
      disabled={disabled}
      onClick={() => onChange(!isOn)}
      className={`relative h-6.5 w-11 shrink-0 rounded-full transition-colors disabled:opacity-50 ${isOn ? "bg-success" : "bg-line"}`}
    >
      <span aria-hidden="true" className={`absolute top-0.75 size-5 rounded-full transition-[left] ${isOn ? "left-5.25 bg-ink-inverse" : "left-0.75 bg-ink-muted"}`} />
    </button>
  );
}
