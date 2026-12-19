import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("a11y: skip link, landmark, alvos de toque ≥44px e nomes acessíveis", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa A11y" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  await expect(page.locator("html")).toHaveAttribute("lang", "pt-BR");
  await expect(page.locator("main#conteudo")).toBeVisible();
  const skip = page.locator('a[href="#conteudo"]');
  await expect(skip).toHaveCount(1);
  await page.keyboard.press("Tab");
  await expect(skip).toBeFocused();
  await expect(skip).toBeVisible();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/#conteudo$/);

  const nav = page.getByRole("navigation", { name: "Navegação principal" });
  const navLinks = nav.getByRole("link");
  const navCount = await navLinks.count();
  expect(navCount).toBeGreaterThanOrEqual(4);
  for (let i = 0; i < navCount; i++) {
    const box = await navLinks.nth(i).boundingBox();
    expect(box?.width ?? 0).toBeGreaterThanOrEqual(44);
    expect(box?.height ?? 0).toBeGreaterThanOrEqual(44);
  }
  const fab = page.getByRole("button", { name: "Adicionar" });
  const fabBox = await fab.boundingBox();
  expect(fabBox?.width ?? 0).toBeGreaterThanOrEqual(44);
  expect(fabBox?.height ?? 0).toBeGreaterThanOrEqual(44);

  await fab.click();
  const close = page.getByRole("button", { name: "Fechar" });
  await expect(close).toBeVisible();
  const closeBox = await close.boundingBox();
  expect(closeBox?.width ?? 0).toBeGreaterThanOrEqual(44);
  expect(closeBox?.height ?? 0).toBeGreaterThanOrEqual(44);
  await close.click();

  await page.goto("/agente");
  await page.waitForLoadState("networkidle");
  const homeNew = page.getByRole("button", { name: "Nova conversa" });
  const homeNewBox = await homeNew.boundingBox();
  expect(homeNewBox?.height ?? 0).toBeGreaterThanOrEqual(44);
  await homeNew.click();
  await expect(page).toHaveURL(/\/agente\/[0-9a-f-]{36}$/);
  await page.waitForLoadState("networkidle");

  for (const name of ["Conversas", "Nova conversa"]) {
    const box = await page.getByRole("button", { name }).boundingBox();
    expect(box?.width ?? 0).toBeGreaterThanOrEqual(44);
    expect(box?.height ?? 0).toBeGreaterThanOrEqual(44);
  }
  await expect(page.getByRole("textbox", { name: "Mensagem para o assistente" })).toBeVisible();
  const send = page.getByRole("button", { name: "Enviar mensagem" });
  const sendBox = await send.boundingBox();
  expect(sendBox?.width ?? 0).toBeGreaterThanOrEqual(44);
  expect(sendBox?.height ?? 0).toBeGreaterThanOrEqual(44);
});
