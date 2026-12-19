import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("mutações em /api rejeitam origem cruzada e aceitam same-origin", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Segura" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");
  const origin = new URL(page.url()).origin;

  const evil = await page.request.post("/api/v1/chat/threads", {
    data: {},
    headers: { Origin: "https://evil.example", "Sec-Fetch-Site": "cross-site" },
  });
  expect(evil.status()).toBe(403);
  expect(((await evil.json()) as { error: { code: string } }).error.code).toBe("forbidden");

  const crossSite = await page.request.post("/api/v1/chat/threads", {
    data: {},
    headers: { "Sec-Fetch-Site": "cross-site" },
  });
  expect(crossSite.status()).toBe(403);

  const sameOrigin = await page.request.post("/api/v1/chat/threads", {
    data: {},
    headers: { Origin: origin, "Sec-Fetch-Site": "same-origin" },
  });
  expect(sameOrigin.status()).toBe(201);
  const thread = (await sameOrigin.json()) as { id: string };

  // GET não é bloqueado pela guarda de mutações.
  const getEvil = await page.request.get("/api/v1/chat/threads", {
    headers: { Origin: "https://evil.example" },
  });
  expect(getEvil.status()).toBe(200);

  // /api/chat também é protegido antes de chegar ao route handler.
  const chatMessage = {
    threadId: thread.id,
    messages: [{ id: "m1", role: "user", parts: [{ type: "text", text: "Oi" }] }],
  };
  const chatEvil = await page.request.post("/api/chat", {
    data: chatMessage,
    headers: { Origin: "https://evil.example", "Sec-Fetch-Site": "cross-site" },
  });
  expect(chatEvil.status()).toBe(403);
  expect(((await chatEvil.json()) as { error: { code: string } }).error.code).toBe("forbidden");

  const chatOk = await page.request.post("/api/chat", {
    data: chatMessage,
    headers: { Origin: origin, "Sec-Fetch-Site": "same-origin" },
  });
  expect(chatOk.status()).toBe(200);
  expect(await chatOk.text()).toContain("Sua saúde financeira está equilibrada.");
});
