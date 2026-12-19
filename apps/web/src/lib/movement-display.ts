import { todayISO } from "./format";

const SMALL_WORDS = new Set(["de", "da", "do", "das", "dos", "e", "del", "di", "du", "em"]);

function stripAccents(s: string): string {
  return s.normalize("NFD").replace(/[\u0300-\u036f]/g, "");
}

function titleCaseWords(input: string): string {
  return input
    .trim()
    .split(/\s+/)
    .filter(Boolean)
    .map((word, index) => {
      const lower = word.toLocaleLowerCase("pt-BR");
      if (index > 0 && SMALL_WORDS.has(lower)) return lower;
      return lower.charAt(0).toLocaleUpperCase("pt-BR") + lower.slice(1);
    })
    .join(" ");
}

function stripQuotes(value: string): string {
  const v = value.trim();
  if (
    (v.startsWith('"') && v.endsWith('"')) ||
    (v.startsWith("“") && v.endsWith("”")) ||
    (v.startsWith("'") && v.endsWith("'"))
  ) {
    return v.slice(1, -1).trim();
  }
  return v;
}

export type ParsedMovementDescription = {
  title: string;
  subtitle?: string;
};

/**
 * Limpa descrições de extratos bancários para exibição:
 * - Pix enviado: "Cp :08561701-Lucas divino de sousa" → título "Lucas Divino de Sousa", subtítulo "Pix enviado"
 * - Compra no debito: "No estabelecimento MP *SRBATATAS" → título "Srbatatas", subtítulo "Débito · Mercado Pago"
 * A descrição original permanece salva no movimento e é exibida no detalhe.
 */
export function parseMovementDescription(raw: string): ParsedMovementDescription {
  const original = raw.trim();
  if (!original) return { title: raw };

  const match = original.match(/^([^:]+):\s*(.*)$/);
  if (!match) return { title: original };

  const rawPrefix = match[1].trim();
  const rest = match[2].trim();
  const body = stripQuotes(rest);
  const normPrefix = stripAccents(rawPrefix.toLowerCase());
  const isKnownPrefix = /^(pix|compra|transfer|ted|doc|boleto|saque|deposito)/.test(
    normPrefix,
  );
  if (!isKnownPrefix && !/^["“']/.test(rest)) {
    return { title: original };
  }

  if (/^(pix|transfer|ted|doc)/.test(normPrefix)) {
    const cleaned = body
      .replace(/^(?:cp|cnpj|conta|ag(?:encia)?)\s*:?\s*[\d./-]+\s*[-–]?\s*/i, "")
      .replace(/\s*[-–]\s*$/, "")
      .trim();
    const title = titleCaseWords(cleaned || body) || original;
    const subtitle = normPrefix.startsWith("pix")
      ? normPrefix.startsWith("pix enviado")
        ? "Pix enviado"
        : normPrefix.startsWith("pix recebido")
          ? "Pix recebido"
          : "Pix"
      : titleCaseWords(rawPrefix);
    return { title, subtitle };
  }

  if (normPrefix.startsWith("compra")) {
    const payment = /credito/.test(normPrefix) ? "Crédito" : "Débito";
    let merchant = body.replace(/^(?:no\s+)?estabelecimento\s*:?\s*/i, "").trim();
    let brand: string | undefined;
    const mp = merchant.match(/^MP\s*\*?\s*(.+)$/i);
    if (mp) {
      brand = "Mercado Pago";
      merchant = mp[1];
    }
    merchant = merchant.replace(/^[*\s]+|[*\s]+$/g, "");
    const title = titleCaseWords(merchant || body) || original;
    const subtitle = brand ? `${payment} · ${brand}` : payment;
    return { title, subtitle };
  }

  const looksLikeQuotedBankEntry = /^["“']/.test(rest);
  if (looksLikeQuotedBankEntry || isKnownPrefix) {
    const title = titleCaseWords(body) || original;
    const subtitle = rawPrefix.charAt(0).toLocaleUpperCase("pt-BR") + rawPrefix.slice(1);
    return { title, subtitle };
  }

  return { title: original };
}

function shiftISODate(iso: string, deltaDays: number): string {
  const [y, m, d] = iso.slice(0, 10).split("-").map(Number);
  const date = new Date(Date.UTC(y, (m ?? 1) - 1, (d ?? 1) + deltaDays));
  return date.toISOString().slice(0, 10);
}

export function dayGroupLabel(iso: string, today = todayISO()): string {
  const day = iso.slice(0, 10);
  if (day === today) return "Hoje";
  if (day === shiftISODate(today, -1)) return "Ontem";
  const [, m, d] = day.split("-");
  return `${d}/${m}`;
}

export function groupMovementsByDay<T extends { occurred_on: string }>(
  items: T[],
  today = todayISO(),
): { date: string; label: string; items: T[] }[] {
  const groups: { date: string; label: string; items: T[] }[] = [];
  for (const item of items) {
    const date = item.occurred_on.slice(0, 10);
    const last = groups[groups.length - 1];
    if (last && last.date === date) {
      last.items.push(item);
    } else {
      groups.push({ date, label: dayGroupLabel(date, today), items: [item] });
    }
  }
  return groups;
}

/** Chave normalizada do favorecido, alinhada com finance.CounterpartyKey no Go. */
export function counterpartyKey(raw: string): string {
  return stripAccents(parseMovementDescription(raw).title.toLowerCase())
    .replace(/[^a-z0-9]+/g, " ")
    .trim();
}
