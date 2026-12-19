import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCard, apiCategoryId, apiPurchase, apiRegisterAndHousehold } from "./helpers";

test("movimentos: lista unificada, abas, busca e exclusão", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  const acc = await apiAccount(page, "Nubank", 0);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  const card = await apiCard(page, "Cartão X");

  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 2500, occurred_on: "2026-12-10",
    description: "Feira", category_id: mercado, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "income", amount_cents: 10000, occurred_on: "2026-12-05",
    description: "Salário dezembro", category_id: salario, bank_account_id: acc.id,
  });
  await apiPurchase(page, {
    credit_card_id: card.id, description: "Notebook", category_id: mercado,
    total_amount_cents: 9000, purchase_date: "2026-12-12",
  });

  await page.goto("/movimentos");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Feira")).toBeVisible();
  await expect(page.getByText("Salário dezembro")).toBeVisible();
  await expect(page.getByText("Notebook")).toBeVisible();

  // Aba Despesas remove a receita
  await page.getByRole("button", { name: "Despesas", exact: true }).click();
  await expect(page.getByText("Feira")).toBeVisible();
  await expect(page.getByText("Notebook")).toBeVisible();
  await expect(page.getByText("Salário dezembro")).toHaveCount(0);

  // Volta para Tudo e busca por "note"
  await page.getByRole("button", { name: "Tudo", exact: true }).click();
  await page.getByLabel("Buscar").fill("note");
  await page.getByLabel("Buscar").press("Enter");
  await expect(page.getByText("Notebook")).toBeVisible();
  await expect(page.getByText("Feira")).toHaveCount(0);
  await expect(page.getByText("Salário dezembro")).toHaveCount(0);

  // Limpa a busca
  await page.getByLabel("Buscar").fill("");
  await page.getByLabel("Buscar").press("Enter");
  await expect(page.getByText("Feira")).toBeVisible();

  // Abre o detalhe de "Feira" e exclui
  await page.getByRole("button", { name: /Feira/ }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.getByRole("button", { name: "Excluir", exact: true }).click();
  await page.getByRole("button", { name: "Confirmar exclusão" }).click();
  await expect(page.getByText("Feira")).toHaveCount(0);
  await expect(page.getByText("Notebook")).toBeVisible();
});

test("excluir transferência remove as duas linhas", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  const accA = await apiAccount(page, "Nubank", 0);
  const accB = await apiAccount(page, "Itaú", 0);
  await apiCall(page, "POST", "/transfers", {
    from_account_id: accA.id, to_account_id: accB.id, amount_cents: 1000, occurred_on: "2026-12-10",
  });

  await page.goto("/movimentos");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Transferência para Itaú")).toBeVisible();
  await expect(page.getByText("Transferência de Nubank")).toBeVisible();

  await page.getByRole("button", { name: /Transferência para Itaú/ }).click();
  await page.getByRole("button", { name: "Excluir", exact: true }).click();
  await page.getByRole("button", { name: "Confirmar exclusão" }).click();
  await expect(page.getByText("Transferência para Itaú")).toHaveCount(0);
  await expect(page.getByText("Transferência de Nubank")).toHaveCount(0);
});
