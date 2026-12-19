import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("agente: animação de pensando aparece enquanto aguarda a resposta", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Pensando" });
  await page.route("**/api/chat", async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 900));
    await route.continue();
  });
  await page.goto("/agente");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Nova conversa" }).click();
  await expect(page).toHaveURL(/\/agente\/[0-9a-f-]{36}$/);
  await page.waitForLoadState("networkidle");

  await page.getByRole("button", { name: "Como está minha saúde financeira?" }).click();
  await expect(page.getByTestId("agent-thinking")).toBeVisible();
  await expect(page.getByText("Sua saúde financeira está equilibrada.")).toBeVisible({
    timeout: 15000,
  });
  await expect(page.getByTestId("agent-thinking")).toHaveCount(0);
});
