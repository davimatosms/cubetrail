import type { ButtonHTMLAttributes } from "react";

const VARIANT_CLASSES = {
  primary: "bg-ink text-ink-inverse hover:bg-white",
  secondary: "bg-control text-ink hover:bg-line",
} as const;

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: keyof typeof VARIANT_CLASSES;
}

export function Button({ variant = "primary", className = "", type = "button", ...props }: ButtonProps) {
  return <button type={type} className={`h-10 rounded-full px-5 font-semibold transition-colors ${VARIANT_CLASSES[variant]} ${className}`} {...props} />;
}
