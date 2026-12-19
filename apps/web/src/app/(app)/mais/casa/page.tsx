import { redirect } from "next/navigation";
import { ApiError, serverApi } from "@/lib/api-server";
import type { CurrentHouseholdResponse, MeResponse } from "@/lib/types";
import { LogoutButton } from "@/components/auth/logout-button";
import { InviteCard } from "@/components/household/invite-card";
import { MembersCard } from "@/components/household/members-card";
import { PrivacyDataCard } from "@/components/household/privacy-data-card";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import { PageHeader } from "@/components/shell/page-header";

export const dynamic = "force-dynamic";

export default async function CasaPage() {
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

  const isOwner = current.household.role === "owner";

  return (
    <div className="space-y-4 px-4 py-5 md:px-6 md:py-8 lg:px-8">
      <PageHeader
        eyebrow="Configurações"
        title="Casa"
        description="Membros, convite, privacidade e dados da família."
      />
      <Card>
        <CardHeader className="space-y-1">
          <h2 className="text-base font-semibold">{current.household.name}</h2>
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
      <PrivacyDataCard isOwner={isOwner} householdName={current.household.name} />
      <LogoutButton />
    </div>
  );
}
