import { redirect } from "next/navigation";
import { ApiError, serverApi } from "@/lib/api-server";
import type { CurrentHouseholdResponse, MeResponse } from "@/lib/types";
import { LogoutButton } from "@/components/auth/logout-button";
import { InviteCard } from "@/components/household/invite-card";
import { MembersCard } from "@/components/household/members-card";
import { Card, CardContent, CardHeader } from "@/components/ui/card";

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

  const role = current.household.role;
  const isOwner = role === "owner";

  return (
    <main className="mx-auto w-full max-w-sm space-y-6 px-4 py-8">
      <div className="flex items-center justify-between gap-3">
        <h1 className="text-xl font-semibold">Olá, {me.user.name}</h1>
        <LogoutButton />
      </div>

      <Card>
        <CardHeader className="space-y-1">
          <h2 className="text-lg font-semibold">{current.household.name}</h2>
          <p className="text-sm text-muted-foreground">
            Você é{" "}
            <span data-testid="my-role" className="font-medium text-foreground">
              {isOwner ? "Dono(a)" : "Membro"}
            </span>{" "}
            da casa.
          </p>
        </CardHeader>
        <CardContent />
      </Card>

      <MembersCard
        members={current.members}
        canRemove={isOwner}
        currentUserId={me.user.id}
      />

      {isOwner && <InviteCard />}
    </main>
  );
}
