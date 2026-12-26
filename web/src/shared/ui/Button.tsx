import type { ButtonHTMLAttributes } from "react";

type ButtonVariant = "primary" | "secondary" | "danger" | "quietDanger";

const VARIANT_CLASSES: Record<ButtonVariant, string> = {
  primary: "bg-ink text-ink-inverse hover:bg-ink-hover active:bg-ink-pressed",
  secondary: "bg-control text-ink hover:bg-line active:bg-selected",
  quietDanger: "bg-control text-danger hover:bg-line active:bg-selected",
  danger: "bg-danger text-ink-inverse hover:brightness-110",
};

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
}

/** Para um link com cara de botão. */
export const BUTTON_LINK = `button inline-flex h-10 shrink-0 items-center rounded-full px-5 font-semibold whitespace-nowrap ${VARIANT_CLASSES.secondary}`;

export function Button({ variant = "primary", className = "", type = "button", ...props }: ButtonProps) {
  return <button type={type} className={`h-10 shrink-0 rounded-full whitespace-nowrap px-5 font-semibold ${VARIANT_CLASSES[variant]} ${className}`} {...props} />;
}
