import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("início mostra saúde financeira, projeção de 30 dias e alertas", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  const acc = await apiAccount(page, "Nubank", 300000);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  const outros = await apiCategoryId(page, "Outros ganhos", "income");
  await apiCall(page, "POST", "/transactions", {
    kind: "income", amount_cents: 600000, occurred_on: "2026-11-05",
    description: "Salário nov", category_id: salario, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 150000, occurred_on: "2026-11-10",
    description: "Mercado nov", category_id: mercado, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/future-incomes", {
    description: "Freela", amount_cents: 50000, expected_on: "2026-12-25",
    category_id: outros, recurrence: "once",
  });

  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  const health = page.getByTestId("health-score");
  await expect(health).toBeVisible();
  await expect(health).toContainText("Saudável");
  await expect(health).toContainText("Liquidez");
  await expect(health).toContainText("100");

  const projection = page.getByTestId("projection-card");
  await expect(projection).toBeVisible();
  await expect(projection).toContainText("Próximos 30 dias");
  await expect(projection).toContainText("Freela");
});
