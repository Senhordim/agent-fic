"use client";

import { useTheme } from "next-themes";
import { cn } from "@/lib/utils";

type LogoVariant = "horizontal" | "notag" | "stacked" | "mark";
type LogoTone = "auto" | "on-dark";

const SOURCES: Record<LogoVariant, { light: string; dark: string }> = {
  horizontal: {
    light: "/brand/agentfic-logo.svg",
    dark: "/brand/agentfic-logo-dark.svg",
  },
  notag: {
    light: "/brand/agentfic-logo-notag.svg",
    dark: "/brand/agentfic-logo-dark.svg",
  },
  stacked: {
    light: "/brand/agentfic-logo-stacked.svg",
    dark: "/brand/agentfic-logo-stacked-dark.svg",
  },
  mark: {
    light: "/brand/agentfic-mark.svg",
    dark: "/brand/agentfic-mark.svg",
  },
};

export function Logo({
  variant = "notag",
  tone = "auto",
  className,
}: {
  variant?: LogoVariant;
  tone?: LogoTone;
  className?: string;
}) {
  const { resolvedTheme } = useTheme();
  const useDark = tone === "on-dark" || resolvedTheme === "dark";
  const src = SOURCES[variant][useDark ? "dark" : "light"];
  return (
    // eslint-disable-next-line @next/next/no-img-element
    <img
      src={src}
      alt="Logotipo Agentfic"
      draggable={false}
      suppressHydrationWarning
      className={cn("block h-9 w-auto shrink-0 select-none", className)}
    />
  );
}
