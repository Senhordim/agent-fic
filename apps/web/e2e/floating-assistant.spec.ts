import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("assistente flutuante: expande, conversa, fecha/reabre e abre em tela cheia", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Flutuante" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  const toggle = page.getByRole("button", { name: "Abrir assistente" });
  await expect(toggle).toBeVisible();
  await toggle.click();

  const panel = page.getByRole("dialog", { name: "Assistente financeiro" });
  await expect(panel).toBeVisible();
  await expect(panel.getByTestId("agent-empty")).toBeVisible({ timeout: 10000 });

  const box = await panel.boundingBox();
  expect(box).not.toBeNull();
  if (box) {
    expect(box.x).toBeGreaterThanOrEqual(0);
    expect(box.y).toBeGreaterThanOrEqual(0);
    expect(box.x + box.width).toBeLessThanOrEqual(390);
    expect(box.y + box.height).toBeLessThanOrEqual(844);
  }

  // Fecha e reabre mantendo a conversa carregada.
  await panel.getByRole("button", { name: "Fechar assistente" }).click();
  await expect(panel).toBeHidden();
  await expect(toggle).toBeVisible();
  await toggle.click();
  await expect(panel).toBeVisible();
  await expect(panel.getByTestId("agent-empty")).toBeVisible();

  await panel.getByRole("button", { name: "Como está minha saúde financeira?" }).click();
  await expect(panel.getByText("Sua saúde financeira está equilibrada.")).toBeVisible({
    timeout: 15000,
  });

  const expand = panel.getByTestId("floating-assistant-expand");
  await expect(expand).toHaveAttribute("href", /^\/agente\/[0-9a-f-]{36}$/);
  const href = await expand.getAttribute("href");
  await expand.click();

  await expect(page).toHaveURL(new RegExp(`${href}$`));
  await expect(page.getByText("Sua saúde financeira está equilibrada.")).toBeVisible();
  await expect(page.getByTestId("floating-assistant-toggle")).toHaveCount(0);
  await expect(page.getByTestId("floating-assistant-panel")).toHaveCount(0);
});
