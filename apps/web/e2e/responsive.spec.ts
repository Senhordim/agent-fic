import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("desktop: sidebar, conteúdo amplo, dashboard em colunas e hub em grade", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Desktop" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  const sidebar = page.getByTestId("desktop-sidebar");
  await expect(sidebar).toBeVisible();
  await expect(page.getByTestId("mobile-bottom-nav")).toBeHidden();
  await expect(page.getByRole("heading", { name: /(Bom dia|Boa tarde|Boa noite), Ana/ })).toBeVisible();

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

  const projection = await page.getByTestId("projection-card").boundingBox();
  const health = await page.getByTestId("health-score").boundingBox();
  expect(projection?.y ?? 0).toBeLessThan(health?.y ?? 0);

  await page.getByRole("button", { name: "Novo lançamento" }).click();
  await expect(page.getByRole("heading", { name: "O que você quer registrar?" })).toBeVisible();
  await page.getByRole("button", { name: "Fechar" }).click();

  await sidebar.getByRole("link", { name: "Movimentos" }).click();
  await expect(page).toHaveURL(/\/movimentos$/);
  const filters = await page.getByTestId("movements-filters").boundingBox();
  const list = await page.getByTestId("movements-list").boundingBox();
  expect(filters?.x ?? 0).toBeLessThan(list?.x ?? 0);

  await sidebar.getByRole("link", { name: "Configurações" }).click();
  await expect(page).toHaveURL(/\/mais$/);
  const cards = page.locator("ul > li");
  const first = await cards.nth(0).boundingBox();
  const second = await cards.nth(1).boundingBox();
  expect(Math.abs((first?.y ?? 0) - (second?.y ?? 0))).toBeLessThan(5);
  expect(first?.x ?? 0).toBeLessThan(second?.x ?? 0);

  await sidebar.getByRole("link", { name: "Assistente", exact: true }).click();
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

test("sem scroll horizontal em 360, 768, 935, 1024 e 1440px", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Responsiva" });
  const acc = await apiAccount(page, "Banco Com Nome Bem Comprido Para Teste", 123456789);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "income",
    amount_cents: 98765432,
    occurred_on: "2026-12-05",
    description: "Salário dezembro empresa com nome muito comprido",
    category_id: salario,
    bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 20456789,
    occurred_on: "2026-12-06",
    description: "Compra no supermercado com uma descrição bem longa para truncar com reticências",
    category_id: mercado,
    bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/future-incomes", {
    description: "Freela com nome bem comprido para testar a projeção",
    amount_cents: 456789,
    expected_on: "2026-12-25",
    category_id: await apiCategoryId(page, "Outros ganhos", "income"),
    recurrence: "once",
  });

  for (const width of [360, 768, 935, 1024, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/inicio");
    await page.waitForLoadState("networkidle");
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow, `overflow horizontal em ${width}px`).toBeLessThanOrEqual(0);

    const desc = page.getByTestId("movement-description").first();
    const descStyle = await desc.evaluate((el) => {
      const s = getComputedStyle(el);
      return { overflow: s.overflow, textOverflow: s.textOverflow, whiteSpace: s.whiteSpace };
    });
    expect(descStyle.overflow).toBe("hidden");
    expect(descStyle.textOverflow).toBe("ellipsis");
    expect(descStyle.whiteSpace).toBe("nowrap");

    const amount = page.getByTestId("movement-amount").first();
    const amountBox = await amount.boundingBox();
    expect((amountBox?.x ?? 0) + (amountBox?.width ?? 0)).toBeLessThanOrEqual(width + 1);
    const clipped = await amount.evaluate((el) => el.scrollWidth > el.clientWidth + 1);
    expect(clipped, `valor cortado em ${width}px`).toBe(false);
  }
});
