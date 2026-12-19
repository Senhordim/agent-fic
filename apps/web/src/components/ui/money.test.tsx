import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { Money } from "./money";

describe("Money", () => {
  it("formata BRL com tabular-nums e sinal", () => {
    render(
      <div>
        <Money value={123456} data-testid="pos" />
        <Money value={-28490} sign="always" data-testid="neg" />
        <Money value={5000} sign="always" tone="positive" data-testid="pos-sign" />
      </div>,
    );
    expect(screen.getByTestId("pos")).toHaveTextContent("R$ 1.234,56");
    expect(screen.getByTestId("pos")).toHaveClass("tabular-nums");
    expect(screen.getByTestId("neg")).toHaveTextContent("-R$ 284,90");
    expect(screen.getByTestId("neg")).toHaveClass("text-destructive");
    expect(screen.getByTestId("pos-sign")).toHaveTextContent("+R$ 50,00");
    expect(screen.getByTestId("pos-sign")).toHaveClass("text-brand-text");
  });
});
