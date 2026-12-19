import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { ApiError } from "@/lib/api";

export { ApiError };

export const INTERNAL_API_URL = (
  process.env.INTERNAL_API_URL ?? "http://localhost:8080"
).replace(/\/$/, "");

/** Chamada server-side à API interna do Go, repassando o cookie da requisição. */
export async function serverApi<T>(
  path: string,
  init?: RequestInit,
): Promise<T> {
  if (!path.startsWith("/v1/")) {
    throw new Error(`serverApi: path deve começar com /v1/: ${path}`);
  }
  const cookieHeader = (await cookies()).toString();
  const headers = new Headers(init?.headers);
  if (cookieHeader) {
    headers.set("cookie", cookieHeader);
  }
  if (init?.body !== undefined && !headers.has("content-type")) {
    headers.set("content-type", "application/json");
  }
  const res = await fetch(`${INTERNAL_API_URL}${path}`, {
    ...init,
    headers,
    cache: "no-store",
  });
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
    const env = (data ?? {}) as { error?: { code?: string; message?: string } };
    throw new ApiError(
      res.status,
      env.error?.code ?? "unknown",
      env.error?.message ?? "Não foi possível concluir a operação.",
    );
  }
  return data as T;
}

/** Como serverApi, mas em páginas do app redireciona: 401 → /entrar, 403 (sem casa) → /onboarding. */
export async function appApi<T>(path: string, init?: RequestInit): Promise<T> {
  try {
    return await serverApi<T>(path, init);
  } catch (err) {
    if (err instanceof ApiError) {
      if (err.status === 401) redirect("/entrar");
      if (err.status === 403) redirect("/onboarding");
    }
    throw err;
  }
}
