import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("categorização: erro com retry, seleção múltipla, aplicar aos selecionados e lembrar favorecido", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa P0" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const outros = await apiCategoryId(page, "Outros", "expense");
  const cats = await apiCall<{ items: { id: string; name: string; kind: string }[] }>(
    page,
    "GET",
    "/categories",
  );
  const mercado = cats.items.find((c) => c.name === "Mercado" && c.kind === "expense");
  if (!mercado) throw new Error("Mercado não encontrado");

  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 8000,
    occurred_on: "2026-12-10",
    description: "Supermercado Extra",
    category_id: outros,
    bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 3000,
    occurred_on: "2026-12-11",
    description: "Padaria Central",
    category_id: outros,
    bank_account_id: acc.id,
  });

  let calls = 0;
  await page.route("**/api/categorize", async (route) => {
    calls += 1;
    if (calls === 1) {
      await route.fulfill({
        status: 502,
        contentType: "application/json",
        body: JSON.stringify({
          error: { code: "upstream_error", message: "Não foi possível sugerir categorias com IA agora." },
        }),
      });
      return;
    }
    await route.continue();
  });

  await page.goto("/movimentos/categorizar");
  await page.waitForLoadState("networkidle");
  await expect(
    page.getByRole("alert").filter({ hasText: "Não foi possível sugerir categorias" }),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Tentar novamente" })).toBeVisible();
  await page.getByRole("button", { name: "Tentar novamente" }).click();
  await expect(page.getByText("Sugestão da IA").first()).toBeVisible({ timeout: 10000 });
  await expect(page.getByText(/de 2 prontos para salvar/)).toBeVisible();

  await page.getByLabel("Selecionar todos").check();
  await page
    .getByLabel("Categoria para os selecionados")
    .selectOption({ label: "Mercado (despesa)" });
  await page.getByRole("button", { name: "Aplicar aos selecionados" }).click();

  const selects = page.getByLabel("Nova categoria");
  await expect(selects).toHaveCount(2);
  for (let i = 0; i < 2; i++) {
    await expect(selects.nth(i)).toHaveValue(mercado.id);
  }
  await page.getByLabel("Lembrar categoria para Supermercado Extra").check();
  await page.getByRole("button", { name: "Salvar 2 categorias" }).click();
  await expect(page.getByText("2 lançamentos categorizados.").first()).toBeVisible();

  const rulesRes = await page.request.get("/api/v1/category-rules");
  expect(rulesRes.status()).toBe(200);
  const rules = (await rulesRes.json()) as {
    items: { match_key: string; category_id: string; kind: string }[];
  };
  expect(
    rules.items.some(
      (r) => r.match_key === "supermercado extra" && r.category_id === mercado.id && r.kind === "expense",
    ),
  ).toBe(true);
});

test("home exibe calculado em e alerta de saldo usa texto novo", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa P0 Saldo" });
  const acc = await apiAccount(page, "Nubank", 0);
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 10000,
    occurred_on: new Date().toISOString().slice(0, 10),
    description: "Mercado",
    category_id: mercado,
    bank_account_id: acc.id,
  });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText(/Calculado em/)).toBeVisible();
  await expect(page.getByTestId("critical-alert-banner")).toContainText("Seu saldo está negativo");
  await expect(
    page.getByTestId("critical-alert-banner").getByRole("link", { name: "Ver movimentos" }),
  ).toBeVisible();
});
