const brl = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });

/** Formata centavos em BRL: formatBRL(123456) → "R$ 1.234,56". */
export function formatBRL(cents: number): string {
  return brl.format(cents / 100);
}

/** Formata número decimal em pt-BR: formatNumber(0.2) → "0,2". */
export function formatNumber(value: number, digits = 1): string {
  return new Intl.NumberFormat("pt-BR", {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format(value);
}

/** Formata percentual em pt-BR: formatPercent(12.5) → "12,5%". */
export function formatPercent(value: number, digits = 1): string {
  return `${formatNumber(value, digits)}%`;
}

/** Data/hora ISO → "dd/mm/aaaa, hh:mm" em America/Sao_Paulo. */
export function formatDateTimeBR(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat("pt-BR", {
    timeZone: "America/Sao_Paulo",
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(d);
}

/** Data civil YYYY-MM-DD → dd/mm/aaaa. */
export function formatDateBR(iso: string): string {
  const [y, m, d] = iso.slice(0, 10).split("-");
  if (!y || !m || !d) return iso;
  return `${d}/${m}/${y}`;
}

const MONTHS_SHORT = ["jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"];

/** Data civil YYYY-MM-DD → "18 dez". */
export function formatDateShort(iso: string): string {
  const [, m, d] = iso.slice(0, 10).split("-");
  const idx = Number(m) - 1;
  return `${d} ${MONTHS_SHORT[idx] ?? m}`;
}

/** Data civil de hoje em America/Sao_Paulo (YYYY-MM-DD). */
export function todayISO(): string {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: "America/Sao_Paulo",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(new Date());
  const get = (type: string) => parts.find((p) => p.type === type)?.value ?? "";
  return `${get("year")}-${get("month")}-${get("day")}`;
}

/**
 * Converte um valor digitado em reais para centavos inteiros.
 * Aceita "1.234,56", "1234,56", "1234.56", "1234", "-50,00".
 * Retorna null para entrada vazia/inválida.
 */
export function parseBRLToCents(input: string): number | null {
  let s = input.trim().replace(/R\$/gi, "").replace(/\s/g, "");
  if (!s) return null;
  let negative = false;
  if (s.startsWith("-")) {
    negative = true;
    s = s.slice(1);
  }
  if (!/^[0-9.,]+$/.test(s)) return null;

  let intPart: string;
  let fracPart = "";
  if (s.includes(",")) {
    const i = s.lastIndexOf(",");
    if (s.indexOf(",") !== i) return null; // mais de uma vírgula
    intPart = s.slice(0, i).replace(/\./g, "");
    fracPart = s.slice(i + 1);
    if (fracPart.includes(".")) return null;
  } else {
    const parts = s.split(".");
    if (parts.length > 1 && parts[parts.length - 1].length <= 2) {
      fracPart = parts.pop() as string;
      intPart = parts.join("");
    } else {
      intPart = parts.join("");
    }
  }
  if (intPart === "") intPart = "0";
  if (!/^\d+$/.test(intPart)) return null;
  if (fracPart !== "" && !/^\d{1,2}$/.test(fracPart)) return null;
  const cents = parseInt(intPart, 10) * 100 + parseInt((fracPart + "00").slice(0, 2), 10);
  if (!Number.isSafeInteger(cents) || cents > Number.MAX_SAFE_INTEGER) return null;
  return negative ? -cents : cents;
}

/** Converte centavos em string de edição pt-BR: 123456 → "1234,56". */
export function centsToInput(cents: number): string {
  const abs = Math.abs(cents);
  const reais = Math.floor(abs / 100);
  const rest = String(abs % 100).padStart(2, "0");
  return `${cents < 0 ? "-" : ""}${reais},${rest}`;
}
