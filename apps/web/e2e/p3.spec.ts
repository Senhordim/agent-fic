import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("tema escuro em todas as telas, sem overflow horizontal e textos >= 12px", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa P3" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "income", amount_cents: 50000, occurred_on: "2026-12-05",
    description: "Salário", category_id: salario, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 12000, occurred_on: "2026-12-06",
    description: "Mercado", category_id: mercado, bank_account_id: acc.id,
  });

  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Alterar tema" }).first().click();
  await page.getByRole("menuitemradio", { name: "Escuro" }).click();
  await expect(page.locator("html")).toHaveClass(/dark/);

  const routes = [
    "/inicio",
    "/movimentos",
    "/movimentos/categorizar",
    "/agente",
    "/mais",
    "/mais/contas",
    "/mais/cartoes",
    "/mais/dividas",
    "/mais/entradas-futuras",
    "/mais/categorias",
    "/mais/alertas",
    "/mais/importar-ofx",
    "/mais/casa",
    "/mais/uso",
    "/mais/perfil",
  ];

  for (const route of routes) {
    await page.goto(route);
    await page.waitForLoadState("networkidle");
    await expect(page.locator("html"), route).toHaveClass(/dark/);
    await expect(page.locator("main").first(), route).toBeVisible();

    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(overflow, `overflow em ${route}`).toBeLessThanOrEqual(1);

    const tiny = await page.evaluate(() => {
      const out: string[] = [];
      const nodes = document.querySelectorAll("main *");
      for (const el of Array.from(nodes)) {
        if (el.children.length > 0) continue;
        if (el.closest("svg")) continue;
        const text = (el.textContent ?? "").trim();
        if (!text) continue;
        const rect = el.getBoundingClientRect();
        if (rect.width <= 0 || rect.height <= 0) continue;
        const style = getComputedStyle(el);
        if (style.visibility === "hidden" || style.display === "none") continue;
        const size = parseFloat(style.fontSize);
        if (size > 0 && size < 12) {
          out.push(`${el.tagName.toLowerCase()} ${size}px: ${text.slice(0, 40)}`);
        }
      }
      return out.slice(0, 10);
    });
    expect(tiny, `textos <12px em ${route}`).toEqual([]);
  }
});
