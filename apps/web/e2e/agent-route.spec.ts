import { test, expect, request as pwRequest } from "@playwright/test";
import { apiRegisterAndHousehold, uniqueEmail } from "./helpers";

test("POST /api/chat usa ferramenta, persiste mensagens e uso e aplica rate limit", async ({
  page,
  request,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa Agente" });
  const createThread = await page.request.post("/api/v1/chat/threads", { data: {} });
  expect(createThread.status()).toBe(201);
  const thread = (await createThread.json()) as { id: string };

  const userMsg = {
    id: "m1",
    role: "user",
    parts: [{ type: "text", text: "Como está minha saúde financeira?" }],
  };
  const res1 = await page.request.post("/api/chat", {
    data: { threadId: thread.id, messages: [userMsg] },
  });
  expect(res1.status()).toBe(200);
  const body1 = await res1.text();
  expect(body1).toContain("saude_financeira");
  expect(body1).toContain("Sua saúde financeira está equilibrada.");

  const detailRes = await page.request.get(`/api/v1/chat/threads/${thread.id}`);
  expect(detailRes.status()).toBe(200);
  const detail = (await detailRes.json()) as {
    thread: { title: string };
    messages: { id: string; role: string; parts: unknown[] }[];
  };
  expect(detail.thread.title).toBe("Como está minha saúde financeira?");
  expect(detail.messages).toHaveLength(2);
  expect(detail.messages[1].role).toBe("assistant");
  expect(JSON.stringify(detail.messages[1].parts)).toContain("saude_financeira");
  expect(JSON.stringify(detail.messages[1].parts)).toContain(
    "Sua saúde financeira está equilibrada.",
  );

  await expect
    .poll(async () => {
      const r = await page.request.get("/api/v1/llm-usage/summary");
      const usage = (await r.json()) as {
        calls: number;
        input_tokens: number;
        output_tokens: number;
      };
      return usage;
    })
    .toMatchObject({ calls: 1 });
  const usageRes = await page.request.get("/api/v1/llm-usage/summary");
  const usage = (await usageRes.json()) as {
    calls: number;
    input_tokens: number;
    output_tokens: number;
  };
  expect(usage.input_tokens).toBeGreaterThan(0);
  expect(usage.output_tokens).toBeGreaterThan(0);

  const history = detail.messages.map((m) => ({ id: m.id, role: m.role, parts: m.parts }));
  const res2 = await page.request.post("/api/chat", {
    data: {
      threadId: thread.id,
      messages: [
        ...history,
        { id: "m3", role: "user", parts: [{ type: "text", text: "E agora?" }] },
      ],
    },
  });
  expect(res2.status()).toBe(200);
  expect(await res2.text()).toContain("Sua saúde financeira está equilibrada.");
  await expect
    .poll(async () => {
      const r = await page.request.get("/api/v1/llm-usage/summary");
      return ((await r.json()) as { calls: number }).calls;
    })
    .toBe(2);

  // Thread de outra casa → 404
  const other = await pwRequest.newContext({ baseURL: "http://localhost:3000" });
  try {
    const email = uniqueEmail("outro");
    const reg = await other.post("/api/v1/auth/register", {
      data: { email, name: "Bia", password: "segredo123" },
    });
    expect(reg.status()).toBe(201);
    const hh = await other.post("/api/v1/households", { data: { name: "Casa B" } });
    expect(hh.status()).toBe(201);
    const forbidden = await other.post("/api/chat", {
      data: { threadId: thread.id, messages: [userMsg] },
    });
    expect(forbidden.status()).toBe(404);
    expect((await forbidden.json()).error.code).toBe("not_found");
  } finally {
    await other.dispose();
  }

  // Sem cookie → 401
  const noCookie = await request.post("/api/chat", {
    data: { threadId: thread.id, messages: [userMsg] },
  });
  expect(noCookie.status()).toBe(401);
  expect((await noCookie.json()).error.code).toBe("unauthorized");

  // Terceira chamada na mesma hora → 429 (CHAT_RATE_LIMIT_PER_HOUR=2 no e2e)
  const res3 = await page.request.post("/api/chat", {
    data: {
      threadId: thread.id,
      messages: [
        ...history,
        { id: "m4", role: "user", parts: [{ type: "text", text: "Mais uma?" }] },
      ],
    },
  });
  expect(res3.status()).toBe(429);
  const err3 = (await res3.json()) as { error: { code: string; message: string } };
  expect(err3.error.code).toBe("rate_limited");
  expect(err3.error.message).toContain("Limite de mensagens por hora");
});
