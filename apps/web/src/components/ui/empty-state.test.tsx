import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { Wallet } from "lucide-react";
import { EmptyState } from "./empty-state";

describe("EmptyState", () => {
  it("renderiza ícone, título, descrição e ação", () => {
    render(
      <EmptyState
        icon={Wallet}
        title="Nada por aqui"
        description="Cadastre algo para começar"
        action={<button type="button">Criar</button>}
      />,
    );
    expect(screen.getByText("Nada por aqui")).toBeInTheDocument();
    expect(screen.getByText("Cadastre algo para começar")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Criar" })).toBeInTheDocument();
    expect(document.querySelector("svg[aria-hidden='true']")).not.toBeNull();
  });
});
