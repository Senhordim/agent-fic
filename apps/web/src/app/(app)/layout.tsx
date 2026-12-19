import { redirect } from "next/navigation";
import type { ReactNode } from "react";
import { ApiError, serverApi } from "@/lib/api-server";
import type { MeResponse } from "@/lib/types";
import { AppShell } from "@/components/shell/app-shell";

export const dynamic = "force-dynamic";

export default async function AppLayout({ children }: { children: ReactNode }) {
  let me: MeResponse;
  try {
    me = await serverApi<MeResponse>("/v1/me");
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      redirect("/entrar");
    }
    throw err;
  }
  if (me.household === null) {
    redirect("/onboarding");
  }
  return (
    <AppShell userName={me.user.name} householdName={me.household.name}>
      {children}
    </AppShell>
  );
}
