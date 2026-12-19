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
