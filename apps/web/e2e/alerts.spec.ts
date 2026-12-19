import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("inbox de alertas: avaliar, marcar como lido e marcar todos", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  await apiAccount(page, "Nubank", 100000);
  const outros = await apiCategoryId(page, "Outros ganhos", "income");
  const past = new Date();
  past.setUTCDate(past.getUTCDate() - 10);
  const expectedOn = past.toISOString().slice(0, 10);
  for (const desc of ["Atrasada 1", "Atrasada 2"]) {
    await apiCall(page, "POST", "/future-incomes", {
      description: desc, amount_cents: 1000, expected_on: expectedOn,
      category_id: outros, recurrence: "once",
    });
  }

  await page.goto("/mais");
  await page.waitForLoadState("networkidle");
  await page.getByRole("link", { name: /Alertas/ }).click();
  await expect(page).toHaveURL(/\/mais\/alertas$/);

  await expect(page.getByText("Entrada futura atrasada").first()).toBeVisible();
  await expect(page.getByText("2 não lido(s)")).toBeVisible();

  // Marca o primeiro como lido
  await page.getByRole("button", { name: "Marcar como lido" }).first().click();
  await expect(page.getByText("1 não lido(s)")).toBeVisible();

  // Marca todos como lidos
  await page.getByRole("button", { name: "Marcar todos como lidos" }).click();
  await expect(page.getByText("Nenhum alerta não lido")).toBeVisible();
  await expect(page.getByRole("button", { name: "Marcar como lido" })).toHaveCount(0);

  // Início não mostra mais alerta não lido
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await expect(page.getByRole("heading", { name: "Alertas" })).toHaveCount(0);
  await expect(page.getByText("Entrada futura atrasada")).toHaveCount(0);
});
