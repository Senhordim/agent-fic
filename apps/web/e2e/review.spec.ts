import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("U2: salvar categorias mantém linhas não salvas e não refaz sugestão", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa U2" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const outros = await apiCategoryId(page, "Outros", "expense");
  for (let i = 0; i < 10; i++) {
    await apiCall(page, "POST", "/transactions", {
      kind: "expense", amount_cents: 1000 + i, occurred_on: "2026-12-10",
      description: `Pendente ${i}`, category_id: outros, bank_account_id: acc.id,
    });
  }
  let calls = 0;
  await page.route("**/api/categorize", async (route) => {
    calls += 1;
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ suggestions: [] }),
    });
  });
  await page.goto("/movimentos/categorizar");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("10 de 10 prontos para salvar")).toHaveCount(0);
  await expect(page.getByText("0 de 10 prontos para salvar")).toBeVisible();
  const selects = page.getByLabel("Nova categoria");
  await expect(selects).toHaveCount(10);
  for (let i = 0; i < 3; i++) {
    await selects.nth(i).selectOption({ label: "Mercado" });
  }
  await page.getByRole("button", { name: "Salvar 3 categorias" }).click();
  await expect(page.getByText("3 lançamentos categorizados.").first()).toBeVisible();
  await expect(page.getByLabel("Nova categoria")).toHaveCount(7);
  await page.waitForTimeout(800);
  expect(calls).toBe(1);
});

test("S2: CSP bloqueia imagens externas no cabeçalho", async ({ request }) => {
  const res = await request.get("/entrar");
  expect(res.status()).toBe(200);
  const csp = res.headers()["content-security-policy"] ?? "";
  expect(csp).toContain("img-src 'self' data: blob:");
  expect(csp).toContain("default-src 'self'");
});

test("S5: categorização com IA registra uso e respeita o limite por hora", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa S5" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const outros = await apiCategoryId(page, "Outros", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 5000, occurred_on: "2026-12-10",
    description: "Supermercado S5", category_id: outros, bank_account_id: acc.id,
  });
  const before = await page.request.get("/api/v1/llm-usage/summary");
  const beforeSummary = (await before.json()) as { calls: number };
  const payload = {
    entries: [{ id: "transaction:x", kind: "expense", description: "Supermercado S5" }],
  };
  for (let i = 0; i < 2; i++) {
    const res = await page.request.post("/api/categorize", { data: payload });
    expect(res.status()).toBe(200);
  }
  const after = await page.request.get("/api/v1/llm-usage/summary");
  const afterSummary = (await after.json()) as { calls: number };
  expect(afterSummary.calls).toBe(beforeSummary.calls + 2);
  const blocked = await page.request.post("/api/categorize", { data: payload });
  expect(blocked.status()).toBe(429);
});

test("S4: abortar o stream conta a cota e persiste a mensagem do usuário", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa S4" });
  const threadRes = await page.request.post("/api/v1/chat/threads", { data: {} });
  expect(threadRes.status()).toBe(201);
  const thread = (await threadRes.json()) as { id: string };
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await page.evaluate(async (threadId) => {
    const controller = new AbortController();
    const promise = fetch("/api/chat", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({
        threadId,
        messages: [
          {
            id: "abort-user-1",
            role: "user",
            parts: [{ type: "text", text: "TEST_SLOW_STREAM qual a saúde financeira?" }],
          },
        ],
      }),
      signal: controller.signal,
    }).catch(() => null);
    setTimeout(() => controller.abort(), 120);
    await promise;
  }, thread.id);
  await expect
    .poll(
      async () => {
        const r = await page.request.get("/api/v1/chat/rate-limit?limit=20");
        return ((await r.json()) as { used: number }).used;
      },
      { timeout: 5000 },
    )
    .toBeGreaterThanOrEqual(1);
  await expect
    .poll(
      async () => {
        const r = await page.request.get(`/api/v1/chat/threads/${thread.id}`);
        const data = (await r.json()) as { messages: { role: string; parts: unknown[] }[] };
        return data.messages.some((m) => m.role === "user" && JSON.stringify(m.parts).includes("TEST_SLOW_STREAM"));
      },
      { timeout: 5000 },
    )
    .toBe(true);
});

test("D5: estornar pagamento de dívida pela UI restaura a dívida e remove o movimento", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa D5" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const dividas = await apiCategoryId(page, "Dívidas", "expense");
  const debt = await apiCall<{ id: string }>(page, "POST", "/debts", {
    name: "Empréstimo D5", kind: "loan", outstanding_balance_cents: 50000,
    installments_remaining: 5, installment_amount_cents: 10000,
  });
  await apiCall(page, "POST", `/debts/${debt.id}/payments`, {
    bank_account_id: acc.id, amount_cents: 10000, occurred_on: "2026-12-10", category_id: dividas,
  });
  await page.goto("/movimentos");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: /Pagamento dívida: Empréstimo D5/ }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await page.getByRole("button", { name: "Estornar pagamento" }).click();
  await page.getByRole("button", { name: "Confirmar estorno" }).click();
  await expect(page.getByText("Pagamento dívida: Empréstimo D5")).toHaveCount(0);
  const detail = await page.request.get(`/api/v1/debts/${debt.id}`);
  const data = (await detail.json()) as {
    debt: { outstanding_balance_cents: number; installments_remaining: number; status: string };
  };
  expect(data.debt.outstanding_balance_cents).toBe(50000);
  expect(data.debt.installments_remaining).toBe(5);
  expect(data.debt.status).toBe("active");
});
