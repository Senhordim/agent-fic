import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import { MarkdownMessage } from "./markdown-message";

describe("MarkdownMessage", () => {
  it("renderiza markdown GFM com tokens e links internos via Link", () => {
    const { container } = render(
      <MarkdownMessage
        text={"**Resumo**\n\n- item\n\n[Tabela](https://example.com)\n\nVeja [movimentos](/movimentos)\n\n| A | B |\n| - | - |\n| 1 | 2 |"}
      />,
    );
    expect(screen.getByText("Resumo").tagName).toBe("STRONG");
    expect(container.querySelector("ul li")?.textContent).toBe("item");
    expect(container.querySelector("table")).not.toBeNull();
    const external = screen.getByRole("link", { name: "Tabela" });
    expect(external).toHaveAttribute("href", "https://example.com");
    expect(external).toHaveAttribute("target", "_blank");
    expect(external).toHaveAttribute("rel", "noopener noreferrer");
    const internal = screen.getByRole("link", { name: "movimentos" });
    expect(internal).toHaveAttribute("href", "/movimentos");
    expect(internal).not.toHaveAttribute("target");
  });

  it("sanitiza HTML perigoso", () => {
    const { container } = render(
      <MarkdownMessage text={'Texto <script>alert("x")</script> <img src=x onerror="alert(1)">'} />,
    );
    expect(container.querySelector("script")).toBeNull();
    expect(container.querySelector("img")).toBeNull();
    expect(screen.getByText(/Texto/)).toBeInTheDocument();
  });
});

describe("MarkdownMessage segurança", () => {
  it("bloqueia imagens externas e permite imagem relativa", () => {
    const { container } = render(
      <MarkdownMessage text={"![x](https://evil.example/a.png)\n\n![logo](/brand/agentfic-mark.svg)"} />,
    );
    const imgs = Array.from(container.querySelectorAll("img"));
    expect(imgs).toHaveLength(1);
    expect(imgs[0].getAttribute("src")).toBe("/brand/agentfic-mark.svg");
    expect(container.textContent).toContain("Imagem externa bloqueada");
    expect(container.innerHTML).not.toContain("evil.example");
  });
});
