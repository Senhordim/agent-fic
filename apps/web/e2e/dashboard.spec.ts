import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("dashboard mostra saldos, resumo do mês e últimos movimentos", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "income", amount_cents: 50000, occurred_on: "2026-12-05",
    description: "Salário dezembro", category_id: salario, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 12345, occurred_on: "2026-12-06",
    description: "Compras da semana", category_id: mercado, bank_account_id: acc.id,
  });

  await page.goto("/inicio");
  await expect(page.getByTestId("balance-total")).toContainText(/1\.376,55/);
  await expect(page.getByText("Nubank").first()).toBeVisible();
  await expect(page.getByText("Salário dezembro")).toBeVisible();
  await expect(page.getByText("Compras da semana")).toBeVisible();
  await expect(page.getByText(/123,45/).first()).toBeVisible();
  await expect(page.getByText(/500,00/).first()).toBeVisible();
  await expect(page.getByText(/1\.376,55/).first()).toBeVisible();
});

test("início: saudação, hero com resumo, alerta crítico em banner, saúde colapsada e contas ocultas com 1 conta", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Hero" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "income", amount_cents: 60000, occurred_on: "2026-11-05",
    description: "Salário nov", category_id: salario, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 8000, occurred_on: "2026-11-10",
    description: "Mercado nov", category_id: mercado, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "income", amount_cents: 50000, occurred_on: "2026-12-05",
    description: "Salário", category_id: salario, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 12500, occurred_on: "2026-12-06",
    description: "Mercado", category_id: mercado, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/debts", {
    name: "Empréstimo atrasado", kind: "loan", outstanding_balance_cents: 50000, due_day: 1,
  });

  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  await expect(page.getByRole("heading", { name: /(Bom dia|Boa tarde|Boa noite), Ana/ })).toBeVisible();
  const hero = page.getByTestId("hero-summary");
  await expect(hero).toContainText("Saldo total");
  await expect(hero).toContainText("Resumo do mês");
  await expect(hero).toContainText("Você gastou 25% do que ganhou");
  await expect(hero).toContainText("Nubank");

  const banner = page.getByTestId("critical-alert-banner");
  await expect(banner).toBeVisible();
  await expect(banner).toContainText("Parcela de dívida vencida");
  await expect(banner.getByRole("link", { name: "Ver dívidas" })).toBeVisible();
  // o alerta crítico não é repetido na lista de alertas
  await expect(page.getByText("Parcela de dívida vencida")).toHaveCount(1);
  await expect(page.getByText("Gasto acima do padrão")).toBeVisible();

  const health = page.getByTestId("health-score");
  await expect(health).toBeVisible();
  await expect(health).toContainText("O que mais pesa:");
  await expect(health.locator("details")).not.toHaveAttribute("open");
  await expect(health).not.toContainText("peso ");
  await health.locator("summary").click();
  await expect(health.locator("details")).toHaveAttribute("open");
  await expect(health).toContainText("Comprometimento de renda");

  await expect(page.getByRole("heading", { name: "Contas" })).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "Próximos 30 dias" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Últimos movimentos" })).toBeVisible();
});
