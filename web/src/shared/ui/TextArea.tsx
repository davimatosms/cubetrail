import { useId, type TextareaHTMLAttributes } from "react";

interface TextAreaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  label: string;
  hint?: string;
  /** Começa com uma linha e cresce com o texto. */
  isCompact?: boolean;
}

export function TextArea({ label, hint, isCompact = false, ...props }: TextAreaProps) {
  const id = useId();
  return (
    <div>
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <label htmlFor={id} className="font-medium">
          {label}
        </label>
        {hint && (
          <span id={`${id}-hint`} className="text-detail text-ink-muted">
            {hint}
          </span>
        )}
      </div>
      <textarea
        id={id}
        aria-describedby={hint ? `${id}-hint` : undefined}
        className={`mt-2 field-sizing-content max-h-96 ${isCompact ? "" : "min-h-28"} w-full resize-y rounded-field border border-line bg-card px-4 py-3 leading-6 outline-none placeholder:text-ink-muted focus-visible:border-ink`}
        {...props}
      />
    </div>
  );
}
