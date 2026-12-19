export const AGENT_API_URL = (
  process.env.INTERNAL_API_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

export type GoResult<T = unknown> = {
  ok: boolean;
  status: number;
  data: T;
};

/** Chamada à API interna do Go repassando o cookie da requisição do usuário. */
export async function goFetch<T = unknown>(
  cookie: string,
  path: string,
  init?: RequestInit,
): Promise<GoResult<T>> {
  const headers = new Headers(init?.headers);
  if (cookie) {
    headers.set("cookie", cookie);
  }
  const isFormData = typeof FormData !== "undefined" && init?.body instanceof FormData;
  if (init?.body !== undefined && !isFormData && !headers.has("content-type")) {
    headers.set("content-type", "application/json");
  }
  try {
    const res = await fetch(`${AGENT_API_URL}${path}`, {
      ...init,
      headers,
      cache: "no-store",
    });
    const text = await res.text();
    let data: unknown = undefined;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = undefined;
      }
    }
    return { ok: res.ok, status: res.status, data: data as T };
  } catch {
    return {
      ok: false,
      status: 502,
      data: {
        error: {
          code: "upstream_unavailable",
          message: "Não foi possível consultar os dados financeiros agora.",
        },
      } as T,
    };
  }
}

export function goErrorMessage(data: unknown, status: number): string {
  if (data && typeof data === "object") {
    const env = (data as { error?: { message?: unknown } }).error;
    if (env && typeof env.message === "string" && env.message.trim()) {
      return env.message;
    }
  }
  if (status === 401 || status === 403) {
    return "Sessão sem permissão para consultar estes dados.";
  }
  if (status === 404) {
    return "Dados não encontrados.";
  }
  return "Não foi possível consultar os dados financeiros agora.";
}
