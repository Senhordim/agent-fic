import { test, expect } from "@playwright/test";
import {
  apiAccount,
  apiCard,
  apiCategoryId,
  apiPurchase,
  apiRegisterAndHousehold,
} from "./helpers";

test("cartões: lista, detalhe, pagamento de fatura e criação", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const card = await apiCard(page, "Cartão", { limitCents: 500000, closingDay: 10, dueDay: 20 });
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  await apiPurchase(page, {
    credit_card_id: card.id, description: "Compra", category_id: mercado,
    total_amount_cents: 30000, purchase_date: "2026-12-11",
  });

  await page.goto("/mais/cartoes");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Cartão", { exact: true })).toBeVisible();
  await expect(page.getByText(/300,00/).first()).toBeVisible();

  await page.getByRole("link", { name: /Cartão/ }).click();
  await expect(page).toHaveURL(new RegExp(`/mais/cartoes/${card.id}$`));
  await expect(page.getByRole("heading", { name: "Cartão" })).toBeVisible();
  await expect(page.getByText("Em aberto", { exact: true })).toBeVisible();

  // Paga a fatura com o valor default (300,00) e a conta default (Nubank)
  await page.getByRole("button", { name: "Pagar fatura" }).click();
  await expect(page.getByLabel("Valor")).toHaveValue("300,00");
  await page.getByLabel("Conta").selectOption({ label: "Nubank" });
  await page.getByRole("button", { name: "Confirmar pagamento" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Paga", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Pagar fatura" })).toHaveCount(0);

  // Conta debitada em 300,00 → 700,00
  await page.goto("/mais/contas");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText(/700,00/).first()).toBeVisible();
  await expect(acc.id).toBeTruthy();

  // Cria um novo cartão pela UI
  await page.goto("/mais/cartoes");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Novo cartão" }).click();
  await page.getByLabel("Nome").fill("Cartão 2");
  await page.getByLabel("Limite").fill("2000,00");
  await page.getByLabel("Dia de fechamento").fill("5");
  await page.getByLabel("Dia de vencimento").fill("15");
  await page.getByRole("button", { name: "Salvar cartão" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Cartão 2", { exact: true })).toBeVisible();
});
