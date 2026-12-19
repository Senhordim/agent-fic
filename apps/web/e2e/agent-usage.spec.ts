import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("uso do assistente: link no hub, chamada registrada e custo/tokens visíveis", async ({
  page,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Uso" });

  await page.goto("/mais");
  await page.waitForLoadState("networkidle");
  await page.getByRole("link", { name: /Uso do assistente/ }).click();
  await expect(page).toHaveURL(/\/mais\/uso$/);
  await page.waitForLoadState("networkidle");
  await expect(page.getByTestId("usage-calls")).toHaveText("0");

  const threadRes = await page.request.post("/api/v1/chat/threads", { data: {} });
  expect(threadRes.status()).toBe(201);
  const thread = (await threadRes.json()) as { id: string };
  const chatRes = await page.request.post("/api/chat", {
    data: {
      threadId: thread.id,
      messages: [
        {
          id: "u1",
          role: "user",
          parts: [{ type: "text", text: "Como está minha saúde financeira?" }],
        },
      ],
    },
  });
  expect(chatRes.status()).toBe(200);
  expect(await chatRes.text()).toContain("Sua saúde financeira está equilibrada.");

  await page.reload();
  await page.waitForLoadState("networkidle");
  await expect(page.getByTestId("usage-calls")).toHaveText("1");
  const inputTokens = Number(
    (await page.getByTestId("usage-input-tokens").innerText()).replace(/\D/g, ""),
  );
  const outputTokens = Number(
    (await page.getByTestId("usage-output-tokens").innerText()).replace(/\D/g, ""),
  );
  expect(inputTokens).toBeGreaterThan(0);
  expect(outputTokens).toBeGreaterThan(0);
  await expect(page.getByTestId("usage-cost")).toContainText("US$");
});
