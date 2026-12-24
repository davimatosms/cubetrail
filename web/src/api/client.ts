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

export function request<T>(method: Method, path: string, body?: unknown): Promise<T> {
  return send(path, body === undefined ? { method } : { method, headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
}

/** Envia o arquivo como está. O nome vai codificado, porque um cabeçalho não aceita acentos. */
export function upload<T>(path: string, file: File): Promise<T> {
  return send(path, { method: "POST", headers: { "Content-Type": "application/octet-stream", "X-File-Name": encodeURIComponent(file.name) }, body: file });
}

async function send<T>(path: string, init: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`/api${path}`, init);
  } catch {
    throw new ApiError("CubeTrail did not respond. Check that it is open.", "offline");
  }
  const text = await response.text();
  if (!response.ok) throw readError(text);
  return (text ? JSON.parse(text) : undefined) as T;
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
