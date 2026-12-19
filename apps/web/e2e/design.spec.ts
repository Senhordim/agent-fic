import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("login segue o design system: logo oficial, nota de segurança, botão brand e tema", async ({
  page,
}) => {
  await page.goto("/entrar");
  await page.waitForLoadState("networkidle");

  await expect(page.getByRole("img", { name: "Logotipo Agentfic" })).toBeVisible();
  await expect(page.getByText("Dados protegidos de ponta a ponta")).toBeVisible();
  await expect(page.getByText("gestão financeira familiar")).toBeVisible();
  await expect(page.getByRole("button", { name: "Entrar" })).toHaveClass(/bg-brand-gradient/);

  await page.getByRole("button", { name: "Alterar tema" }).click();
  await page.getByRole("menuitemradio", { name: "Escuro" }).click();
  await expect(page.locator("html")).toHaveClass(/dark/);
  await page.reload();
  await page.waitForLoadState("networkidle");
  await expect(page.locator("html")).toHaveClass(/dark/);

  await page.getByRole("button", { name: "Alterar tema" }).click();
  await page.getByRole("menuitemradio", { name: "Claro" }).click();
  await expect(page.locator("html")).not.toHaveClass(/dark/);
});

test("app segue o design system: logo, saldo em destaque, CTA brand e tema escuro", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Design" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  const sidebar = page.getByTestId("desktop-sidebar");
  await expect(sidebar.getByRole("img", { name: "Logotipo Agentfic" })).toBeVisible();
  await expect(sidebar.getByRole("button", { name: "Novo lançamento" })).toHaveClass(
    /bg-brand-gradient/,
  );
  const balanceBg = await page
    .getByTestId("balance-total")
    .evaluate((el) =>
      getComputedStyle(el.closest('[data-testid="hero-summary"]') as HTMLElement).backgroundImage,
    );
  expect(balanceBg).toContain("linear-gradient");

  await expect(page.getByTestId("quick-actions")).toBeVisible();
  await sidebar.getByRole("button", { name: "Novo lançamento" }).click();
  await expect(page.getByRole("heading", { name: "O que você quer registrar?" })).toBeVisible();
  await page.getByRole("button", { name: "Fechar" }).click();
  await expect(sidebar.getByRole("link", { name: "Contas" })).toBeVisible();

  await sidebar.getByRole("button", { name: "Alterar tema" }).click();
  await page.getByRole("menuitemradio", { name: "Escuro" }).click();
  await expect(page.locator("html")).toHaveClass(/dark/);
  await expect(sidebar.getByRole("img", { name: "Logotipo Agentfic" })).toBeVisible();
});
