import { redirect } from "next/navigation";
import { ApiError, serverApi } from "@/lib/api-server";
import type { CurrentHouseholdResponse, MeResponse } from "@/lib/types";
import { LogoutButton } from "@/components/auth/logout-button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

export const dynamic = "force-dynamic";

export default async function InicioPage() {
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

  let current: CurrentHouseholdResponse;
  try {
    current = await serverApi<CurrentHouseholdResponse>("/v1/households/current");
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      redirect("/entrar");
    }
    if (err instanceof ApiError && err.status === 404) {
      redirect("/onboarding");
    }
    throw err;
  }

  return (
    <main className="mx-auto w-full max-w-sm space-y-6 px-4 py-8">
      <div className="flex items-center justify-between gap-3">
        <h1 className="text-xl font-semibold">Olá, {me.user.name}</h1>
        <LogoutButton />
      </div>
      <Card>
        <CardHeader>
          <CardTitle>{current.household.name}</CardTitle>
        </CardHeader>
        <CardContent className="text-sm text-muted-foreground">
          Você é {current.household.role === "owner" ? "Dono(a)" : "Membro"} da casa.
        </CardContent>
      </Card>
    </main>
  );
}
