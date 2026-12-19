import { test, expect, type Browser, type BrowserContext, type Page } from "@playwright/test";

async function registerUI(page: Page, name: string, email: string) {
  await page.goto("/criar-conta");
  await page.getByLabel("Nome").fill(name);
  await page.getByLabel("E-mail").fill(email);
  await page.getByLabel("Senha").fill("segredo123");
  await page.getByRole("checkbox", { name: /Li e aceito a Política de Privacidade/ }).check();
  await page.getByRole("button", { name: "Criar conta" }).click();
  await expect(page).toHaveURL(/\/onboarding$/);
}

async function setupHouseholdWithInvite(browser: Browser): Promise<{
  ctxA: BrowserContext;
  ctxB: BrowserContext;
  pageA: Page;
  pageB: Page;
  emailA: string;
  emailB: string;
  code: string;
}> {
  const ts = Date.now();
  const emailA = `dono+${ts}@example.com`;
  const emailB = `membro+${ts}@example.com`;

  const ctxA = await browser.newContext();
  const pageA = await ctxA.newPage();
  await registerUI(pageA, "Ana", emailA);
  await pageA.getByLabel("Nome da casa").fill("Casa da Ana");
  await pageA.getByRole("button", { name: "Criar minha casa" }).click();
  await expect(pageA).toHaveURL(/\/inicio$/);
  await pageA.goto("/mais/casa");
  await expect(pageA).toHaveURL(/\/mais\/casa$/);

  await pageA.getByRole("button", { name: "Gerar código de convite" }).click();
  const code = (await pageA.getByTestId("invite-code").innerText()).trim();

  const ctxB = await browser.newContext();
  const pageB = await ctxB.newPage();
  await registerUI(pageB, "Bia", emailB);
  await pageB.getByLabel("Código do convite").fill(code);
  await pageB.getByRole("button", { name: "Entrar com convite" }).click();
  await expect(pageB).toHaveURL(/\/inicio$/);
  await pageB.goto("/mais/casa");
  await expect(pageB).toHaveURL(/\/mais\/casa$/);

  return { ctxA, ctxB, pageA, pageB, emailA, emailB, code };
}

test("dono cria casa, convida e membro entra", async ({ browser }) => {
  const ts = Date.now();
  const emailA = `dono+${ts}@example.com`;
  const emailB = `membro+${ts}@example.com`;

  const ctxA = await browser.newContext();
  const pageA = await ctxA.newPage();
  await registerUI(pageA, "Ana", emailA);

  await pageA.getByLabel("Nome da casa").fill("Casa da Ana");
  await pageA.getByRole("button", { name: "Criar minha casa" }).click();
  await expect(pageA).toHaveURL(/\/inicio$/);
  await pageA.goto("/mais/casa");
  await expect(pageA.getByRole("heading", { name: "Casa da Ana" })).toBeVisible();
  await expect(pageA.getByTestId("my-role")).toHaveText("Dono(a)");

  await pageA.getByRole("button", { name: "Gerar código de convite" }).click();
  const code = (await pageA.getByTestId("invite-code").innerText()).trim();
  expect(code).toMatch(/^[A-Z2-7]{4}(-[A-Z2-7]{4}){3}$/);

  const ctxB = await browser.newContext();
  const pageB = await ctxB.newPage();
  await registerUI(pageB, "Bia", emailB);
  await pageB.getByLabel("Código do convite").fill(code);
  await pageB.getByRole("button", { name: "Entrar com convite" }).click();
  await expect(pageB).toHaveURL(/\/inicio$/);
  await pageB.goto("/mais/casa");
  await expect(pageB.getByRole("heading", { name: "Casa da Ana" })).toBeVisible();
  await expect(pageB.getByTestId("my-role")).toHaveText("Membro");
  await expect(pageB.getByText(emailA)).toBeVisible();
  await expect(pageB.getByText(emailB)).toBeVisible();
  await expect(
    pageB.getByRole("button", { name: "Gerar código de convite" }),
  ).toHaveCount(0);

  await ctxA.close();
  await ctxB.close();
});

test("dono remove membro", async ({ browser }) => {
  const { ctxA, ctxB, pageA, pageB, emailA, emailB } =
    await setupHouseholdWithInvite(browser);

  await pageA.reload();
  await pageA.getByRole("button", { name: "Remover" }).click();
  await pageA.getByRole("button", { name: "Confirmar remoção" }).click();
  await expect(pageA.getByText(emailB)).toHaveCount(0);
  await expect(pageA.getByText(emailA)).toBeVisible();

  await pageB.goto("/mais/casa");
  await expect(pageB).toHaveURL(/\/onboarding$/);

  await ctxA.close();
  await ctxB.close();
});

test("usuário com casa é redirecionado do onboarding", async ({ browser }) => {
  const { ctxA, ctxB, pageA } = await setupHouseholdWithInvite(browser);
  await pageA.goto("/onboarding");
  await expect(pageA).toHaveURL(/\/inicio$/);
  await ctxA.close();
  await ctxB.close();
});
