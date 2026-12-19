import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiCategoryId, apiRegisterAndHousehold } from "./helpers";

test("início: ordem saldo → pendências → projeção → saúde → movimentos, chips e CTA do score", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa P2" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  const outros = await apiCategoryId(page, "Outros", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "income", amount_cents: 600000, occurred_on: "2026-11-05",
    description: "Salário nov", category_id: salario, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 150000, occurred_on: "2026-11-10",
    description: "Mercado nov", category_id: mercado, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 5000, occurred_on: "2026-12-10",
    description: "Sem categoria", category_id: outros, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/future-incomes", {
    description: "Freela", amount_cents: 50000, expected_on: "2026-12-25",
    category_id: await apiCategoryId(page, "Outros ganhos", "income"), recurrence: "once",
  });

  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  const hero = page.getByTestId("hero-summary");
  const pendencias = page.getByRole("heading", { name: "Pendências" });
  const projection = page.getByTestId("projection-card");
  const health = page.getByTestId("health-score");
  const movimentos = page.getByRole("heading", { name: "Últimos movimentos", exact: true });
  const heroBox = await hero.boundingBox();
  const pendBox = await pendencias.boundingBox();
  const projBox = await projection.boundingBox();
  const healthBox = await health.boundingBox();
  const movBox = await movimentos.boundingBox();
  expect(heroBox?.y ?? 0).toBeLessThan(pendBox?.y ?? 0);
  expect(pendBox?.y ?? 0).toBeLessThan(projBox?.y ?? 0);
  expect(projBox?.y ?? 0).toBeLessThan(healthBox?.y ?? 0);
  expect(healthBox?.y ?? 0).toBeLessThan(movBox?.y ?? 0);

  const quick = page.getByTestId("quick-actions");
  await expect(quick.getByRole("link", { name: "Importar extrato" })).toBeVisible();
  await expect(quick.getByRole("button", { name: "Nova despesa" })).toHaveCount(0);
  await health.getByRole("link", { name: "Como melhorar" }).click();
  await expect(page).toHaveURL(/\/agente$/);
});

test("movimentos: seletor de mês, busca com debounce, totais, chips, categoria inline e lote", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Mov P2" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const salario = await apiCategoryId(page, "Salário", "income");
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  const outros = await apiCategoryId(page, "Outros", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "income", amount_cents: 50000, occurred_on: "2026-12-05",
    description: "Salário dez", category_id: salario, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 12345, occurred_on: "2026-12-10",
    description: "Padaria Central", category_id: mercado, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 8000, occurred_on: "2026-12-11",
    description: "Mercadinho", category_id: outros, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 7000, occurred_on: "2026-11-10",
    description: "Novembro", category_id: mercado, bank_account_id: acc.id,
  });

  await page.goto("/movimentos");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("dez/2026").first()).toBeVisible();
  const totals = page.getByTestId("movements-list");
  await expect(totals).toContainText("R$ 500,00");
  await expect(totals).toContainText("R$ 203,45");
  await expect(totals).toContainText("R$ 296,55");

  await page.getByRole("button", { name: "Mês anterior" }).click();
  await expect(page.getByText("Novembro")).toBeVisible();
  await page.getByRole("button", { name: "Próximo mês" }).click();
  await expect(page.getByText("Padaria Central")).toBeVisible();

  await page.getByLabel("Buscar").fill("Padaria");
  await expect(page.getByText("Mercadinho")).toHaveCount(0, { timeout: 5000 });
  await expect(page.getByRole("button", { name: /Remover filtro Busca/ })).toBeVisible();
  await page.getByRole("button", { name: /Remover filtro Busca/ }).click();
  await expect(page.getByText("Mercadinho")).toBeVisible();

  // categoria inline no badge "Sem categoria"
  await page.getByRole("button", { name: "Categorizar Mercadinho" }).click();
  await page.getByLabel("Categoria para este movimento").selectOption({ label: "Mercado" });
  await expect(page.getByRole("button", { name: "Categorizar Mercadinho" })).toHaveCount(0);

  // seleção múltipla + categoria em lote
  await page.getByLabel("Selecionar Padaria Central").check();
  await page.getByLabel("Selecionar Salário dez").check();
  const bulk = page.getByLabel("Categoria para os selecionados");
  await expect(bulk).toBeDisabled();
  await page.getByLabel("Selecionar Salário dez").uncheck();
  await bulk.selectOption({ label: "Mercado" });
  await page.getByRole("button", { name: "Aplicar categoria" }).click();
  await expect(page.getByText("1 selecionado")).toHaveCount(0);
});

