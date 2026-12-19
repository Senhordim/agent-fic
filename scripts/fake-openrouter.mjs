#!/usr/bin/env node
// Fake OpenRouter para testes locais/CI (OpenAI-compatible SSE).
// Primeira rodada: pede a ferramenta saude_financeira. Depois que há resultado
// de ferramenta no histórico, responde em texto.
import http from "node:http";

const PORT = Number(process.env.FAKE_OPENROUTER_PORT ?? 4010);
const MODEL = process.env.OPENROUTER_MODEL ?? "fake/model";

function sendJson(res, status, body) {
  const data = JSON.stringify(body);
  res.writeHead(status, {
    "content-type": "application/json",
    "content-length": Buffer.byteLength(data),
  });
  res.end(data);
}

function chunk(id, choices, usage) {
  return {
    id,
    object: "chat.completion.chunk",
    created: Math.floor(Date.now() / 1000),
    model: MODEL,
    choices,
    ...(usage ? { usage } : {}),
  };
}

function sse(res, events) {
  res.writeHead(200, {
    "content-type": "text/event-stream; charset=utf-8",
    "cache-control": "no-cache",
    connection: "keep-alive",
  });
  for (const ev of events) {
    res.write(`data: ${JSON.stringify(ev)}\n\n`);
  }
  res.write("data: [DONE]\n\n");
  res.end();
}

function readBody(req) {
  return new Promise((resolve) => {
    let raw = "";
    req.on("data", (c) => {
      raw += c;
    });
    req.on("end", () => {
      try {
        resolve(JSON.parse(raw || "{}"));
      } catch {
        resolve({});
      }
    });
  });
}


function findOFXPayload(messages) {
  for (const m of messages) {
    const content =
      typeof m?.content === "string"
        ? m.content
        : Array.isArray(m?.content)
          ? m.content.map((p) => (typeof p === "string" ? p : p?.text || "")).join("")
          : "";
    for (const marker of ["OFX_CATEGORIZE", "MOVES_CATEGORIZE"]) {
      const idx = content.indexOf(marker);
      if (idx >= 0) {
        const rest = content.slice(idx + marker.length).trim();
        try {
          return JSON.parse(rest);
        } catch {
          return null;
        }
      }
    }
  }
  return null;
}

function ofxSuggestions(payload) {
  const cats = Array.isArray(payload?.categories) ? payload.categories : [];
  const entries = Array.isArray(payload?.entries) ? payload.entries : [];
  const norm = (s) =>
    String(s || "")
      .normalize("NFD")
      .replace(/[\u0300-\u036f]/g, "")
      .toLowerCase();
  const rules = [
    [/supermercado|mercado|secos|hortifruti/, "Mercado"],
    [/uber|99|transporte|posto|combust/, "Transporte"],
    [/cine|cinema|restaurante|palato|lanche|ifood/, "Lazer"],
    [/salario|folha|pagamento/, "Salário"],
  ];
  const suggestions = [];
  for (const e of entries) {
    const desc = norm(e.description);
    let cat = null;
    for (const [re, name] of rules) {
      if (re.test(desc)) {
        cat = cats.find((c) => c.kind === e.kind && norm(c.name) === norm(name));
        if (cat) break;
      }
    }
    if (!cat) cat = cats.find((c) => c.kind === e.kind);
    if (cat) suggestions.push({ fitid: e.fitid, category_id: cat.id });
  }
  return { suggestions };
}

const server = http.createServer(async (req, res) => {
  const url = new URL(req.url ?? "/", "http://127.0.0.1");

  if (req.method === "GET" && (url.pathname === "/healthz" || url.pathname === "/v1/models")) {
    if (url.pathname === "/healthz") {
      sendJson(res, 200, { ok: true });
    } else {
      sendJson(res, 200, { data: [] });
    }
    return;
  }

  if (req.method === "POST" && /\/chat\/completions$/.test(url.pathname)) {
    const body = await readBody(req);
    const messages = Array.isArray(body.messages) ? body.messages : [];
    if (JSON.stringify(messages).includes("TEST_SLOW_STREAM")) {
      await new Promise((resolve) => setTimeout(resolve, 600));
    }
    const ofxPayload = findOFXPayload(messages);
    const hasToolResult = messages.some((m) => m && m.role === "tool");
    const id = `chatcmpl-fake-${Date.now()}`;
    const usage = {
      prompt_tokens: 12,
      completion_tokens: 8,
      total_tokens: 20,
      cost: 0.0001,
      cost_details: { upstream_inference_cost: 0.00008 },
    };

    if (ofxPayload) {
      const content = JSON.stringify(ofxSuggestions(ofxPayload));
      if (!body.stream) {
        sendJson(res, 200, {
          id,
          object: "chat.completion",
          created: Math.floor(Date.now() / 1000),
          model: MODEL,
          choices: [{ index: 0, message: { role: "assistant", content }, finish_reason: "stop" }],
          usage,
        });
        return;
      }
      sse(res, [
        chunk(id, [{ index: 0, delta: { role: "assistant", content }, finish_reason: null }]),
        chunk(id, [{ index: 0, delta: {}, finish_reason: "stop" }]),
        chunk(id, [], usage),
      ]);
      return;
    }

    if (!body.stream) {
      const message = hasToolResult
        ? { role: "assistant", content: "Sua saúde financeira está equilibrada." }
        : {
            role: "assistant",
            content: null,
            tool_calls: [
              {
                id: `call_${Date.now()}`,
                type: "function",
                function: { name: "saude_financeira", arguments: "{}" },
              },
            ],
          };
      sendJson(res, 200, {
        id,
        object: "chat.completion",
        created: Math.floor(Date.now() / 1000),
        model: MODEL,
        choices: [
          {
            index: 0,
            message,
            finish_reason: hasToolResult ? "stop" : "tool_calls",
          },
        ],
        usage,
      });
      return;
    }

    if (hasToolResult) {
      const text = "Sua saúde financeira está equilibrada.";
      sse(res, [
        chunk(id, [
          {
            index: 0,
            delta: { role: "assistant", content: text },
            finish_reason: null,
          },
        ]),
        chunk(id, [{ index: 0, delta: {}, finish_reason: "stop" }]),
        chunk(id, [], usage),
      ]);
      return;
    }

    sse(res, [
      chunk(id, [
        {
          index: 0,
          delta: {
            role: "assistant",
            tool_calls: [
              {
                index: 0,
                id: `call_${Date.now()}`,
                type: "function",
                function: { name: "saude_financeira", arguments: "{}" },
              },
            ],
          },
          finish_reason: null,
        },
      ]),
      chunk(id, [{ index: 0, delta: {}, finish_reason: "tool_calls" }]),
      chunk(id, [], usage),
    ]);
    return;
  }

  sendJson(res, 404, { error: { message: "not found", type: "invalid_request_error" } });
});

server.listen(PORT, "127.0.0.1", () => {
  console.log(`fake-openrouter em http://127.0.0.1:${PORT}`);
});
