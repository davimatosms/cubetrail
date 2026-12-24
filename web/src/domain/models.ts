export interface ModelChoice {
  provider: string;
  model: string;
}

export interface ModelOption {
  name: string;
  label?: string;
}

export interface ModelGroup {
  provider: string;
  label: string;
  models: ModelOption[];
}

/** O nome do modelo pode ter "/" e ":", então só a primeira barra separa o provedor. */
export function encodeModelChoice({ provider, model }: ModelChoice): string {
  return provider ? `${provider}/${model}` : "";
}

export function decodeModelChoice(value: string): ModelChoice {
  const separator = value.indexOf("/");
  return separator < 0 ? { provider: "", model: "" } : { provider: value.slice(0, separator), model: value.slice(separator + 1) };
}

export function formatBytes(bytes: number): string {
  const gigabytes = bytes / 1e9;
  const [value, unit] = gigabytes >= 1 ? [gigabytes, "GB"] : [bytes / 1e6, "MB"];
  return `${value.toLocaleString("en-US", { maximumFractionDigits: 1 })} ${unit}`;
}