test("categorias: busca, gasto do mês e arquivar; importar extrato: dropzone e stepper", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Cat P2" });
  const acc = await apiAccount(page, "Nubank", 100000);
  const mercado = await apiCategoryId(page, "Mercado", "expense");
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 4567, occurred_on: "2026-12-10",
    description: "Feira", category_id: mercado, bank_account_id: acc.id,
  });

  await page.goto("/mais/categorias");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Gasto no mês:").first()).toBeVisible();
  await page.getByLabel("Buscar categoria").fill("Mercado");
  await expect(page.getByText("Mercado", { exact: true })).toBeVisible();
  await expect(page.getByText("Transporte", { exact: true })).toHaveCount(0);
  await page.getByRole("button", { name: "Arquivar Mercado" }).click();
  await expect(page.getByText("Mercado", { exact: true })).toHaveCount(0);

  await page.goto("/mais/importar-ofx");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Enviar", { exact: true })).toBeVisible();
  await expect(page.getByText("Revisar", { exact: true })).toBeVisible();
  await expect(page.getByText("Confirmar", { exact: true })).toBeVisible();
  await expect(page.getByText(/Arraste o arquivo \.ofx aqui/)).toBeVisible();
  await page.locator("#ofx-file").setInputFiles({
    name: "extrato.txt",
    mimeType: "text/plain",
    buffer: Buffer.from("não é ofx"),
  });
  await page.getByRole("button", { name: "Analisar extrato" }).click();
  await expect(page.getByTestId("ofx-error")).toContainText("extensão .ofx");
});

test("perfil: mostrar/ocultar senha, força e zona de perigo com confirmação", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Perigo" });
  await page.goto("/mais/perfil");
  await page.waitForLoadState("networkidle");
  const newPassword = page.getByLabel("Nova senha", { exact: true });
  await newPassword.fill("SenhaForte123!");
  await expect(page.getByTestId("password-strength")).toContainText("Forte");
  await expect(newPassword).toHaveAttribute("type", "password");
  await page.getByRole("button", { name: "Mostrar senha" }).nth(1).click();
  await expect(newPassword).toHaveAttribute("type", "text");
  await page.getByRole("button", { name: "Ocultar senha" }).click();
  await expect(newPassword).toHaveAttribute("type", "password");

  await expect(page.getByTestId("danger-zone")).toContainText("Zona de perigo");
  await page.getByRole("button", { name: "Excluir minha conta" }).click();
  const confirmBtn = page.getByRole("button", { name: "Excluir conta definitivamente" });
  await expect(confirmBtn).toBeDisabled();
  await page.getByLabel(/Digite o nome da casa para confirmar/).fill("Casa Perigo");
  await expect(confirmBtn).toBeEnabled();
});

test("novo lançamento: atalho N e último tipo usado; uso do assistente mostra limite por hora", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Atalho" });
  await apiAccount(page, "Nubank", 1000);
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await page.keyboard.press("n");
  await expect(page.getByRole("heading", { name: "O que você quer registrar?" })).toBeVisible();
  await page.getByRole("button", { name: /^Despesa/ }).click();
  await expect(page.getByRole("heading", { name: "Nova despesa" })).toBeVisible();
  await page.keyboard.press("Escape");
  await page.keyboard.press("n");
  await expect(page.getByText(/último usado/)).toBeVisible();

  await page.goto("/mais/uso");
  await page.waitForLoadState("networkidle");
  await expect(page.getByTestId("usage-rate-limit")).toContainText("de 20 mensagens nesta hora");
  await expect(page.getByTestId("usage-admin")).toBeVisible();
});
