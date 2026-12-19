import { test, expect } from "@playwright/test";
import { apiAccount, apiRegisterAndHousehold } from "./helpers";

test("dívidas: criar, pagar, atualizar saldo e quitar", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  await apiAccount(page, "Nubank", 100000);

  await page.goto("/mais/dividas");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Nova dívida" }).click();
  await page.getByLabel("Nome").fill("Empréstimo");
  await page.getByLabel("Credor (opcional)").fill("Banco X");
  await page.getByLabel("Saldo devedor").fill("1000,00");
  await page.getByRole("button", { name: "Salvar dívida" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByRole("link", { name: /Empréstimo/ })).toBeVisible();

  await page.getByRole("link", { name: /Empréstimo/ }).click();
  await expect(page).toHaveURL(/\/mais\/dividas\/[0-9a-f-]+$/);
  await expect(page.getByRole("heading", { name: "Empréstimo" })).toBeVisible();
  await expect(page.getByTestId("debt-balance")).toContainText(/1\.000,00/);

  // Pagamento parcial de 400,00
  await page.getByRole("button", { name: "Registrar pagamento" }).click();
  await page.getByLabel("Valor").fill("400,00");
  await page.getByLabel("Conta").selectOption({ label: "Nubank" });
  await page.getByRole("button", { name: "Confirmar pagamento" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByTestId("debt-balance")).toContainText(/600,00/);
  await expect(page.getByText("Pagamento dívida: Empréstimo")).toBeVisible();

  // Atualiza saldo devedor para 500,00
  await page.getByRole("button", { name: "Atualizar saldo devedor" }).click();
  await page.getByLabel("Novo saldo devedor").fill("500,00");
  await page.getByLabel("Observação (opcional)").fill("juros do mês");
  await page.getByRole("button", { name: "Salvar saldo" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByTestId("debt-balance")).toContainText(/500,00/);
  await expect(page.getByText(/juros do mês/)).toBeVisible();

  // Quita
  await page.getByRole("button", { name: "Registrar pagamento" }).click();
  await page.getByLabel("Valor").fill("500,00");
  await page.getByRole("button", { name: "Confirmar pagamento" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Quitada", { exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "Registrar pagamento" })).toHaveCount(0);

  // Pagamento aparece em Movimentos
  await page.goto("/movimentos");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Pagamento dívida: Empréstimo").first()).toBeVisible();
});
