import { test, expect } from "@playwright/test";
import { dayGroupLabel, groupMovementsByDay, parseMovementDescription } from "../src/lib/movement-display";

test("limpa descrições de banco para título e subtítulo", () => {
  expect(
    parseMovementDescription('Pix enviado: "Cp :08561701-Lucas divino de sousa"'),
  ).toEqual({ title: "Lucas Divino de Sousa", subtitle: "Pix enviado" });

  expect(
    parseMovementDescription('Compra no debito: "No estabelecimento MP *SRBATATAS"'),
  ).toEqual({ title: "Srbatatas", subtitle: "Débito · Mercado Pago" });

  expect(parseMovementDescription("Salário dezembro")).toEqual({ title: "Salário dezembro" });
  expect(parseMovementDescription('Pix recebido: "Cp:123-Maria da Silva"')).toEqual({
    title: "Maria da Silva",
    subtitle: "Pix recebido",
  });
});

test("agrupa movimentos por Hoje, Ontem e dd/mm", () => {
  const today = "2026-12-19";
  expect(dayGroupLabel("2026-12-19", today)).toBe("Hoje");
  expect(dayGroupLabel("2026-12-18", today)).toBe("Ontem");
  expect(dayGroupLabel("2026-12-10", today)).toBe("10/12");

  const groups = groupMovementsByDay(
    [
      { id: "1", occurred_on: "2026-12-19" },
      { id: "2", occurred_on: "2026-12-19" },
      { id: "3", occurred_on: "2026-12-18" },
      { id: "4", occurred_on: "2026-12-10" },
    ],
    today,
  );
  expect(groups.map((g) => [g.label, g.items.length])).toEqual([
    ["Hoje", 2],
    ["Ontem", 1],
    ["10/12", 1],
  ]);
});
