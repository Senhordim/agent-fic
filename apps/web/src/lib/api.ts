export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

type ErrorEnvelope = { error?: { code?: string; message?: string } };

async function parseResponse<T>(res: Response): Promise<T> {
  if (res.status === 204) {
    return undefined as T;
  }
  const text = await res.text();
  let data: unknown = undefined;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = undefined;
    }
  }
  if (!res.ok) {
    const env = (data ?? {}) as ErrorEnvelope;
    throw new ApiError(
      res.status,
      env.error?.code ?? "unknown",
      env.error?.message ?? "Não foi possível concluir a operação.",
    );
  }
  return data as T;
}

/** Chamada do browser ao proxy same-origin /api/v1 (rewrite do Next para a API Go). */
export async function browserApi<T>(
  path: string,
  init?: RequestInit,
): Promise<T> {
  if (!path.startsWith("/v1/")) {
    throw new Error(`browserApi: path deve começar com /v1/: ${path}`);
  }
  const headers = new Headers(init?.headers);
  if (init?.body !== undefined && !headers.has("content-type")) {
    headers.set("content-type", "application/json");
  }
  const res = await fetch(`/api/v1${path.slice(3)}`, { ...init, headers });
  return parseResponse<T>(res);
}
