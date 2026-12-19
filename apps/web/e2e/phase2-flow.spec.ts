import { test, expect } from "@playwright/test";
import { uniqueEmail } from "./helpers";

test("fluxo completo da Fase 2 no mobile (somente UI)", async ({ page }) => {
  test.setTimeout(90_000);
  const email = uniqueEmail("fluxo");

  // 1. Cadastro → casa
  await page.goto("/criar-conta");
  await page.waitForLoadState("networkidle");
  await page.getByLabel("Nome").fill("Ana");
  await page.getByLabel("E-mail").fill(email);
  await page.getByLabel("Senha").fill("segredo123");
  await page.getByRole("checkbox", { name: /Li e aceito a Política de Privacidade/ }).check();
  await page.getByRole("button", { name: "Criar conta" }).click();
  await expect(page).toHaveURL(/\/onboarding$/);
  await page.getByLabel("Nome da casa").fill("Casa Fluxo");
  await page.getByRole("button", { name: "Criar minha casa" }).click();
  await expect(page).toHaveURL(/\/inicio$/);

  // 2. Conta bancária
  await page.goto("/mais/contas");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Nova conta" }).click();
  await page.getByLabel("Nome").fill("Nubank");
  await page.getByLabel("Tipo").selectOption("checking");
  await page.getByLabel("Saldo inicial").fill("1000,00");
  await page.getByRole("button", { name: "Salvar conta" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Nubank", { exact: true })).toBeVisible();

  // 3. Cartão de crédito
  await page.goto("/mais/cartoes");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Novo cartão" }).click();
  await page.getByLabel("Nome").fill("Cartão Fluxo");
  await page.getByLabel("Limite").fill("5000,00");
  await page.getByLabel("Dia de fechamento").fill("10");
  await page.getByLabel("Dia de vencimento").fill("20");
  await page.getByRole("button", { name: "Salvar cartão" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Cartão Fluxo", { exact: true })).toBeVisible();

  // 4. Receita pelo FAB
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Adicionar" }).click();
  await page.getByRole("button", { name: "Receita Entrada em conta" }).click();
  await page.getByLabel("Valor").fill("1000,00");
  await page.getByLabel("Descrição").fill("Salário fluxo");
  await page.getByLabel("Categoria").selectOption({ label: "Salário" });
  await page.getByLabel("Conta").selectOption({ label: "Nubank" });
  await page.getByRole("button", { name: "Salvar receita" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByTestId("balance-total")).toContainText(/2\.000,00/);

  // 5. Compra parcelada no cartão pelo FAB
  await page.getByRole("button", { name: "Adicionar" }).click();
  await page.getByRole("button", { name: "Compra no cartão" }).click();
  await page.getByLabel("Cartão", { exact: true }).selectOption({ label: "Cartão Fluxo" });
  await page.getByLabel("Descrição").fill("Notebook");
  await page.getByLabel("Valor total").fill("300,00");
  await page.getByLabel("Parcelas").fill("3");
  await page.getByLabel("Categoria").selectOption({ label: "Mercado" });
  await page.getByRole("button", { name: "Salvar compra" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);

  // 6. Movimentos mostra os dois lançamentos
  await page.goto("/movimentos");
  await page.waitForLoadState("networkidle");
  await expect(page.getByText("Salário fluxo")).toBeVisible();
  await expect(page.getByText("Notebook")).toBeVisible();

  // 7. Paga a 1ª parcela da fatura (100,00) no detalhe do cartão
  await page.goto("/mais/cartoes");
  await page.waitForLoadState("networkidle");
  await page.getByRole("link", { name: /Cartão Fluxo/ }).click();
  await expect(page.getByRole("heading", { name: "Cartão Fluxo" })).toBeVisible();
  await expect(page.getByText("1/3 · Mercado").first()).toBeVisible();
  await page.getByRole("button", { name: "Pagar fatura" }).first().click();
  await expect(page.getByLabel("Valor")).toHaveValue("100,00");
  await page.getByLabel("Conta").selectOption({ label: "Nubank" });
  await page.getByRole("button", { name: "Confirmar pagamento" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByText("Paga", { exact: true })).toBeVisible();

  // 8. Entrada futura recebida (500,00)
  await page.goto("/mais/entradas-futuras");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Nova entrada futura" }).click();
  await page.getByLabel("Descrição").fill("Freela");
  await page.getByLabel("Valor").fill("500,00");
  await page.getByLabel("Categoria").selectOption({ label: "Outros ganhos" });
  await page.getByRole("button", { name: "Salvar entrada futura" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.getByRole("button", { name: "Receber", exact: true }).click();
  await page.getByLabel("Conta").selectOption({ label: "Nubank" });
  await page.getByRole("button", { name: "Confirmar recebimento" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);

  // 9. Dívida declarada (1000,00) com pagamento de 400,00
  await page.goto("/mais/dividas");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Nova dívida" }).click();
  await page.getByLabel("Nome").fill("Empréstimo");
  await page.getByLabel("Saldo devedor").fill("1000,00");
  await page.getByRole("button", { name: "Salvar dívida" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.getByRole("link", { name: /Empréstimo/ }).click();
  await page.getByRole("button", { name: "Registrar pagamento" }).click();
  await page.getByLabel("Valor").fill("400,00");
  await page.getByLabel("Conta").selectOption({ label: "Nubank" });
  await page.getByRole("button", { name: "Confirmar pagamento" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(page.getByTestId("debt-balance")).toContainText(/600,00/);

  // 10. Início: saldo 2000,00; faturas 200,00; dívidas 600,00; resumo do mês 1500 - 700
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  await expect(page.getByTestId("balance-total")).toContainText(/2\.000,00/);
  await expect(page.getByText(/200,00/).first()).toBeVisible();
  await expect(page.getByText(/600,00/).first()).toBeVisible();
  await expect(page.getByText(/1\.500,00/).first()).toBeVisible();
  await expect(page.getByText(/700,00/).first()).toBeVisible();
});
