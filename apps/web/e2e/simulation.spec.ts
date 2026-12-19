import { test, expect } from "@playwright/test";
import { apiCall, apiRegisterAndHousehold } from "./helpers";

test("simulação de quitação: avalanche x snowball com aporte extra", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  await apiCall(page, "POST", "/debts", {
    name: "Cartão caro", kind: "revolving", outstanding_balance_cents: 100000,
    interest_rate_monthly_bps: 1000, installment_amount_cents: 15000,
  });
  await apiCall(page, "POST", "/debts", {
    name: "Empréstimo barato", kind: "loan", outstanding_balance_cents: 50000,
    interest_rate_monthly_bps: 200, installment_amount_cents: 10000,
  });

  await page.goto("/mais/dividas");
  await page.waitForLoadState("networkidle");
  await page.getByRole("link", { name: "Simular quitação" }).click();
  await expect(page).toHaveURL(/\/mais\/dividas\/simulacao$/);

  await page.getByLabel("Aporte extra mensal").fill("100,00");
  await page.getByRole("button", { name: "Simular" }).click();

  await expect(page.getByTestId("best-option")).toContainText("Melhor opção: Avalanche");

  const av = page.getByTestId("strategy-avalanche");
  await expect(av).toBeVisible();
  await expect(av).toContainText("Cartão caro → Empréstimo barato");
  await expect(av).toContainText("meses");

  const sn = page.getByTestId("strategy-snowball");
  await expect(sn).toBeVisible();
  await expect(sn).toContainText("Empréstimo barato → Cartão caro");
});
