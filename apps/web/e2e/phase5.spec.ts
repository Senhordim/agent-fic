import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

function contrastScript() {
  type Rgba = [number, number, number, number];
  function parseRgba(value: string): Rgba {
    const m = value.match(/rgba?\(([^)]+)\)/);
    if (!m) return [0, 0, 0, 1];
    const parts = m[1].split(/[,\s/]+/).map(Number);
    return [parts[0] ?? 0, parts[1] ?? 0, parts[2] ?? 0, parts[3] ?? 1];
  }
  function composite(fg: Rgba, bg: [number, number, number]): [number, number, number] {
    const a = fg[3];
    return [
      fg[0] * a + bg[0] * (1 - a),
      fg[1] * a + bg[1] * (1 - a),
      fg[2] * a + bg[2] * (1 - a),
    ];
  }
  function lum(rgb: [number, number, number]) {
    const [r, g, b] = rgb.map((c) => {
      const s = c / 255;
      return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b;
  }
  function ratio(a: [number, number, number], b: [number, number, number]) {
    const la = lum(a);
    const lb = lum(b);
    return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05);
  }
  function check(dark: boolean, surface: string, classes: string) {
    const wrapper = document.createElement("div");
    wrapper.className = `${dark ? "dark " : ""}${surface} p-2`;
    const el = document.createElement("span");
    el.className = classes;
    el.textContent = "contraste";
    wrapper.appendChild(el);
    document.body.appendChild(wrapper);
    const wrapperStyle = getComputedStyle(wrapper);
    const elStyle = getComputedStyle(el);
    const baseBg = parseRgba(wrapperStyle.backgroundColor);
    const base: [number, number, number] = [baseBg[0], baseBg[1], baseBg[2]];
    const effectiveBg = composite(parseRgba(elStyle.backgroundColor), base);
    const effectiveText = composite(parseRgba(elStyle.color), effectiveBg);
    const value = ratio(effectiveText, effectiveBg);
    wrapper.remove();
    return value;
  }
  return {
    lightMutedOnCard: check(false, "bg-card", "text-muted-foreground"),
    lightMutedOnBg: check(false, "bg-background", "text-muted-foreground"),
    lightTaglineOnBg: check(false, "bg-background", "text-tagline"),
    lightAmber: check(false, "bg-card", "bg-amber-soft text-amber-foreground"),
    lightBrand: check(false, "bg-card", "bg-brand-soft text-brand-text"),
    darkMutedOnCard: check(true, "bg-card", "text-muted-foreground"),
    darkMutedOnBg: check(true, "bg-background", "text-muted-foreground"),
    darkTaglineOnBg: check(true, "bg-background", "text-tagline"),
    darkAmber: check(true, "bg-card", "bg-amber-soft text-amber-foreground"),
    darkBrand: check(true, "bg-card", "bg-brand-soft text-brand-text"),
  };
}

test("navegação: Configurações e Importar extrato padronizados", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Nav" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  const mobileNav = page.getByTestId("mobile-bottom-nav");
  await expect(mobileNav.getByRole("link", { name: "Configurações" })).toBeVisible();
  await expect(mobileNav.getByRole("link", { name: "Mais" })).toHaveCount(0);

  await page.setViewportSize({ width: 1280, height: 900 });
  const sidebar = page.getByTestId("desktop-sidebar");
  await expect(sidebar.getByRole("link", { name: "Configurações" })).toBeVisible();
  await expect(sidebar.getByRole("link", { name: "Importar extrato" })).toBeVisible();
  await expect(sidebar.getByRole("link", { name: "Mais" })).toHaveCount(0);

  await sidebar.getByRole("link", { name: "Configurações" }).click();
  await expect(page).toHaveURL(/\/mais$/);
  await expect(page.getByRole("heading", { name: "Configurações" })).toBeVisible();
  const main = page.getByRole("main");
  await expect(main.getByRole("link", { name: /Importar extrato/ })).toBeVisible();
  await main.getByRole("link", { name: /Importar extrato/ }).click();
  await expect(page).toHaveURL(/\/mais\/importar-ofx$/);
  await expect(page.getByRole("heading", { name: "Importar extrato" })).toBeVisible();
});

test("contraste AA nos textos auxiliares e badges acessíveis", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Contraste" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "income", amount_cents: 600000, occurred_on: "2026-11-05",
    description: "Salário nov", category_id: salario, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 150000, occurred_on: "2026-11-10",
    description: "Mercado nov", category_id: mercado, bank_account_id: acc.id,
  });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  const ratios = await page.evaluate(contrastScript);
  for (const [name, value] of Object.entries(ratios)) {
    expect(value, `contraste ${name}`).toBeGreaterThanOrEqual(4.5);
  }

  const health = page.getByTestId("health-score");
  await expect(health.getByLabel(/Faixa de saúde:/)).toBeVisible();
  await expect(health.getByLabel(/Faixa de saúde:/)).toContainText(/Saudável|Atenção|Crítico/);
});
