import type { ButtonHTMLAttributes } from "react";

type ButtonVariant = "primary" | "secondary" | "danger" | "quietDanger";

const VARIANT_CLASSES: Record<ButtonVariant, string> = {
  primary: "bg-ink text-ink-inverse hover:bg-white",
  secondary: "bg-control text-ink hover:bg-line",
  quietDanger: "bg-control text-danger hover:bg-line",
  danger: "bg-danger text-ink-inverse hover:brightness-110",
};

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
}

export function Button({ variant = "primary", className = "", type = "button", ...props }: ButtonProps) {
  return <button type={type} className={`h-10 shrink-0 rounded-full whitespace-nowrap px-5 font-semibold disabled:opacity-50 ${VARIANT_CLASSES[variant]} ${className}`} {...props} />;
}
