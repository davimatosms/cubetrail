import { isRelayed, requestFromComputer } from "./relay";

/** Erro com uma mensagem que pode ser mostrada à pessoa. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly code: string,
    readonly field?: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

type Method = "GET" | "POST" | "PUT" | "PATCH" | "DELETE";

export function request<T>(method: Method, path: string, body?: unknown, signal?: AbortSignal): Promise<T> {
  return send(path, body === undefined ? { method, signal } : { method, signal, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
}

/** Envia o arquivo como está. O nome vai codificado, porque um cabeçalho não aceita acentos. */
export function upload<T>(path: string, file: File): Promise<T> {
  return send(path, { method: "POST", headers: { "Content-Type": "application/octet-stream", "X-File-Name": encodeURIComponent(file.name) }, body: file });
}

/** O conteúdo como veio, sem interpretar. */
export function requestText(path: string): Promise<string> {
  return sendForText(path, { method: "GET" });
}

async function send<T>(path: string, init: RequestInit): Promise<T> {
  const text = await sendForText(path, init);
  return (text ? JSON.parse(text) : undefined) as T;
}

async function sendForText(path: string, init: RequestInit): Promise<string> {
  if (isRelayed()) {
    const answer = await requestFromComputer(init.method ?? "GET", `/api${path}`, typeof init.body === "string" ? init.body : undefined);
    const text = new TextDecoder().decode(answer.body);
    if (!answer.ok) throw readError(text);
    return text;
  }
  let response: Response;
  try {
    response = await fetch(`/api${path}`, init);
  } catch {
    throw new ApiError("CubeTrail did not respond. Check that it is open.", "offline");
  }
  const text = await response.text();
  if (!response.ok) throw readError(text);
  return text;
}

function readError(text: string): ApiError {
  try {
    const { error } = JSON.parse(text) as { error: { message: string; code: string; field?: string } };
    return new ApiError(error.message, error.code, error.field);
  } catch {
    return new ApiError("CubeTrail sent an unexpected response.", "unexpected");
  }
}

export function getErrorMessage(error: unknown): string {
  return error instanceof Error ? error.message : "Something went wrong.";
}

export function hasErrorCode(error: unknown, code: string): boolean {
  return error instanceof ApiError && error.code === code;
}
