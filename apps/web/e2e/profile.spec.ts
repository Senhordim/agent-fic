import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold, uniqueEmail } from "./helpers";

test("perfil: mostra dados do usuário e troca a senha", async ({ page, request }) => {
  const { email } = await apiRegisterAndHousehold(page, {
    name: "Ana",
    household: "Casa Perfil",
  });

  await page.goto("/mais");
  await page.waitForLoadState("networkidle");
  await page.getByRole("link", { name: /Perfil/ }).click();
  await expect(page).toHaveURL(/\/mais\/perfil$/);
  await page.waitForLoadState("networkidle");

  const data = page.getByTestId("profile-data");
  await expect(data).toContainText("Ana");
  await expect(data).toContainText(email);
  await expect(data).toContainText("Casa Perfil");
  await expect(data).toContainText("Dono(a)");
  await expect(data).toContainText("Conta criada em");

  const current = page.getByLabel("Senha atual");
  const next = page.getByLabel("Nova senha", { exact: true });
  const confirm = page.getByLabel("Confirmar nova senha");
  const submit = page.getByRole("button", { name: "Alterar senha" });

  await current.fill("segredo123");
  await next.fill("novasenha123");
  await confirm.fill("outra123");
  await submit.click();
  await expect(page.getByText("As senhas não coincidem.")).toBeVisible();

  await current.fill("errada123");
  await next.fill("novasenha123");
  await confirm.fill("novasenha123");
  await submit.click();
  await expect(page.getByRole("main").getByText("senha atual inválida")).toBeVisible();

  await current.fill("segredo123");
  await submit.click();
  await expect(page.getByRole("main").getByText("Senha alterada com sucesso.")).toBeVisible();
  expect((await page.request.get("/api/v1/me")).status()).toBe(200);

  const oldLogin = await request.post("/api/v1/auth/login", {
    data: { email, password: "segredo123" },
  });
  expect(oldLogin.status()).toBe(401);
  const newLogin = await request.post("/api/v1/auth/login", {
    data: { email, password: "novasenha123" },
  });
  expect(newLogin.status()).toBe(200);
});

test("perfil: dono reseta a casa mantendo login e depois exclui a conta", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Reset Perfil" });
  const acc = await page.request.post("/api/v1/bank-accounts", {
    data: { name: "Conta Perfil", type: "checking", initial_balance_cents: 1000 },
  });
  expect(acc.status()).toBe(201);
  const custom = await page.request.post("/api/v1/categories", {
    data: { name: "Custom Perfil", kind: "expense" },
  });
  expect(custom.status()).toBe(201);
  const thread = await page.request.post("/api/v1/chat/threads", { data: {} });
  expect(thread.status()).toBe(201);

  await page.goto("/mais/perfil");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Resetar conta" }).click();
  await expect(page.getByRole("alertdialog")).toContainText("Resetar conta?");
  await page.getByLabel(/Digite o nome da casa para confirmar/).fill("Casa Reset Perfil");
  await page.getByRole("button", { name: "Resetar conta definitivamente" }).click();
  await expect(page.getByRole("main").getByText(/Conta resetada/)).toBeVisible();
  await expect
    .poll(async () => (await page.request.get("/api/v1/households/export")).status())
    .toBe(200);
  const exp = await page.request.get("/api/v1/households/export");
  const data = (await exp.json()) as {
    household: { name: string };
    members: unknown[];
    categories: { name: string }[];
    bank_accounts: unknown[];
    chat_threads: unknown[];
  };
  expect(data.household.name).toBe("Casa Reset Perfil");
  expect(data.members).toHaveLength(1);
  expect(data.categories).toHaveLength(11);
  expect(data.categories.some((c) => c.name === "Custom Perfil")).toBe(false);
  expect(data.bank_accounts).toHaveLength(0);
  expect(data.chat_threads).toHaveLength(0);
  expect((await page.request.get("/api/v1/me")).status()).toBe(200);

  await page.getByRole("button", { name: "Excluir minha conta" }).click();
  await expect(page.getByRole("alertdialog")).toContainText("Excluir minha conta?");
  await page.getByLabel(/Digite o nome da casa para confirmar/).fill("Casa Reset Perfil");
  await page.getByRole("button", { name: "Excluir conta definitivamente" }).click();
  await expect(page).toHaveURL(/\/entrar$/);
  expect((await page.request.get("/api/v1/me")).status()).toBe(401);
});

test("perfil: membro vê resetar indisponível e pode excluir a própria conta", async ({
  page,
  browser,
}) => {
  await apiRegisterAndHousehold(page, { name: "Dona", household: "Casa Perfil Membro" });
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
      data: { email: uniqueEmail("perfil"), name: "Membro", password: "segredo123" },
    });
    expect(reg.status()).toBe(201);
    const accept = await page2.request.post("/api/v1/invites/accept", { data: { code } });
    expect(accept.status()).toBe(200);

    await page2.goto("/mais/perfil");
    await page2.waitForLoadState("networkidle");
    await expect(page2.getByTestId("profile-data")).toContainText("Membro");
    await expect(page2.getByRole("button", { name: "Resetar conta" })).toBeDisabled();
    await expect(
      page2.getByText("Apenas o dono da casa pode resetar os dados."),
    ).toBeVisible();

    await page2.getByRole("button", { name: "Excluir minha conta" }).click();
    await page2.getByLabel(/Digite o nome da casa para confirmar/).fill("Casa Perfil Membro");
    await page2.getByRole("button", { name: "Excluir conta definitivamente" }).click();
    await expect(page2).toHaveURL(/\/entrar$/);

    const exp = await page.request.get("/api/v1/households/export");
    expect(exp.status()).toBe(200);
    expect(((await exp.json()) as { members: unknown[] }).members).toHaveLength(1);
  } finally {
    await ctx.close();
  }
});
