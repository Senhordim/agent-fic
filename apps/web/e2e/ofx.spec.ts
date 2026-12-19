import path from "node:path";
import { test, expect } from "@playwright/test";
import { apiAccount, apiCall, apiRegisterAndHousehold } from "./helpers";

const fixturePath = path.join(process.cwd(), "e2e", "fixtures", "extrato-sintetico.ofx");

type CategoryMap = { items: { id: string; name: string; kind: string }[] };
type MovementMap = {
  items: {
    id: string;
    description: string;
    kind: string;
    amount_cents: number;
    category: { id: string; name: string } | null;
  }[];
};

test("OFX: analisa, sugere categorias, concilia ausentes, grava e não duplica ao reimportar", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa OFX UI" });
  const acc = await apiAccount(page, "Inter");
  const cats = await apiCall<CategoryMap>(page, "GET", "/categories");
  const catId = (name: string, kind: string) => {
    const found = cats.items.find((c) => c.name === name && c.kind === kind);
    if (!found) throw new Error(`categoria ${name}/${kind} não encontrada`);
    return found.id;
  };
  const salario = catId("Salário", "income");
  const mercado = catId("Mercado", "expense");
  const transporte = catId("Transporte", "expense");
  const lazer = catId("Lazer", "expense");
  const saude = catId("Saúde", "expense");

  // Existente que casa por valor/data/descrição com SYN002 (não pode duplicar).
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 8500, occurred_on: "2026-12-05",
    description: "Supermercado Baratao", category_id: mercado, bank_account_id: acc.id,
  });
  // Ausentes no extrato: um para excluir, outro para ignorar.
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 1234, occurred_on: "2026-12-07",
    description: "Farmácia", category_id: saude, bank_account_id: acc.id,
  });
  await apiCall(page, "POST", "/transactions", {
    kind: "expense", amount_cents: 2000, occurred_on: "2026-12-08",
    description: "Lanche", category_id: lazer, bank_account_id: acc.id,
  });

  await page.goto("/mais");
  await page.waitForLoadState("networkidle");
  await page.getByRole("link", { name: /Importar extrato/ }).click();
  await expect(page).toHaveURL(/\/mais\/importar-ofx$/);
  await page.waitForLoadState("networkidle");

  await page.getByLabel("Conta bancária").selectOption(acc.id);
  await page.locator("#ofx-file").setInputFiles(fixturePath);
  await page.getByRole("button", { name: "Analisar extrato" }).click();

  const preview = page.getByTestId("ofx-preview");
  await expect(preview).toBeVisible();
  await expect(page.getByTestId("ofx-new-row")).toHaveCount(3);
  await expect(page.getByLabel("Categoria de Pix enviado: Uber do Brasil")).toHaveValue(
    transporte,
  );
  await expect(page.getByLabel("Categoria de Pix recebido: Salario ACME")).toHaveValue(
    salario,
  );

  const existingSection = page.getByTestId("ofx-existing-entries");
  await expect(existingSection).toContainText("Supermercado Baratao");
  await expect(existingSection).toContainText("Conciliado com lançamento existente");
  await expect(page.getByTestId("ofx-unmatched-row")).toHaveCount(2);

  await page.getByLabel("Descrição de Pix enviado: Cine Palato").fill("Cinema Palato");
  await page.getByRole("radio", { name: "Excluir Farmácia" }).check();
  await page.getByRole("radio", { name: "Ignorar Lanche" }).check();
  await page.getByRole("button", { name: /Confirmar importação/ }).click();

  await expect(page.getByTestId("ofx-result")).toBeVisible();
  await expect(page.getByTestId("ofx-result-imported")).toHaveText("3");

  const movements = await apiCall<MovementMap>(
    page,
    "GET",
    `/movements?bank_account_id=${acc.id}&limit=100`,
  );
  const byDesc = new Map(movements.items.map((m) => [m.description, m]));
  expect(movements.items.filter((m) => m.description === "Supermercado Baratao")).toHaveLength(1);
  expect(byDesc.get("Pix recebido: Salario ACME")?.kind).toBe("income");
  expect(byDesc.get("Pix recebido: Salario ACME")?.category?.id).toBe(salario);
  expect(byDesc.get("Pix enviado: Uber do Brasil")?.category?.id).toBe(transporte);
  expect(byDesc.get("Cinema Palato")?.category?.id).toBe(lazer);
  expect(byDesc.has("Farmácia")).toBe(false);
  expect(byDesc.has("Lanche")).toBe(true);

  // Reimportar o mesmo arquivo não duplica nem reapresenta o ignorado.
  const beforeCount = movements.items.length;
  await page.getByRole("button", { name: "Importar outro extrato" }).click();
  await page.getByLabel("Conta bancária").selectOption(acc.id);
  await page.locator("#ofx-file").setInputFiles(fixturePath);
  await page.getByRole("button", { name: "Analisar extrato" }).click();
  await expect(page.getByTestId("ofx-preview")).toBeVisible();
  await expect(page.getByTestId("ofx-new-row")).toHaveCount(0);
  await expect(page.getByTestId("ofx-existing-entries")).toContainText("Já importado");
  await expect(page.getByTestId("ofx-existing-entries").locator("li")).toHaveCount(4);
  await expect(page.getByTestId("ofx-unmatched-row")).toHaveCount(0);

  const afterMovements = await apiCall<MovementMap>(
    page,
    "GET",
    `/movements?bank_account_id=${acc.id}&limit=100`,
  );
  expect(afterMovements.items.length).toBe(beforeCount);
});

test("OFX: sem conta mostra orientação e arquivo inválido mostra erro", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa OFX Erro" });
  await page.goto("/mais/importar-ofx");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Nenhuma conta bancária ativa.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Cadastre uma conta" })).toHaveAttribute(
    "href",
    "/mais/contas",
  );

  const acc = await apiAccount(page, "Inter");
  await page.reload();
  await page.waitForLoadState("networkidle");
  await page.getByLabel("Conta bancária").selectOption(acc.id);
  await page.locator("#ofx-file").setInputFiles({
    name: "invalido.ofx",
    mimeType: "application/x-ofx",
    buffer: Buffer.from("não é um extrato ofx"),
  });
  await page.getByRole("button", { name: "Analisar extrato" }).click();
  const error = page.getByTestId("ofx-error");
  await expect(error).toBeVisible();
  await expect(error).toContainText(/OFX/i);
  await expect(page.getByTestId("ofx-preview")).toHaveCount(0);
});
