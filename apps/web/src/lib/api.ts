import { dispatchToast } from "@/components/ui/toast";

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

function successToastMessage(method: string, path: string): string {
  const m = method.toUpperCase();
  if (path === "/v1/auth/login") return "Login realizado.";
  if (path === "/v1/auth/register") return "Conta criada com sucesso.";
  if (path === "/v1/auth/logout") return "Sessão encerrada.";
  if (path === "/v1/me/password") return "Senha alterada com sucesso.";
  if (path === "/v1/me" && m === "DELETE") return "Conta excluída.";
  if (path === "/v1/households/reset") return "Conta resetada.";
  if (path === "/v1/households" && m === "DELETE") return "Casa excluída.";
  if (path === "/v1/households" && m === "POST") return "Casa criada.";
  if (path === "/v1/invites/accept") return "Convite aceito.";
  if (path === "/v1/households/invites" && m === "POST") return "Convite gerado.";
  if (path.startsWith("/v1/households/members/") && m === "DELETE") return "Membro removido.";
  if (path === "/v1/transactions" && m === "POST") return "Lançamento registrado.";
  if (path.startsWith("/v1/transactions/") && m === "DELETE") return "Lançamento excluído.";
  if (path === "/v1/transfers") return "Transferência registrada.";
  if (path === "/v1/purchases" && m === "POST") return "Compra registrada.";
  if (path.startsWith("/v1/purchases/") && m === "DELETE") return "Compra excluída.";
  if (path === "/v1/bank-accounts" && m === "POST") return "Conta criada.";
  if (path === "/v1/credit-cards" && m === "POST") return "Cartão criado.";
  if (path === "/v1/categories" && m === "POST") return "Categoria criada.";
  if (path === "/v1/future-incomes" && m === "POST") return "Entrada futura criada.";
  if (path === "/v1/debts" && m === "POST") return "Dívida registrada.";
  if (path === "/v1/ofx/import") return "Importação OFX concluída.";
  if (path.includes("/receive")) return "Entrada recebida.";
  if (path.includes("/cancel")) return "Entrada cancelada.";
  if (path.includes("/payments")) return "Pagamento registrado.";
  if (path.includes("/balance-updates")) return "Saldo atualizado.";
  if (path === "/v1/alerts/read-all") return "Alertas marcados como lidos.";
  if (path.startsWith("/v1/alerts/") && m === "POST") return "Alerta marcado como lido.";
  if (m === "PATCH" || m === "PUT") return "Alterações salvas.";
  if (m === "DELETE") return "Removido com sucesso.";
  if (m === "POST") return "Ação concluída com sucesso.";
  return "Feito.";
}

const IDEMPOTENT_POST_PATHS: RegExp[] = [
  /^\/v1\/transactions$/,
  /^\/v1\/transfers$/,
  /^\/v1\/purchases$/,
  /^\/v1\/credit-cards\/[^/]+\/payments$/,
  /^\/v1\/debts\/[^/]+\/payments$/,
  /^\/v1\/debts\/[^/]+\/balance-updates$/,
  /^\/v1\/future-incomes\/[^/]+\/receive$/,
];

const pendingIdempotencyKeys = new Map<string, string>();

function supportsIdempotency(method: string, path: string): boolean {
  return method === "POST" && IDEMPOTENT_POST_PATHS.some((re) => re.test(path));
}

function newIdempotencyKey(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `idem-${Date.now()}-${Math.random().toString(36).slice(2, 12)}`;
}

/** Chamada do browser ao proxy same-origin /api/v1 (rewrite do Next para a API Go). */
export async function browserApi<T>(
  path: string,
  init?: RequestInit,
  options?: { silent?: boolean },
): Promise<T> {
  if (!path.startsWith("/v1/")) {
    throw new Error(`browserApi: path deve começar com /v1/: ${path}`);
  }
  const silent = options?.silent ?? false;
  const method = (init?.method ?? "GET").toUpperCase();
  const headers = new Headers(init?.headers);
  if (init?.body !== undefined && !headers.has("content-type")) {
    headers.set("content-type", "application/json");
  }
  const idempotent = supportsIdempotency(method, path);
  const bodyKey = typeof init?.body === "string" ? init.body : "";
  const cacheKey = `${method}:${path}:${bodyKey}`;
  if (idempotent && !headers.has("idempotency-key")) {
    let key = pendingIdempotencyKeys.get(cacheKey);
    if (!key) {
      key = newIdempotencyKey();
      if (pendingIdempotencyKeys.size > 100) {
        const first = pendingIdempotencyKeys.keys().next().value;
        if (first) pendingIdempotencyKeys.delete(first);
      }
      pendingIdempotencyKeys.set(cacheKey, key);
    }
    headers.set("Idempotency-Key", key);
  }
  try {
    const res = await fetch(`/api/v1${path.slice(3)}`, { ...init, headers });
    const data = await parseResponse<T>(res);
    if (idempotent) pendingIdempotencyKeys.delete(cacheKey);
    if (!silent && method !== "GET") {
      dispatchToast({ variant: "success", title: successToastMessage(method, path) });
    }
    return data;
  } catch (err) {
    if (!silent && method !== "GET") {
      dispatchToast({
        variant: "error",
        title:
          err instanceof ApiError
            ? err.message
            : "Não foi possível conectar. Tente novamente.",
      });
    }
    throw err;
  }
}
