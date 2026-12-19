import { test, expect } from "@playwright/test";
import { apiRegisterAndHousehold } from "./helpers";

test("PWA: manifest, service worker, cache do shell e fallback offline", async ({
  page,
  context,
}) => {
  await page.goto("/entrar");
  await page.waitForLoadState("networkidle");

  const manifestHref = await page.locator('link[rel="manifest"]').getAttribute("href");
  expect(manifestHref).toBeTruthy();
  const manifestRes = await page.request.get(manifestHref as string);
  expect(manifestRes.status()).toBe(200);
  const manifest = (await manifestRes.json()) as {
    name: string;
    display: string;
    start_url: string;
    theme_color: string;
    icons: { sizes: string; purpose?: string; src: string }[];
  };
  expect(manifest.name).toContain("Finanças");
  expect(manifest.display).toBe("standalone");
  expect(manifest.start_url).toBe("/inicio");
  expect(manifest.theme_color).toBe("#0B2545");
  expect(manifest.icons.some((i) => i.sizes === "192x192")).toBe(true);
  expect(
    manifest.icons.some((i) => i.sizes === "512x512" && (i.purpose ?? "").includes("maskable")),
  ).toBe(true);
  const themeMeta = await page.locator('meta[name="theme-color"]').getAttribute("content");
  expect(themeMeta).toBe("#0B2545");

  const offlineRes = await page.request.get("/offline");
  expect(offlineRes.status()).toBe(200);
  expect(await offlineRes.text()).toContain("Você está offline");

  await page.evaluate(async () => {
    await navigator.serviceWorker.ready;
    await new Promise((resolve) => setTimeout(resolve, 300));
  });
  const cacheKeys = await page.evaluate(() => caches.keys());
  expect(cacheKeys).toContain("fd-shell-v1");

  // Recarrega para garantir que o SW está controlando a página e então simula offline.
  await page.reload();
  await page.waitForLoadState("networkidle");
  await context.setOffline(true);
  try {
    await page.goto("/inicio");
    await expect(page.getByTestId("offline-page")).toBeVisible();
    await expect(page.getByText("Você está offline")).toBeVisible();
  } finally {
    await context.setOffline(false);
  }
});

test("PWA: prompt de instalação aparece com beforeinstallprompt", async ({ page }) => {
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa PWA" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  await expect(page.getByTestId("install-prompt")).toHaveCount(0);
  await page.evaluate(() => {
    const ev = new Event("beforeinstallprompt") as Event & {
      prompt?: () => Promise<void>;
      userChoice?: Promise<{ outcome: string }>;
    };
    ev.preventDefault = () => {};
    let resolveChoice: (value: { outcome: string }) => void = () => {};
    ev.prompt = () => {
      (window as unknown as { __installPromptCalled?: boolean }).__installPromptCalled = true;
      resolveChoice({ outcome: "accepted" });
      return Promise.resolve();
    };
    ev.userChoice = new Promise((resolve) => {
      resolveChoice = resolve;
    });
    window.dispatchEvent(ev);
  });

  const prompt = page.getByTestId("install-prompt");
  await expect(prompt).toBeVisible();
  await page.getByRole("button", { name: "Instalar aplicativo" }).click();
  await expect
    .poll(() =>
      page.evaluate(
        () => (window as unknown as { __installPromptCalled?: boolean }).__installPromptCalled === true,
      ),
    )
    .toBe(true);
  await expect(prompt).toHaveCount(0);
});

test("PWA: prompt de instalação não aparece no desktop", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await apiRegisterAndHousehold(page, { name: "Ana", household: "Casa PWA Desktop" });
  await page.goto("/inicio");
  await page.waitForLoadState("networkidle");

  await page.evaluate(() => {
    const ev = new Event("beforeinstallprompt") as Event & {
      prompt?: () => Promise<void>;
      userChoice?: Promise<{ outcome: string }>;
    };
    ev.preventDefault = () => {};
    ev.prompt = () => Promise.resolve();
    ev.userChoice = Promise.resolve({ outcome: "accepted" });
    window.dispatchEvent(ev);
  });
  await page.waitForTimeout(300);
  await expect(page.getByTestId("install-prompt")).toHaveCount(0);
});
