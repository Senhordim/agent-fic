import { afterEach, describe, expect, it, vi } from "vitest";
import { browserApi } from "./api";

const originalFetch = global.fetch;

afterEach(() => {
  global.fetch = originalFetch;
  vi.restoreAllMocks();
});

describe("browserApi idempotência", () => {
  it("envia Idempotency-Key estável em retry após falha de rede", async () => {
    const headersSeen: string[] = [];
    const mock = vi
      .fn()
      .mockRejectedValueOnce(new TypeError("network down"))
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ id: "tx-1" }), {
          status: 201,
          headers: { "content-type": "application/json" },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ id: "tx-2" }), {
          status: 201,
          headers: { "content-type": "application/json" },
        }),
      );
    global.fetch = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      const headers = new Headers(init?.headers);
      const key = headers.get("idempotency-key");
      if (key) headersSeen.push(key);
      return mock();
    }) as typeof fetch;

    const body = JSON.stringify({ amount_cents: 12345, description: "Retry idem" });
    await expect(browserApi("/v1/transactions", { method: "POST", body })).rejects.toThrow();
    await browserApi("/v1/transactions", { method: "POST", body });
    await browserApi("/v1/transactions", { method: "POST", body });

    expect(headersSeen).toHaveLength(3);
    expect(headersSeen[0]).toBeTruthy();
    expect(headersSeen[1]).toBe(headersSeen[0]);
    expect(headersSeen[2]).not.toBe(headersSeen[0]);
  });

  it("silent suprime toasts de sucesso e erro", async () => {
    const events: Event[] = [];
    const listener = (event: Event) => events.push(event);
    window.addEventListener("app:toast", listener);
    const mock = vi
      .fn()
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ id: "t1" }), {
          status: 201,
          headers: { "content-type": "application/json" },
        }),
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ error: { message: "falhou" } }), {
          status: 500,
          headers: { "content-type": "application/json" },
        }),
      );
    global.fetch = vi.fn(async () => mock()) as typeof fetch;

    await browserApi("/v1/chat/threads", { method: "POST", body: "{}" }, { silent: true });
    await expect(
      browserApi("/v1/chat/threads", { method: "POST", body: "{}" }, { silent: true }),
    ).rejects.toThrow();
    window.removeEventListener("app:toast", listener);
    expect(events).toHaveLength(0);
  });

  it("não envia Idempotency-Key em POST não suportado nem em GET", async () => {
    const seen: (string | null)[] = [];
    global.fetch = vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
      const headers = new Headers(init?.headers);
      seen.push(headers.get("idempotency-key"));
      return new Response(JSON.stringify({ ok: true }), {
        status: 200,
        headers: { "content-type": "application/json" },
      });
    }) as typeof fetch;

    await browserApi("/v1/categories/abc", { method: "POST", body: JSON.stringify({}) });
    await browserApi("/v1/transactions");
    expect(seen).toEqual([null, null]);
  });
});
