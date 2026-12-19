import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("agente: limite de mensagens mostra erro amigável na conversa", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Limite" });

  await page.goto("/agente");
  await page.waitForLoadState("networkidle");
  await page.getByRole("button", { name: "Nova conversa" }).click();
  await expect(page).toHaveURL(/\/agente\/[0-9a-f-]{36}$/);
  await page.waitForLoadState("networkidle");
  const threadId = page.url().split("/").pop() ?? "";

  // Consome o limite de 2 chamadas por hora configurado no e2e
  for (const id of ["a1", "a2"]) {
    const res = await page.request.post("/api/chat", {
      data: {
        threadId,
        messages: [
          { id, role: "user", parts: [{ type: "text", text: "Como está minha saúde?" }] },
        ],
      },
    });
    expect(res.status()).toBe(200);
    await res.text();
  }

  await expect
    .poll(async () => {
      const r = await page.request.get("/api/v1/chat/rate-limit?limit=2");
      return ((await r.json()) as { allowed: boolean }).allowed;
    })
    .toBe(false);

  await page.getByPlaceholder("Pergunte sobre suas finanças...").fill("Mais uma pergunta");
  await page.getByRole("button", { name: "Enviar mensagem" }).click();

  const alert = page.getByTestId("agent-error");
  await expect(alert).toBeVisible({ timeout: 10000 });
  await expect(alert).toContainText("Limite de mensagens por hora atingido");
});
