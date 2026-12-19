import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("projeção 30 dias: gráfico de linha com eixo, pontos e tooltip", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Projeção" });
  await apiAccount(page, "Nubank", 100000);
  const outros = await apiCategoryId(page, "Outros ganhos", "income");
  const now = new Date();
  const target = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate() + 5));
  await apiCall(page, "POST", "/future-incomes", {
    description: "Freela",
    amount_cents: 50000,
    expected_on: target.toISOString().slice(0, 10),
    category_id: outros,
    recurrence: "once",
  });

  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  const projection = page.getByTestId("projection-card");
  await expect(projection).toContainText("Próximos 30 dias");
  await expect(projection.locator('svg[role="img"]')).toBeVisible();
  await expect(projection).toContainText("Freela");
  await expect(projection).toContainText("Linha tracejada: R$ 0,00");

  const point = projection.locator('g[role="img"]').first();
  await point.focus();
  await expect(projection.getByRole("tooltip")).toBeVisible();
  await expect(projection.getByRole("tooltip")).toContainText("Entrada prevista: Freela");
  await expect(projection.getByRole("tooltip")).toContainText("Entrada +");
});

test("projeção 30 dias: estado vazio leva para Entradas futuras", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Vazia" });
  await apiAccount(page, "Nubank", 100000);
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  const projection = page.getByTestId("projection-card");
  await expect(projection).toContainText("Cadastre salário e contas fixas para prever seu mês");
  await expect(
    projection.getByRole("link", { name: "Cadastrar entradas futuras" }),
  ).toHaveAttribute("href", "/mais/entradas-futuras");
});

test("últimos movimentos: agrupa por dia, limpa descrição e mostra original no detalhe", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Movimentos" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  const today = new Date();
  const iso = (delta: number) =>
    new Date(Date.UTC(today.getUTCFullYear(), today.getUTCMonth(), today.getUTCDate() + delta))
      .toISOString()
      .slice(0, 10);
  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 5000,
    occurred_on: iso(0),
    description: 'Pix enviado: "Cp :08561701-Lucas divino de sousa"',
    category_id: mercado,
    bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 7000,
    occurred_on: iso(-1),
    description: 'Compra no debito: "No estabelecimento MP *SRBATATAS"',
    category_id: mercado,
    bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 3000,
    occurred_on: iso(-10),
    description: "Feira",
    category_id: mercado,
    bank_account_id: acc.id,
  });

  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await expect(page.getByRole("heading", { name: "Hoje" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Ontem" })).toBeVisible();
  await expect(page.getByText("Lucas Divino de Sousa")).toBeVisible();
  await expect(page.getByText("Srbatatas")).toBeVisible();

  await page.goto("/movimentos");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: /Lucas Divino de Sousa/ }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog).toContainText("Descrição original");
  await expect(dialog).toContainText('Pix enviado: "Cp :08561701-Lucas divino de sousa"');
});

test("categorização em lote com IA aplica sugestão revisada", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Categorizar" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const outros = await apiCategoryId(page, "Outros", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 8000,
    occurred_on: "2026-12-10",
    description: "Supermercado Extra",
    category_id: outros,
    bank_account_id: acc.id,
  });

  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  const card = page.getByTestId("uncategorized-card");
  await expect(card).toBeVisible();
  await expect(card).toContainText("1 movimento sem categoria — Categorizar com IA");
  await card.click();
  await expect(page).toHaveURL(/\/movimentos\/categorizar$/);

  await expect(page.getByText("Supermercado Extra").first()).toBeVisible();
  const select = page.getByLabel("Nova categoria").first();
  await expect(page.getByText("Sugestão da IA").first()).toBeVisible({ timeout: 10000 });
  await expect(select).not.toHaveValue("");
  const selectedText = await select.evaluate(
    (el) => (el as HTMLSelectElement).options[(el as HTMLSelectElement).selectedIndex].text,
  );
  expect(selectedText).toBe("Mercado");

  await page.getByRole("button", { name: "Salvar 1 categoria" }).click();
  await expect(page.getByText("1 lançamento categorizado.").first()).toBeVisible();
  const check = await page.request.get("/api/v1/movements?uncategorized=true&limit=100");
  expect(check.status()).toBe(200);
  const data = (await check.json()) as { items: unknown[] };
  expect(data.items).toHaveLength(0);
});
