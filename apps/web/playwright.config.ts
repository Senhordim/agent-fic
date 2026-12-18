import { defineConfig, devices } from "@playwright/test";

// Localmente usa o Chrome instalado (channel "chrome") porque o download do
// Chromium do Playwright pode estar bloqueado; em CI usa o Chromium baixado.
const channel = process.env.E2E_CHANNEL ?? (process.env.CI ? undefined : "chrome");

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [["list"]],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? "http://localhost:3000",
    viewport: { width: 390, height: 844 },
    trace: "retain-on-failure",
  },
  projects: [
    {
      name: "mobile-chromium",
      use: {
        ...devices["Desktop Chrome"],
        ...(channel ? { channel } : {}),
        viewport: { width: 390, height: 844 },
      },
    },
  ],
});
