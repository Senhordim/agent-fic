import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("sessão expirada em navegação client-side redireciona para /entrar", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await page.context().clearCookies();

  await page.getByRole("navigation").getByRole("link", { name: "Configurações" }).click();
  await expect(page).toHaveURL(/\/mais$/);
  await page.getByRole("link", { name: /Contas bancárias/ }).click();
  await expect(page).toHaveURL(/\/entrar$/);
});

test("casa apagada em outra aba leva para /onboarding ao navegar", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  const del = await page.request.delete("/api/v1/households");
  expect(del.status()).toBe(204);

  await page.getByRole("navigation").getByRole("link", { name: "Configurações" }).click();
  await expect(page).toHaveURL(/\/mais$/);
  await page.getByRole("link", { name: /Contas bancárias/ }).click();
  await expect(page).toHaveURL(/\/onboarding$/);
});
