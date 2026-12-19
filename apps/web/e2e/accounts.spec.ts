import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("contas bancárias e categorias: criar, editar e arquivar", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });

  await page.goto("/mais/contas");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Nova conta" }).click();
  await page.getByLabel("Nome").fill("Carteira");
  await page.getByLabel("Tipo").selectOption("cash");
  await page.getByLabel("Saldo inicial").fill("100,00");
  await page.getByRole("button", { name: "Salvar conta" }).click();

  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Carteira", { exact: true })).toBeVisible();
  await expect(page.getByText(/100,00/).first()).toBeVisible();

  await page.getByRole("button", { name: "Editar Carteira" }).click();
  await page.getByLabel("Nome").fill("Carteira dinheiro");
  await page.getByRole("button", { name: "Salvar conta" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Carteira dinheiro", { exact: true })).toBeVisible();

  await page.getByRole("button", { name: "Editar Carteira dinheiro" }).click();
  await page.getByRole("button", { name: "Arquivar conta" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Carteira dinheiro", { exact: true })).toHaveCount(0);

  // Categorias
  await page.goto("/mais/categorias");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Nova categoria" }).click();
  await page.getByLabel("Nome").fill("Pets");
  await page.getByLabel("Tipo").selectOption("expense");
  await page.getByRole("button", { name: "Salvar categoria" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Pets", { exact: true })).toBeVisible();

  await page.getByRole("button", { name: "Editar Pets" }).click();
  await page.getByRole("button", { name: "Arquivar categoria" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Pets", { exact: true })).toHaveCount(0);
});
