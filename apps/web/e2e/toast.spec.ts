import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("toast informa ação positiva e negativa", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Toast" });
  await page.goto("/mais/contas");
  await page.waitForLoadState("networkidle");

  await page.getByRole("button", { name: "Nova conta" }).click();
  await page.getByLabel("Nome").fill("Conta Toast");
  await page.getByRole("button", { name: "Salvar conta" }).click();
  const success = page
    .locator('[data-testid="toast"][data-variant="success"]')
    .filter({ hasText: "Conta criada." });
  await expect(success).toBeVisible();

  await page.getByRole("button", { name: "Nova conta" }).click();
  await page.getByLabel("Nome").fill("Conta Toast");
  await page.getByRole("button", { name: "Salvar conta" }).click();
  const error = page.locator('[data-testid="toast"][data-variant="error"]').last();
  await expect(error).toBeVisible();
  await expect(error).toContainText(/conta/i);
  await error.getByRole("button", { name: "Fechar notificação" }).click();
  await expect(error).toHaveCount(0);
});
