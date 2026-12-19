import { test, expect } from "@playwright/test";
import { apiAccount, apiRegisterAndHousehold } from "./helpers";

test("registro rápido: despesa pelo FAB e validação de receita", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  await apiAccount(page, "Nubank", 0);
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await expect(page).toHaveURL(/\/inicio$/);

  await page.getByRole("button", { name: "Adicionar" }).click();
  await page.getByRole("button", { name: /Despesa/ }).click();
  await page.getByLabel("Valor").fill("45,90");
  await page.getByLabel("Data").fill("2026-12-18");
  await page.getByLabel("Descrição").fill("Padaria");
  await page.getByLabel("Categoria").selectOption({ label: "Mercado" });
  await page.getByLabel("Conta").selectOption({ label: "Nubank" });
  await page.getByRole("button", { name: "Salvar despesa" }).click();

  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Padaria")).toBeVisible();
  await expect(page.getByText(/45,90/).first()).toBeVisible();

  // Receita sem valor → erro de validação inline e o sheet continua aberto
  await page.getByRole("button", { name: "Adicionar" }).click();
  await page.getByRole("button", { name: "Receita Entrada em conta" }).click();
  await page.getByLabel("Descrição").fill("Sem valor");
  await page.getByRole("button", { name: "Salvar receita" }).click();
  await expect(page.getByText("Informe um valor válido maior que zero.")).toBeVisible();
  await expect(page.getByRole("dialog")).toBeVisible();
});
