import { test, expect } from "@playwright/test";

test.describe("autenticação", () => {
  test("redireciona visitante para /entrar", async ({ page }) => {
    await page.goto("/");
    await expect(page).toHaveURL(/\/entrar$/);
  });

  test("cadastro leva ao onboarding", async ({ page }) => {
    await page.goto("/criar-conta");
    await page.getByLabel("Nome").fill("Ana");
    await page.getByLabel("E-mail").fill(`ana+${Date.now()}@example.com`);
    await page.getByLabel("Senha").fill("segredo123");
    await page.getByRole("checkbox", { name: /Li e aceito a Política de Privacidade/ }).check();
    await page.getByRole("button", { name: "Criar conta" }).click();
    await expect(page).toHaveURL(/\/onboarding$/);
  });

  test("login com senha errada mostra erro", async ({ page }) => {
    const email = `ana+${Date.now()}@example.com`;
    const reg = await page.request.post("/api/v1/auth/register", {
      data: { email, name: "Ana", password: "segredo123" },
    });
    expect(reg.status()).toBe(201);
    await page.request.post("/api/v1/auth/logout");

    await page.goto("/entrar");
    await page.getByLabel("E-mail").fill(email);
    await page.getByLabel("Senha").fill("senhaerrada");
    await page.getByRole("button", { name: "Entrar" }).click();
    await expect(page.getByRole("main").getByText("e-mail ou senha inválidos")).toBeVisible();
    await expect(page).toHaveURL(/\/entrar$/);
  });

  test("login correto e logout", async ({ page }) => {
    await page.goto("/criar-conta");
    await page.getByLabel("Nome").fill("Ana");
    await page.getByLabel("E-mail").fill(`ana+${Date.now()}@example.com`);
    await page.getByLabel("Senha").fill("segredo123");
    await page.getByRole("checkbox", { name: /Li e aceito a Política de Privacidade/ }).check();
    await page.getByRole("button", { name: "Criar conta" }).click();
    await expect(page).toHaveURL(/\/onboarding$/);

    const res = await page.request.post("/api/v1/households", {
      data: { name: "Casa Teste" },
    });
    expect(res.status()).toBe(201);

    await page.goto("/inicio");
    await expect(page.getByText("Olá, Ana")).toBeVisible();
    await expect(page.getByText("Casa Teste")).toBeVisible();

    await page.goto("/mais/casa");
    await page.getByRole("button", { name: "Sair" }).click();
    await expect(page).toHaveURL(/\/entrar$/);

    await page.goto("/inicio");
    await expect(page).toHaveURL(/\/entrar$/);
  });
});
