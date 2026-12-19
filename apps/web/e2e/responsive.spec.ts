import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("desktop: sidebar, conteúdo amplo, dashboard em colunas e hub em grade", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Desktop" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  const sidebar = page.getByTestId("desktop-sidebar");
  await expect(sidebar).toBeVisible();
  await expect(page.getByTestId("mobile-bottom-nav")).toBeHidden();
  await expect(page.getByRole("heading", { name: "Início" })).toBeVisible();

  const mainBox = await page.locator("main#conteudo").boundingBox();
  expect(mainBox?.width ?? 0).toBeGreaterThan(700);
  const contentBox = await page.locator("main#conteudo > div").boundingBox();
  expect(Math.abs((contentBox?.width ?? 0) - (mainBox?.width ?? 0))).toBeLessThan(2);

  // Sidebar recolhe/expande, libera espaço e persiste a preferência.
  const sidebarExpanded = await sidebar.boundingBox();
  const mainExpanded = await page.locator("main#conteudo").boundingBox();
  await page.getByTestId("sidebar-toggle").click();
  await expect(sidebar).toHaveAttribute("data-collapsed", "true");
  await expect(page.getByTestId("sidebar-toggle")).toHaveAttribute(
    "aria-label",
    "Expandir menu lateral",
  );
  await expect
    .poll(async () => (await sidebar.boundingBox())?.width ?? 0)
    .toBeLessThan(sidebarExpanded?.width ?? 0);
  await expect
    .poll(async () => (await page.locator("main#conteudo").boundingBox())?.width ?? 0)
    .toBeGreaterThan(mainExpanded?.width ?? 0);
  await page.reload();
  await page.waitForLoadState("networkidle");
  await expect(page.getByTestId("desktop-sidebar")).toHaveAttribute("data-collapsed", "true");
  await page.getByTestId("sidebar-toggle").click();
  await expect(page.getByTestId("desktop-sidebar")).toHaveAttribute("data-collapsed", "false");

  const health = await page.getByTestId("health-score").boundingBox();
  const projection = await page.getByTestId("projection-card").boundingBox();
  expect(health?.x ?? 0).toBeLessThan(projection?.x ?? 0);
  expect(Math.abs((health?.y ?? 0) - (projection?.y ?? 0))).toBeLessThan(150);

  await page.getByRole("button", { name: "Novo lançamento" }).click();
  await expect(page.getByRole("heading", { name: "O que você quer registrar?" })).toBeVisible();
  await page.getByRole("button", { name: "Fechar" }).click();

  await sidebar.getByRole("link", { name: "Movimentos" }).click();
  await expect(page).toHaveURL(/\/movimentos$/);
  const filters = await page.getByTestId("movements-filters").boundingBox();
  const list = await page.getByTestId("movements-list").boundingBox();
  expect(filters?.x ?? 0).toBeLessThan(list?.x ?? 0);

  await sidebar.getByRole("link", { name: "Mais" }).click();
  await expect(page).toHaveURL(/\/mais$/);
  const cards = page.locator("ul > li");
  const first = await cards.nth(0).boundingBox();
  const second = await cards.nth(1).boundingBox();
  expect(Math.abs((first?.y ?? 0) - (second?.y ?? 0))).toBeLessThan(5);
  expect(first?.x ?? 0).toBeLessThan(second?.x ?? 0);

  await sidebar.getByRole("link", { name: "Assistente" }).click();
  await expect(page).toHaveURL(/\/agente$/);
  await expect(sidebar).toBeVisible();
});

test("mobile: mantém navegação inferior e não mostra sidebar", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Mobile" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await expect(page.getByTestId("desktop-sidebar")).toBeHidden();
  await expect(page.getByTestId("mobile-bottom-nav")).toBeVisible();
});
