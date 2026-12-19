import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("shell mobile com navegação inferior e hub Configurações", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa da Ana" });
  await page.goto("/inicio");
  await expect(page).toHaveURL(/\/inicio$/);
  await expect(page.getByText("Olá, Ana")).toBeVisible();
  await expect(page.getByText("Casa da Ana")).toBeVisible();

  const nav = page.getByRole("navigation");
  await expect(nav.getByRole("link", { name: "Início" })).toBeVisible();
  await expect(nav.getByRole("link", { name: "Movimentos" })).toBeVisible();
  await expect(nav.getByRole("button", { name: "Adicionar" })).toBeVisible();
  await expect(nav.getByRole("link", { name: "Assistente" })).toBeVisible();
  await expect(nav.getByRole("link", { name: "Configurações" })).toBeVisible();

  await nav.getByRole("link", { name: "Configurações" }).click();
  await expect(page).toHaveURL(/\/mais$/);
  await expect(page.getByRole("link", { name: /Casa/ })).toBeVisible();
  await page.getByRole("link", { name: /Casa/ }).click();
  await expect(page).toHaveURL(/\/mais\/casa$/);
  await expect(page.getByTestId("my-role")).toHaveText("Dono(a)");

  await nav.getByRole("link", { name: "Movimentos" }).click();
  await expect(page).toHaveURL(/\/movimentos$/);
  await nav.getByRole("link", { name: "Assistente" }).click();
  await expect(page).toHaveURL(/\/agente$/);
});
