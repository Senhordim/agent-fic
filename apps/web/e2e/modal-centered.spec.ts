import { Locator, Page, expect, test } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

async function expectCentered(page: Page, locator: Locator, width: number, height: number) {
  await expect(locator).toBeVisible();
  await expect
    .poll(async () => {
      const box = await locator.boundingBox();
      if (!box) return false;
      const centerX = box.x + box.width / 2;
      const centerY = box.y + box.height / 2;
      return (
        Math.abs(centerX - width / 2) <= 2 &&
        Math.abs(centerY - height / 2) <= 2 &&
        box.x >= 0 &&
        box.y >= 0 &&
        box.x + box.width <= width + 1 &&
        box.y + box.height <= height + 1
      );
    })
    .toBe(true);
  return locator.boundingBox();
}

test("modais ficam centralizados e adaptam ao tamanho da tela", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Modal" });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  await page.getByRole("button", { name: "Adicionar" }).click();
  const sheet = page.getByRole("dialog");
  const mobileBox = await expectCentered(page, sheet, 390, 844);
  expect(mobileBox?.width).toBeLessThanOrEqual(358);
  expect(mobileBox?.width).toBeGreaterThan(300);

  // Redimensiona com o modal aberto: ele continua centralizado e limitado no desktop.
  await page.setViewportSize({ width: 1280, height: 800 });
  const desktopBox = await expectCentered(page, sheet, 1280, 800);
  expect(desktopBox?.width).toBeLessThanOrEqual(448);
  expect(desktopBox?.width).toBeGreaterThan(380);
  await page.getByRole("button", { name: "Fechar" }).last().click();
  await expect(sheet).toHaveCount(0);

  // AlertDialog também centraliza e adapta entre desktop e mobile.
  await page.goto("/mais/perfil");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Excluir minha conta" }).click();
  const alert = page.getByRole("alertdialog");
  await expectCentered(page, alert, 1280, 800);

  await page.setViewportSize({ width: 360, height: 640 });
  const alertMobileBox = await expectCentered(page, alert, 360, 640);
  expect(alertMobileBox?.width).toBeLessThanOrEqual(320);
  await alert.getByRole("button", { name: "Cancelar" }).click();
  await expect(alert).toHaveCount(0);
});
