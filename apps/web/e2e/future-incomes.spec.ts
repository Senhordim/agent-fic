import { test, expect } from "@playwright/test";
import { apiAccount, apiRegisterAndHousehold } from "./helpers";

test("entradas futuras: criar, receber e refletir no saldo", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  await apiAccount(page, "Nubank", 0);

  await page.goto("/mais/entradas-futuras");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Nova entrada futura" }).click();
  await page.getByLabel("Descrição").fill("Bônus");
  await page.getByLabel("Valor").fill("200,00");
  await page.getByLabel("Data prevista").fill("2026-12-20");
  await page.getByLabel("Categoria").selectOption({ label: "Outros ganhos" });
  await page.getByRole("button", { name: "Salvar entrada futura" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Bônus")).toBeVisible();
  await expect(page.getByText(/200,00/).first()).toBeVisible();

  await page.getByRole("button", { name: "Receber", exact: true }).click();
  await expect(page.getByLabel("Valor")).toHaveValue("200,00");
  await page.getByRole("button", { name: "Confirmar recebimento" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);

  // Previstas vazia; aba Recebidas mostra Bônus
  await expect(page.getByText("Nenhuma entrada futura por aqui.")).toBeVisible();
  await page.getByRole("button", { name: "Recebidas", exact: true }).click();
  await expect(page.getByText("Bônus")).toBeVisible();

  // Saldo no Início subiu 200,00
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await expect(page.getByTestId("balance-total")).toContainText(/200,00/);
});
