import fs from "node:fs";
import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold, uniqueEmail } from "./helpers";

test("privacidade, consentimento no cadastro e exportação JSON", async ({ page }) => {
  await page.goto("/entrar");
  await page.getByRole("link", { name: "Política de privacidade" }).click();
  await expect(page).toHaveURL(/\/privacidade$/);
  await expect(page.getByRole("heading", { name: "Política de Privacidade" })).toBeVisible();
  await expect(page.getByRole("heading", { name: /OpenRouter/ })).toBeVisible();
  await expect(page.getByRole("heading", { name: /LGPD/ })).toBeVisible();

  await page.goto("/criar-conta");
  await page.getByLabel("Nome").fill("Ana");
  await page.getByLabel("E-mail").fill(uniqueEmail("lgpd"));
  await page.getByLabel("Senha").fill("segredo123");
  const consent = page.getByRole("checkbox", { name: /Li e aceito a Política de Privacidade/ });
  await expect(consent).not.toBeChecked();
  await page.getByRole("button", { name: "Criar conta" }).click();
  await expect(page).toHaveURL(/\/criar-conta$/);
  await expect(consent).toHaveJSProperty("validity.valid", false);
  await consent.check();
  await page.getByRole("button", { name: "Criar conta" }).click();
  await expect(page).toHaveURL(/\/onboarding$/);

  const hh = await page.request.post("/api/v1/households", { data: { name: "Casa LGPD" } });
  expect(hh.status()).toBe(201);
  const acc = await page.request.post("/api/v1/bank-accounts", {
    data: { name: "Conta LGPD", type: "checking", initial_balance_cents: 1000 },
  });
  expect(acc.status()).toBe(201);

  await page.goto("/mais/casa");
  await page.waitForLoadState("networkidle");
  const [download] = await Promise.all([
    page.waitForEvent("download"),
    page.getByRole("button", { name: "Baixar dados da casa (JSON)" }).click(),
  ]);
  expect(download.suggestedFilename()).toMatch(/^financas-.*\.json$/);
  const filePath = await download.path();
  const data = JSON.parse(fs.readFileSync(filePath as string, "utf8")) as {
    version: number;
    household: { name: string };
    bank_accounts: { name: string }[];
  };
  expect(data.version).toBe(1);
  expect(data.household.name).toBe("Casa LGPD");
  expect(data.bank_accounts).toHaveLength(1);
  expect(data.bank_accounts[0].name).toBe("Conta LGPD");
});

test("dono exclui casa e depois a própria conta com confirmação", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Excluir" });

  await page.goto("/mais/casa");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Excluir casa" }).click();
  await page.getByRole("button", { name: "Excluir definitivamente" }).click();
  await expect(page).toHaveURL(/\/onboarding$/);
  await expect
    .poll(async () => (await page.request.get("/api/v1/households/current")).status())
    .toBe(404);

  const hh = await page.request.post("/api/v1/households", { data: { name: "Casa Conta" } });
  expect(hh.status()).toBe(201);
  await page.goto("/mais/casa");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Excluir minha conta" }).click();
  await page.getByRole("button", { name: "Excluir conta definitivamente" }).click();
  await expect(page).toHaveURL(/\/entrar$/);
  expect((await page.request.get("/api/v1/me")).status()).toBe(401);
});

test("membro não vê excluir casa e pode excluir a própria conta", async ({ page, browser }) => {
  await apiRegisterAndHousehold(page, { name: "Dona", household: "Casa Membro" });
  const inviteRes = await page.request.post("/api/v1/households/invites");
  expect(inviteRes.status()).toBe(201);
  const { code } = (await inviteRes.json()) as { code: string };

  const ctx = await browser.newContext({
    baseURL: "http://localhost:3000",
    viewport: { width: 390, height: 844 },
  });
  const page2 = await ctx.newPage();
  try {
    const reg = await page2.request.post("/api/v1/auth/register", {
      data: { email: uniqueEmail("membro"), name: "Membro", password: "segredo123" },
    });
    expect(reg.status()).toBe(201);
    const accept = await page2.request.post("/api/v1/invites/accept", { data: { code } });
    expect(accept.status()).toBe(200);

    await page2.goto("/mais/casa");
    await page2.waitForLoadState("networkidle");
    await expect(page2.getByRole("button", { name: "Excluir casa" })).toHaveCount(0);
    await page2.getByRole("button", { name: "Excluir minha conta" }).click();
    await page2.getByRole("button", { name: "Excluir conta definitivamente" }).click();
    await expect(page2).toHaveURL(/\/entrar$/);

    // A casa e os dados do dono permanecem.
    const exp = await page.request.get("/api/v1/households/export");
    expect(exp.status()).toBe(200);
    expect(((await exp.json()) as { household: { name: string } }).household.name).toBe(
      "Casa Membro",
    );
  } finally {
    await ctx.close();
  }
});
