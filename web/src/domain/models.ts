export interface ModelChoice {
  provider: string;
  model: string;
}

export interface ModelOption {
  name: string;
  label?: string;
  /** As versões exatas de um tipo do Claude, da mais nova para a mais antiga. */
  versions?: ModelOption[];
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

/** O tipo e a versão a partir do nome exato: "claude-opus-5-6" vira "Opus 5.6". */
export function describeModel(name: string): string {
  const [, family, version] = /^claude-([a-z]+)-(\d+(?:-\d{1,2})?)(?:-\d{8})?$/.exec(name) ?? [];
  return family && version ? `${family[0]?.toUpperCase()}${family.slice(1)} ${version.replace("-", ".")}` : name;
}

/** O que aparece ao lado do botão de enviar. lastUsed é o modelo que escreveu a última resposta. */
export function labelModelInUse({ provider, model }: ModelChoice, families: ModelOption[], lastUsed: string | undefined): string {
  if (!provider) return lastUsed ? `Auto · ${describeModel(lastUsed)}` : "Auto";
  if (provider !== "claude-code") return model;
  if (model === "default") return "Your plan's choice";
  return families.find(({ name }) => name === model)?.versions?.[0]?.label ?? describeModel(model);
}
