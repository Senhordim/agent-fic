import { expect, type Page } from "@playwright/test";

let seq = 0;

export function uniqueEmail(prefix = "user"): string {
  seq += 1;
  return `${prefix}+${Date.now()}-${seq}@example.com`;
}

export async function apiCall<T>(
  page: Page,
  method: string,
  path: string,
  data?: unknown,
): Promise<T> {
  const res = await page.request.fetch(`/api/v1${path}`, {
    method,
    data: data as never,
  });
  if (!res.ok()) {
    throw new Error(`${method} ${path} -> ${res.status()} ${await res.text()}`);
  }
  const text = await res.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

export async function apiRegisterAndHousehold(
  page: Page,
  opts: { name?: string; household?: string } = {},
): Promise<{ email: string; name: string }> {
  const email = uniqueEmail();
  const name = opts.name ?? "Ana";
  const reg = await page.request.post("/api/v1/auth/register", {
    data: { email, name, password: "segredo123" },
  });
  expect(reg.status()).toBe(201);
  const hh = await page.request.post("/api/v1/households", {
    data: { name: opts.household ?? "Casa Teste" },
  });
  expect(hh.status()).toBe(201);
  return { email, name };
}

export async function apiAccount(
  page: Page,
  name: string,
  initialCents = 0,
): Promise<{ id: string }> {
  return apiCall(page, "POST", "/bank-accounts", {
    name,
    type: "checking",
    initial_balance_cents: initialCents,
  });
}

export async function apiCategoryId(
  page: Page,
  name: string,
  kind: "income" | "expense",
): Promise<string> {
  const res = await apiCall<{ items: { id: string; name: string; kind: string }[] }>(
    page,
    "GET",
    "/categories",
  );
  const c = res.items.find((i) => i.name === name && i.kind === kind);
  if (!c) throw new Error(`categoria ${name} (${kind}) não encontrada`);
  return c.id;
}

export async function apiCard(
  page: Page,
  name: string,
  opts: { limitCents?: number; closingDay?: number; dueDay?: number } = {},
): Promise<{ id: string }> {
  return apiCall(page, "POST", "/credit-cards", {
    name,
    limit_cents: opts.limitCents ?? 500000,
    closing_day: opts.closingDay ?? 10,
    due_day: opts.dueDay ?? 20,
  });
}

export async function apiPurchase(
  page: Page,
  body: {
    credit_card_id: string;
    description: string;
    category_id: string;
    total_amount_cents: number;
    installments_count?: number;
    purchase_date: string;
  },
): Promise<{ id: string }> {
  return apiCall(page, "POST", "/purchases", { installments_count: 1, ...body });
}
