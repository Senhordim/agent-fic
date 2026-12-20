import { afterEach, describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { LoginForm } from "./login-form";

vi.mock("next/navigation", () => ({
  useRouter: () => ({
    replace: vi.fn(),
    refresh: vi.fn(),
  }),
}));

const originalFetch = global.fetch;

afterEach(() => {
  global.fetch = originalFetch;
  vi.restoreAllMocks();
});

describe("LoginForm", () => {
  it("alterna entre mostrar e ocultar senha sem enviar o formulário", async () => {
    const fetchSpy = vi.fn();
    global.fetch = fetchSpy as typeof fetch;
    const user = userEvent.setup();

    render(<LoginForm />);

    const passwordInput = screen.getByLabelText("Senha");
    expect(passwordInput).toHaveAttribute("type", "password");

    await user.type(passwordInput, "segredo123");
    expect(passwordInput).toHaveValue("segredo123");

    const showButton = screen.getByRole("button", { name: "Mostrar senha" });
    await user.click(showButton);

    expect(passwordInput).toHaveAttribute("type", "text");
    expect(passwordInput).toHaveValue("segredo123");
    expect(fetchSpy).not.toHaveBeenCalled();

    const hideButton = screen.getByRole("button", { name: "Ocultar senha" });
    await user.click(hideButton);

    expect(passwordInput).toHaveAttribute("type", "password");
    expect(passwordInput).toHaveValue("segredo123");
    expect(screen.getByRole("button", { name: "Mostrar senha" })).toBeInTheDocument();
    expect(fetchSpy).not.toHaveBeenCalled();
  });
});
