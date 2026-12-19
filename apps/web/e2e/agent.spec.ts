import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("agente: cria conversa, recebe card de saúde, persiste e lista", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Agente UI" });
  const acc = await apiAccount(page, "Nubank", 300000);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "income",
    amount_cents: 600000,
    occurred_on: "2026-11-05",
    description: "Salário nov",
    category_id: salario,
    bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 150000,
    occurred_on: "2026-11-10",
    description: "Mercado nov",
    category_id: mercado,
    bank_account_id: acc.id,
  });

  await page.goto("/agente");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Nenhuma conversa ainda")).toBeVisible();

  await page.getByRole("button", { name: "Nova conversa" }).click();
  await expect(page).toHaveURL(/\/agente\/[0-9a-f-]{36}$/);
  const firstThreadUrl = page.url();
  await page.waitForLoadState("networkidle");
  await expect(page.getByTestId("agent-empty")).toBeVisible();

  await page.getByRole("button", { name: "Como está minha saúde financeira?" }).click();

  await expect(page.getByText("Sua saúde financeira está equilibrada.")).toBeVisible({
    timeout: 15000,
  });
  await expect(page.getByRole("button", { name: "Copiar resposta" })).toBeVisible();
  const card = page.getByTestId("tool-health");
  await expect(card).toBeVisible();
  await expect(card).toContainText("Saudável");
  await expect(card).toContainText("/100");
  await expect(card).toContainText("Liquidez");

  // Recarregar mantém mensagens e card persistidos
  await page.reload();
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Sua saúde financeira está equilibrada.")).toBeVisible();
  await expect(page.getByTestId("tool-health")).toContainText("Saudável");

  // /agente lista a conversa com o título automático
  await page.goto("/agente");
  await page.waitForLoadState("networkidle");
  await expect(
    page.getByRole("link", { name: /Saúde financeira/ }),
  ).toBeVisible();

  // Nova conversa cria uma segunda thread
  await page.getByRole("button", { name: "Nova conversa" }).click();
  await expect(page).toHaveURL(/\/agente\/[0-9a-f-]{36}$/);
  await expect.poll(() => page.url()).not.toBe(firstThreadUrl);
});
