import fs from "node:fs";
import path from "node:path";
import { test, expect, request as pwRequest } from "@playwright/test";
import { apiAccount, apiCall, apiRegisterAndHousehold, uniqueEmail } from "./helpers";

const fixturePath = path.join(process.cwd(), "e2e", "fixtures", "extrato-sintetico.ofx");

type PreviewEntry = {
  fitid: string;
  description: string;
  kind: string;
  suggestion_source: string;
  suggested_category_id: string | null;
};

type Preview = {
  file: { bank_id: string; period_start: string; period_end: string };
  summary: { total: number; new: number; unmatched_existing: number };
  entries: PreviewEntry[];
};

test("OFX preview route encaminha ao Go e aplica sugestões de categoria da IA", async ({
  page,
  request,
}) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa OFX" });
  const account = await apiAccount(page, "Inter");
  const cats = await apiCall<{ items: { id: string; name: string; kind: string }[] }>(
    page,
    "GET",
    "/categories",
  );
  const catId = (name: string, kind: string) => {
    const found = cats.items.find((c) => c.name === name && c.kind === kind);
    if (!found) throw new Error(`categoria ${name}/${kind} não encontrada`);
    return found.id;
  };

  // Histórico já categorizou a descrição como Lazer; a IA não deve sobrescrever.
  await apiCall(page, "POST", "/transactions", {
    kind: "expense",
    amount_cents: 8500,
    occurred_on: "2026-11-20",
    description: "Compra no debito: Supermercado Baratao",
    category_id: catId("Lazer", "expense"),
    bank_account_id: account.id,
  });

  const res = await page.request.post("/api/import/ofx/preview", {
    multipart: {
      bank_account_id: account.id,
      file: {
        name: "sintetico.ofx",
        mimeType: "application/x-ofx",
        buffer: fs.readFileSync(fixturePath),
      },
    },
  });
  expect(res.status()).toBe(200);
  const preview = (await res.json()) as Preview;
  expect(preview.file.bank_id).toBe("077");
  expect(preview.file.period_start).toBe("2026-12-01");
  expect(preview.file.period_end).toBe("2026-12-15");
  expect(preview.summary.total).toBe(4);
  expect(preview.summary.new).toBe(4);
  expect(preview.summary.unmatched_existing).toBe(0);

  const byFit = new Map(preview.entries.map((e) => [e.fitid, e]));
  expect(byFit.get("SYN001")?.suggested_category_id).toBe(catId("Salário", "income"));
  expect(byFit.get("SYN002")?.suggested_category_id).toBe(catId("Lazer", "expense"));
  expect(byFit.get("SYN002")?.suggestion_source).toBe("history");
  expect(byFit.get("SYN003")?.suggested_category_id).toBe(catId("Transporte", "expense"));
  expect(byFit.get("SYN004")?.suggested_category_id).toBe(catId("Lazer", "expense"));
  expect(byFit.get("SYN003")?.suggestion_source).toBe("ai");

  // Arquivo inválido → 400 validation_error do Go.
  const invalid = await page.request.post("/api/import/ofx/preview", {
    multipart: {
      bank_account_id: account.id,
      file: {
        name: "invalido.ofx",
        mimeType: "application/x-ofx",
        buffer: Buffer.from("não é um arquivo ofx"),
      },
    },
  });
  expect(invalid.status()).toBe(400);
  expect(((await invalid.json()) as { error: { code: string } }).error.code).toBe(
    "validation_error",
  );

  // Sem arquivo → 400.
  const missingFile = await page.request.post("/api/import/ofx/preview", {
    multipart: { bank_account_id: account.id },
  });
  expect(missingFile.status()).toBe(400);

  // Arquivo > 2 MiB → 413.
  const tooBig = await page.request.post("/api/import/ofx/preview", {
    multipart: {
      bank_account_id: account.id,
      file: {
        name: "grande.ofx",
        mimeType: "application/x-ofx",
        buffer: Buffer.alloc(2 * 1024 * 1024 + 10),
      },
    },
  });
  expect(tooBig.status()).toBe(413);
  expect(((await tooBig.json()) as { error: { code: string } }).error.code).toBe(
    "payload_too_large",
  );

  // Sem cookie → 401.
  const noCookie = await request.post("/api/import/ofx/preview", {
    multipart: {
      bank_account_id: account.id,
      file: {
        name: "sintetico.ofx",
        mimeType: "application/x-ofx",
        buffer: fs.readFileSync(fixturePath),
      },
    },
  });
  expect(noCookie.status()).toBe(401);
  expect(((await noCookie.json()) as { error: { code: string } }).error.code).toBe("unauthorized");

  // Sem casa → 403.
  const noHouse = await pwRequest.newContext({ baseURL: "http://localhost:3000" });
  try {
    const reg = await noHouse.post("/api/v1/auth/register", {
      data: { email: uniqueEmail("ofx"), name: "Sem Casa", password: "segredo123" },
    });
    expect(reg.status()).toBe(201);
    const forbidden = await noHouse.post("/api/import/ofx/preview", {
      multipart: {
        bank_account_id: account.id,
        file: {
          name: "sintetico.ofx",
          mimeType: "application/x-ofx",
          buffer: fs.readFileSync(fixturePath),
        },
      },
    });
    expect(forbidden.status()).toBe(403);
    expect(((await forbidden.json()) as { error: { code: string } }).error.code).toBe(
      "household_required",
    );
  } finally {
    await noHouse.dispose();
  }
});
