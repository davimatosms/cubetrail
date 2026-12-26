import { useId, type InputHTMLAttributes, type ReactNode } from "react";

interface TextFieldProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
  hint?: ReactNode;
  error?: string;
}

export function TextField({ label, hint, error, className = "", ...props }: TextFieldProps) {
  const id = useId();
  return (
    <div className={className}>
      <label htmlFor={id} className="font-medium">
        {label}
      </label>
      <input
        id={id}
        aria-invalid={error ? true : undefined}
        aria-describedby={hint || error ? `${id}-note` : undefined}
        className={`mt-2 h-11 w-full rounded-field border bg-card px-4 outline-none placeholder:text-ink-muted focus-visible:border-ink ${error ? "border-danger" : "border-line"}`}
        {...props}
      />
      {(error || hint) && (
        <p id={`${id}-note`} className={`mt-1.5 text-detail first-letter:uppercase ${error ? "text-danger" : "text-ink-muted"}`}>
          {error ?? hint}
        </p>
      )}
    </div>
  );
}
